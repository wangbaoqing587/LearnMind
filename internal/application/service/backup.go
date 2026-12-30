package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
	"learnmind/internal/types"
)

const retentionDays = 7
const journalName = "deletions.jsonl"
const journalHeader = "LearnMind-1"

type deletion struct{ Kind, Owner, ID string }

// A local calendar day has at most one complete snapshot. Build an unpublished
// directory first. SQLite reads committed WAL pages while producing this copy.
func (s *Store) backupDay(now time.Time) error {
	s.backupMu.Lock()
	defer s.backupMu.Unlock()
	if e := os.MkdirAll(s.backups, 0700); e != nil {
		return e
	}
	entries, e := os.ReadDir(s.backups)
	if e != nil {
		return e
	}
	current := now.Format(time.DateOnly)
	oldest := now.AddDate(0, 0, 1-retentionDays).Format(time.DateOnly)
	exists := false
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() {
			continue
		}
		if _, e = time.Parse(time.DateOnly, name); e != nil {
			continue
		}
		if name == current {
			exists = true
		}
		if name < oldest {
			dir := filepath.Join(s.backups, name)
			// Remove only our own two named files, never arbitrary folder contents.
			if _, e = os.Lstat(filepath.Join(dir, journalName)); e != nil {
				continue
			}
			for _, p := range []string{filepath.Join(dir, "learnmind.db"), filepath.Join(dir, journalName), dir} {
				if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
					return e
				}
			}
		}
	}
	if exists {
		return nil
	}
	var count int64
	if e = s.DB.Model(&Profile{}).Count(&count).Error; e != nil || count == 0 {
		return e
	}
	temp, e := os.MkdirTemp(s.backups, ".building-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	db := filepath.Join(temp, "learnmind.db")
	if e = s.DB.Exec("VACUUM INTO ?", db).Error; e != nil {
		return e
	}
	if e = os.Chmod(db, 0600); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(temp, journalName), []byte(journalHeader+"\n"), 0600); e != nil {
		return e
	}
	return os.Rename(temp, filepath.Join(s.backups, current))
}

func (s *Store) maintainBackups() {
	defer s.workers.Done()
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for {
		if err := s.backupDay(time.Now()); err != nil {
			log.Printf("LearnMind 数据备份失败，请检查存储空间和目录权限 (%T)", err)
		}
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Serialize snapshot publication and removals. Write only opaque IDs to each
// retained snapshot before removing live data, so recovery always fails closed.
func (s Session) withDeletion(kind, id string, apply func() error) error {
	s.backupMu.Lock()
	defer s.backupMu.Unlock()
	entries, e := os.ReadDir(s.backups)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, e = time.Parse(time.DateOnly, entry.Name()); e != nil {
			continue
		}
		f, err := os.OpenFile(filepath.Join(s.backups, entry.Name(), journalName), os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return err
		}
		err = json.NewEncoder(f).Encode(deletion{kind, s.User, id})
		if err == nil {
			err = f.Sync()
		}
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return apply()
}

func (s Session) RemoveMark(id string) error {
	defer s.Lock()()
	if e := s.Load(id, &Annotation{}); e != nil {
		return e
	}
	return s.withDeletion("annotation", id, func() error { return s.Scope().Where("id=?", id).Delete(&Annotation{}).Error })
}

// RestoreBackup is deliberately offline. Do not run workers, accept requests,
// retain session credentials or send any material to models during recovery.
func RestoreBackup(source, destination string) error {
	if destination == "" {
		return errors.New("请指定新的恢复目录")
	}
	if _, err := os.Lstat(destination); !os.IsNotExist(err) {
		return errors.New("恢复目录已存在或不可访问，请指定一个新目录")
	}
	f, e := os.Open(filepath.Join(source, journalName))
	if e != nil {
		return e
	}
	defer f.Close()
	var header string
	if _, e = fmt.Fscanln(f, &header); e != nil || header != journalHeader {
		return errors.New("缺少有效删除记录")
	}
	input, e := os.Open(filepath.Join(source, "learnmind.db"))
	if e != nil {
		return e
	}
	defer input.Close()
	st, e := input.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() < 512 {
		return errors.New("备份文件无效")
	}
	temp, e := os.MkdirTemp(filepath.Dir(destination), ".learnmind-restore-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	out, e := os.OpenFile(filepath.Join(temp, "learnmind.db"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, input)
	closeErr := out.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	s, e := openStore(temp, false)
	if e != nil {
		return e
	}
	e = s.replayDeletions(json.NewDecoder(f))
	s.Close()
	if e != nil {
		return e
	}
	return os.Rename(temp, destination)
}

func (s *Store) replayDeletions(dec *json.Decoder) error {
	for {
		var d deletion
		if e := dec.Decode(&d); e != nil {
			if e == io.EOF {
				break
			}
			return e
		}
		if uuid.Validate(d.Owner) != nil || uuid.Validate(d.ID) != nil {
			return errors.New("删除记录无效")
		}
		a := Session{Store: s, Context: context.Background(), User: d.Owner}
		var e error
		switch d.Kind {
		case "account":
			user := &types.User{}
			err := s.DB.First(user, "id=?", a.User).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			e = a.eraseAccount(user)
		case "library", "document":
			e = a.removeSource(d.ID, d.Kind == "library")
			if errors.Is(e, Missing) {
				continue
			}
		case "annotation":
			e = a.Scope().Where("id=?", d.ID).Delete(&Annotation{}).Error
		case "conversation":
			e = a.Scope().Where("id=?", d.ID).Delete(&Conversation{}).Error
		default:
			return errors.New("不支持的删除记录")
		}
		if e != nil {
			return e
		}
	}
	// Even a previous password, one-time code or revoked key must not be revived.
	for _, obj := range []any{&types.AuthToken{}, &Verification{}, &Model{}, &ModelPrice{}} {
		if e := s.DB.Unscoped().Where("1=1").Delete(obj).Error; e != nil {
			return e
		}
	}
	if e := s.DB.Model(&types.User{}).Where("1=1").Update("password_hash", "reset-required").Error; e != nil {
		return e
	}
	if e := s.DB.Model(&Generation{}).Where("status IN ('queued','running')").Updates(map[string]any{"status": "failed", "problem": "从备份恢复，请重新配置模型后重试"}).Error; e != nil {
		return e
	}
	var integrity string
	if e := s.DB.Raw("PRAGMA integrity_check").Scan(&integrity).Error; e != nil {
		return e
	}
	if integrity != "ok" {
		return errors.New("恢复数据校验未通过")
	}
	return nil
}
