package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBackupRestoreAndRetention(t *testing.T) {
	s := newTestStore(t)
	a, token := register(t, s, "retained@example.invalid")
	other, _ := register(t, s, "removed@example.invalid")
	doc, _ := data(t, a)
	_, _ = data(t, other)
	task := plan(t, a, seed(t, a, doc))
	success(t, a.Read(Reading{ID: task.ID, Position: 3, Seconds: 87}))
	paper := testPaper(5, 4, 80)
	paper.Record = a.NewRecord()
	paper.DocumentID = doc.ID
	paper.TaskID = task.ID
	success(t, a.grade(&paper))
	live, e := a.SaveLibrary(Library{Name: "保留"})
	success(t, e)
	d2, e := a.Import(live.ID, "保留.txt", "", []byte("课本原文"), "")
	success(t, e)
	ready(t, a, d2)
	annotation := Annotation{Record: a.NewRecord(), TaskID: task.ID}
	success(t, s.DB.Create(&annotation).Error)
	conversation := Conversation{Record: a.NewRecord(), Question: "question"}
	success(t, s.DB.Create(&conversation).Error)
	success(t, s.DB.Create(&Model{Record: a.NewRecord(), Kind: "chat", Enabled: true}).Error)
	now := time.Now().AddDate(0, 0, 1)
	success(t, s.backupDay(now))
	snapshot := filepath.Join(s.backups, now.Format(time.DateOnly))
	success(t, a.RemoveMark(annotation.ID))
	success(t, a.UpdateMessage(MessageUpdate{ID: conversation.ID, Delete: true}))
	success(t, a.Remove(doc.LibraryID, true))
	success(t, other.ChangePassword("learning123", "", true))
	_, e = a.SaveLibrary(Library{Name: "备份后新增"})
	success(t, e)
	success(t, s.backupDay(now))
	target := filepath.Join(t.TempDir(), "隔离 恢复")
	success(t, RestoreBackup(snapshot, target))
	expect(t, RestoreBackup(snapshot, target) != nil, "overwrote destination")
	restored, e := Open(target)
	success(t, e)
	defer restored.Close()
	_, e = restored.Authenticate(context.Background(), token)
	expect(t, e != nil, "old session restored")
	a.Store = restored
	w, e := a.Snapshot()
	success(t, e)
	expect(t, len(w.Papers) == 1 && w.Papers[0].Score == 80 && w.Papers[0].Questions[0].Quote == "", "result not restored")
	expect(t, len(w.Tasks) == 4 && w.Tasks[0].Position == 3 && w.Tasks[0].Seconds == 87, "progress missing")
	expect(t, len(w.Libraries) == 1 && w.Libraries[0].ID == live.ID && len(w.Documents) == 1 && w.Documents[0].ID == d2.ID, "source deletion failed")
	hits, e := a.Search(Inquiry{Text: "课本原文"})
	success(t, e)
	expect(t, len(hits) == 1, "retained index missing")
	expect(t, len(w.Marks)+len(w.Messages)+len(w.Models) == 0, "sensitive data resurrected")
	other.Store = restored
	_, e = other.Snapshot()
	expect(t, e != nil, "deleted account restored")
	restored.LocalMail = true
	req := Credentials{Email: a.Email, Action: "login", Password: "learning123"}
	_, e = restored.Account(a.Context, req, "restore")
	expect(t, e != nil, "old password restored")
	req.Action = "forgot"
	code, e := restored.Account(a.Context, req, "restore")
	success(t, e)
	req.Action = "reset"
	req.Code = code["LocalCode"]
	req.Password = "newly-restored"
	_, e = restored.Account(a.Context, req, "restore")
	success(t, e)
	req.Action = "login"
	_, e = restored.Account(a.Context, req, "restore")
	success(t, e)
	// Never publish a restore when a mandatory deletion record is unreadable.
	bad := filepath.Join(t.TempDir(), "invalid")
	success(t, os.WriteFile(filepath.Join(snapshot, journalName), []byte(journalHeader+"\n{"), 0600))
	expect(t, RestoreBackup(snapshot, bad) != nil, "accepted broken journal")
	_, e = os.Stat(bad)
	expect(t, os.IsNotExist(e), "published incomplete recovery")
	success(t, s.backupDay(now.AddDate(0, 0, retentionDays)))
	_, e = os.Stat(snapshot)
	expect(t, os.IsNotExist(e), "expired snapshot retained")
}
