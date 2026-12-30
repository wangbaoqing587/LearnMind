package service

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"learnmind/internal/infrastructure/chunker"
	"learnmind/internal/infrastructure/docparser"
	"learnmind/internal/models/api"
	"learnmind/internal/types"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxFile = 25 << 20
const StorageLimit = 512 << 20

func (s Session) SaveLibrary(l Library) (Library, error) {
	defer s.Lock()()
	l.Name = strings.TrimSpace(l.Name)
	l.Description = strings.TrimSpace(l.Description)
	if utf8.RuneCountInString(l.Description) > 300 {
		return l, Problem("资料库描述不能超过 300 个字符")
	}
	if l.Name == "" || len(l.Name) > 160 {
		return l, Problem("请输入资料库名称")
	}
	if l.ID == "" {
		l.Record = s.NewRecord()
		return l, s.DB.Create(&l).Error
	}
	var existing Library
	if e := s.Load(l.ID, &existing); e != nil {
		return l, e
	}
	existing.Name = l.Name
	existing.Description = l.Description
	return existing, s.DB.Save(&existing).Error
}
func (s Session) Import(library, name, mode string, raw []byte, pages string) (Document, error) {
	defer s.Lock()()
	var d Document
	if e := s.Load(library, &Library{}); e != nil {
		return d, e
	}
	name = filepath.Base(strings.TrimSpace(name))
	if len(raw) > MaxFile || len(pages) > MaxFile || len(name) > 256 || len(raw) == 0 {
		return d, Problem("文件为空、名称过长或超过 25 MB")
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	switch ext {
	case "md", "txt", "pdf", "docx":
	default:
		return d, Problem("支持 PDF、DOCX、MD、TXT")
	}
	var used int64
	if err := s.Scope().Model(&Document{}).Select("coalesce(sum(size),0)").Scan(&used).Error; err != nil {
		return d, err
	}
	if used+int64(len(raw)) > StorageLimit {
		return d, Problem("存储空间不足")
	}
	d = Document{Record: s.NewRecord(), Name: name, Format: ext, Original: raw, Pages: pages, Digest: digest(raw), LibraryID: library, Status: "queued", Version: 1, Size: len(raw)}
	d.Family = d.ID
	var matches []Document
	if e := s.Scope().Select("id", "name", "family", "version", "digest").Where("library_id=? AND (name=? OR digest=?)", library, name, d.Digest).Order("version desc").Find(&matches).Error; e != nil {
		return d, e
	}
	for _, m := range matches {
		if m.Digest == d.Digest {
			return d, Problem("资料库内已有相同文件")
		}
	}
	if len(matches) > 0 {
		switch mode {
		case "version":
			d.Family = matches[0].Family
			d.Version = matches[0].Version + 1
		case "copy":
			d.Name = strings.TrimSuffix(name, filepath.Ext(name)) + " (" + d.ID[:6] + ")" + filepath.Ext(name)
		default:
			return d, Problem("存在同名资料，请选择新版本或另存")
		}
	}
	if e := s.DB.Create(&d).Error; e != nil {
		return d, e
	}
	s.wake()
	return d, nil
}
func (s *Store) wake() {
	select {
	case s.queue <- "":
	default:
	}
}
func (s *Store) processQueue() {
	defer s.workers.Done()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		if s.ctx.Err() != nil {
			return
		}
		var d Document
		if s.DB.Where("status='queued'").Order("created_at").First(&d).Error != nil {
			select {
			case <-s.ctx.Done():
				return
			case <-s.queue:
			case <-ticker.C:
			}
			continue
		}
		user := Session{Store: s, Context: s.ctx, User: d.Owner}
		user.parseDocument(&d)
	}
}

var titleLine = regexp.MustCompile("^#{1,6} |^第.{1,9}[章节篇]")

// Index rows are replaced as a set while the document is unavailable. The
// document ID identifies an immutable source version, even after reindexing.
func (s Session) parseDocument(d *Document) {
	defer s.Lock()()
	if s.Scope().Where("status='queued' AND id=?", d.ID).Model(&Document{}).Update("status", "parsing").RowsAffected != 1 {
		return
	}
	job, cancel := context.WithCancel(s.Context)
	defer cancel()
	s.Context = job
	s.running.Store(d.ID, cancel)
	defer s.running.Delete(d.ID)
	var status string
	if err := s.Scope().Model(&Document{}).Where("id=?", d.ID).Select("status").Scan(&status).Error; err != nil || status != "parsing" {
		return
	}
	e := s.indexDocument(d)
	if job.Err() != nil {
		return
	}
	updates := map[string]any{"status": "ready", "problem": "", "count": d.Count, "embedding_model_key": d.EmbeddingModelKey}
	if e != nil {
		reason := "索引建立失败，请重试"
		var p Problem
		if errors.As(e, &p) {
			reason = p.Error()
		}
		updates = map[string]any{"status": "failed", "problem": reason}
	}
	s.DB.Model(d).Where("status IN ?", []string{"parsing", "indexing"}).Updates(updates)
}
func (s Session) indexDocument(d *Document) error {
	pages, e := docparser.Pages(d.Format, d.Original, d.Pages)
	if e != nil {
		return Problem(e.Error())
	}
	cfg := chunker.DefaultConfig()
	cfg.ChunkSize = 650
	cfg.ChunkOverlap = 0
	var passages []Passage
	heading := ""
	var path [6]string
	for i, page := range pages {
		if s.Context.Err() != nil {
			return s.Context.Err()
		}
		offset := 0
		for _, line := range strings.Split(strings.ReplaceAll(page, "\r", ""), "\n") {
			text := strings.TrimSpace(line)
			if titleLine.MatchString(text) && utf8.RuneCountInString(text) < 150 {
				level := max(1, min(len(text)-len(strings.TrimLeft(text, "#")), 6))
				path[level-1] = strings.TrimLeft(text, "# ")
				clear(path[level:])
				var names []string
				for _, name := range path {
					if name != "" {
						names = append(names, name)
					}
				}
				heading = strings.Join(names, " › ")
			}
			if text != "" {
				for _, piece := range chunker.SplitText(text, cfg) {
					if strings.TrimSpace(piece.Content) == "" {
						continue
					}
					p := Passage{Record: s.NewRecord(), DocumentID: d.ID, Number: len(passages) + 1, Text: piece.Content, Offset: offset + piece.Start, Heading: heading}
					if d.Format == "pdf" {
						p.Page = i + 1
					}
					passages = append(passages, p)
					if len(passages) > 20000 {
						return Problem("段落超过 20000，请分章上传")
					}
				}
			}
			offset += utf8.RuneCountInString(line) + 1
		}
	}
	if len(passages) == 0 {
		return Problem("未识别到正文，请上传文本型教材，扫描件请先 OCR")
	}
	if r := s.DB.Model(d).Where("status=?", "parsing").Update("status", "indexing"); r.RowsAffected != 1 {
		return context.Canceled
	}
	// As in upstream processChunks, resolve the embedder after parsing and
	// splitting. Publish its identity together with the ready document.
	m, modelErr := s.model("embedding")
	d.EmbeddingModelKey = ""
	if modelErr == nil {
		d.EmbeddingModelKey = m.embeddingModelKey()
	}
	if e = s.Index.DeleteByKnowledgeIDList(s.Context, []string{d.ID}, 0, ""); e != nil {
		return e
	}
	for i := 0; i < len(passages); i += 32 {
		var texts []string
		var rows []*types.IndexInfo
		vectors := map[string][]float32{}
		for _, p := range passages[i:min(i+32, len(passages))] {
			rows = append(rows, &types.IndexInfo{ID: p.ID, ChunkID: p.ID, SourceID: p.ID, KnowledgeBaseID: d.LibraryID, KnowledgeID: d.ID, Content: p.Text, IsEnabled: true})
			texts = append(texts, p.Text)
		}
		if modelErr == nil {
			vec, e := s.embed(m, texts, api.EmbedDocument)
			if e != nil {
				return e
			}
			for j, x := range vec {
				vectors[rows[j].SourceID] = x
			}
		}
		if e = s.Index.BatchSave(s.Context, rows, map[string]any{"embedding": vectors}); e != nil {
			return e
		}
	}
	d.Count = len(passages)
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Where("document_id=?", d.ID).Delete(&Passage{}).Error; e != nil {
			return e
		}
		return tx.CreateInBatches(passages, 100).Error
	})
}
func (s Session) Passages(id string, first, last int) ([]Passage, error) {
	var d Document
	if err := s.Scope().Select("id", "status").Where("id=?", id).First(&d).Error; err != nil {
		return nil, Missing
	}
	if d.Status != "ready" {
		return nil, Problem("资料尚未就绪")
	}
	var out []Passage
	q := s.Scope().Where("document_id=? AND number>=?", id, first)
	if last > 0 {
		q = q.Where("number<=?", last)
	}
	e := q.Order("number").Find(&out).Error
	return out, e
}

// CancelImport is deliberately independent of the per-user lock held by parsing.
func (s Session) CancelImport(id string) error {
	result := s.Scope().Model(&Document{}).Where("id=? AND status IN ?", id, []string{"queued", "parsing", "indexing"}).Update("status", "canceled")
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return Problem("处理已完成或资料不可用")
	}
	if cancel, ok := s.running.Load(id); ok {
		cancel.(context.CancelFunc)()
	}
	return nil
}
func (s Session) EditDocument(d Document, retry bool) error {
	defer s.Lock()()
	var current Document
	if e := s.Load(d.ID, &current); e != nil {
		return e
	}
	if retry {
		if current.Status != "failed" && current.Status != "canceled" {
			return Problem("仅失败的文件可以重试")
		}
		e := s.DB.Model(&current).Updates(map[string]any{"status": "queued", "problem": ""}).Error
		s.wake()
		return e
	}
	return s.DB.Model(&current).Updates(map[string]any{"tags": d.Tags, "folder": d.Folder, "favorite": d.Favorite}).Error
}
func (s Session) Remove(id string, library bool) error {
	defer s.Lock()()
	kind := "document"
	var obj any = &Document{}
	if library {
		kind = "library"
		obj = &Library{}
	}
	if e := s.Load(id, obj); e != nil {
		return e
	}
	return s.withDeletion(kind, id, func() error { return s.removeSource(id, library) })
}
func (s Session) removeSource(id string, library bool) error {
	var ids []string
	if library {
		if e := s.Load(id, &Library{}); e != nil {
			return e
		}
		if e := s.Scope().Model(&Document{}).Where("library_id=?", id).Pluck("id", &ids).Error; e != nil {
			return e
		}
	} else {
		if e := s.Load(id, &Document{}); e != nil {
			return e
		}
		ids = []string{id}
	}
	if len(ids) > 0 {
		if e := s.Index.DeleteByKnowledgeIDList(s.Context, ids, 0, ""); e != nil {
			return e
		}
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if library {
			if e := tx.Where("owner=? AND id=?", s.User, id).Delete(&Library{}).Error; e != nil {
				return e
			}
		}
		if len(ids) == 0 {
			return nil
		}
		if e := tx.Where("document_id IN ? AND owner=?", ids, s.User).Delete(&Passage{}).Error; e != nil {
			return e
		}
		if e := tx.Where("id IN ? AND owner=?", ids, s.User).Delete(&Document{}).Error; e != nil {
			return e
		}
		if e := tx.Where("owner=? AND scope_id IN ?", s.User, ids).Delete(&Generation{}).Error; e != nil {
			return e
		}
		return redactDeleted(tx, s.User, ids)
	})
}
