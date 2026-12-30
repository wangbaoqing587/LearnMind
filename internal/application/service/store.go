package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
	_ "time/tzdata"

	vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"learnmind/internal/application/repository"
	index "learnmind/internal/application/repository/retriever/sqlite"
	"learnmind/internal/types"
	"learnmind/internal/utils"
)

type Problem string

func (p Problem) Error() string { return string(p) }

const Missing Problem = "内容不存在或已删除"
const Expired Problem = "登录已过期，请重新登录"

func Require(ok bool, text string) error {
	if !ok {
		return Problem(text)
	}
	return nil
}

type Store struct {
	DB          *gorm.DB
	Index       *index.SQLiteRepository
	key         []byte
	mu          sync.Mutex
	locks       [127]sessionLocks
	attempts    map[string]throttle
	Mail        func(string, string, string) error
	LocalMail   bool
	ctx         context.Context
	cancel      context.CancelFunc
	workers     sync.WaitGroup
	running     sync.Map
	queue       chan string
	backupMu    sync.Mutex
	generations chan struct{}
	backups     string
	active      bool
}

var loadVector sync.Once

func Open(dir string) (*Store, error) { return openStore(dir, true) }
func openStore(dir string, active bool) (*Store, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	key := utils.GetAESKey()
	if len(key) == 0 {
		if os.Getenv("SYSTEM_AES_KEY") != "" {
			return nil, errors.New("SYSTEM_AES_KEY 格式无效")
		}
		name := filepath.Join(dir, "master.key")
		var e error
		key, e = os.ReadFile(name)
		if os.IsNotExist(e) {
			key = make([]byte, 32)
			rand.Read(key)
			f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if err != nil {
				return nil, err
			}
			_, e = f.Write(key)
			if err = f.Close(); err != nil {
				return nil, err
			}
		}
		if e != nil || len(key) != 32 {
			return nil, fmt.Errorf("无法读取模型密钥文件 %s", name)
		}
	}
	loadVector.Do(vec.Auto)
	db, e := gorm.Open(sqlite.Open(filepath.Join(dir, "learnmind.db")+"?_busy_timeout=10000&_journal_mode=WAL&_foreign_keys=1&_secure_delete=on"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if e != nil {
		return nil, e
	}
	sql, _ := db.DB()
	sql.SetMaxOpenConns(1)
	if e = db.AutoMigrate(&Verification{}, &types.User{}, &types.AuthToken{}, &Profile{}, &Model{}, &ModelPrice{}, &Usage{}, &Library{}, &Document{}, &Passage{}, &Course{}, &Plan{}, &Task{}, &Annotation{}, &Conversation{}, &Paper{}, &Generation{}); e != nil {
		sql.Close()
		return nil, e
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Store{active: active, backups: filepath.Join(dir, "backups"), DB: db, key: key, Index: index.NewSQLiteRetrieveEngineRepository(db), attempts: map[string]throttle{}, Mail: sendMail, ctx: ctx, cancel: cancel, queue: make(chan string, 512)}
	if e = migrateDocumentEmbeddingKeys(db); e != nil {
		cancel()
		sql.Close()
		return nil, e
	}
	if !active {
		return s, nil
	}
	db.Model(&Document{}).Where("status IN ?", []string{"indexing", "parsing"}).Update("status", "queued")
	s.generations = make(chan struct{}, 4)
	// A crash may have interrupted an already billed request. Let the learner
	// decide whether to retry, leaving untouched queued requests runnable.
	if e = db.Model(&Generation{}).Where("status='running'").Updates(map[string]any{"status": "failed", "problem": "上次运行中断，重试可能产生额外费用"}).Error; e != nil {
		cancel()
		sql.Close()
		return nil, e
	}
	s.workers.Add(6)
	for i := 0; i < 4; i++ {
		go s.processGenerations()
	}
	go s.maintainBackups()
	go s.processQueue()
	return s, nil
}
func (s *Store) Close() {
	s.cancel()
	s.workers.Wait()
	if s.active {
		if err := s.backupDay(time.Now()); err != nil {
			log.Printf("关闭时备份失败 (%T)", err)
		}
	}
	db, _ := s.DB.DB()
	db.Close()
}

type Session struct {
	*Store
	Context      context.Context
	User         string
	Email        string
	Username     string
	RegisteredAt time.Time
}

func (s Session) NewRecord() Record { return Record{ID: uuid.NewString(), Owner: s.User} }
func (s Session) Scope() *gorm.DB   { return s.DB.WithContext(s.Context).Where("owner = ?", s.User) }

// Long model calls must not serialize unrelated reading writes. Operations
// that change shared resources (e.g. deleting a document) acquire all three
// in this order. Individual operations never upgrade their lock.
type sessionLocks struct{ generation, chat, reading sync.Mutex }

func (s Session) userLocks() *sessionLocks {
	i := int(s.User[0]) + int(s.User[1])*31 + int(s.User[2])*997
	return &s.locks[i%len(s.locks)]
}
func (s Session) Lock() func() {
	l := s.userLocks()
	l.generation.Lock()
	l.chat.Lock()
	l.reading.Lock()
	return func() { l.reading.Unlock(); l.chat.Unlock(); l.generation.Unlock() }
}
func (s Session) Load(id string, obj any) error {
	return s.loadFrom(s.DB.WithContext(s.Context), id, obj)
}

func (s Session) loadFrom(db *gorm.DB, id string, obj any) error {
	if id == "" {
		return Missing
	}
	err := db.Where("owner = ? AND id = ?", s.User, id).First(obj).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Missing
	}
	return err
}
func (s Session) Snapshot() (Workspace, error) {
	w := Workspace{Email: s.Email, UserID: s.User, Username: s.Username, RegisteredAt: s.RegisteredAt}
	if e := s.Scope().First(&w.Profile).Error; e != nil {
		return w, e
	}
	if e := s.Scope().Omit("dedup_key", "paper_draft").Order("updated_at DESC").Limit(40).Find(&w.Generations).Error; e != nil {
		return w, e
	}
	for i := range w.Generations {
		job := &w.Generations[i]
		if job.TaskType == "paper" && (job.Status == "running" || job.Status == "queued") {
			var in GenerateRequest
			if json.Unmarshal(job.Payload, &in) == nil && !in.Exam.Practice {
				job.TaskID = in.Exam.TaskID
			}
		}
		job.Payload = nil
	}
	if err := s.Scope().Where("saved=?", true).Find(&w.ModelPrices).Error; err != nil {
		return w, err
	}
	for _, list := range []any{&w.Models, &w.Usage, &w.Libraries, &w.Documents, &w.Courses, &w.Plans, &w.Tasks, &w.Marks, &w.Messages, &w.Papers} {
		q := s.Scope().Order("created_at asc")
		if list == &w.Documents {
			q = q.Omit("original", "pages")
		}
		if e := q.Find(list).Error; e != nil {
			return w, e
		}
	}
	for i, p := range w.Papers {
		w.Papers[i] = p.Public()
	}
	return w, nil
}
func (s Session) UpdateProfile(p Profile) error {
	if _, e := time.LoadLocation(p.Timezone); e != nil || p.Timezone == "" {
		return Problem("请选择有效时区")
	}
	if p.Minutes <= 0 || p.Minutes > 1440 || len(p.Nickname) > 100 || len(p.Nickname) == 0 || len(p.Avatar) > 400000 || len(p.Preference) > 600 {
		return Problem("请检查昵称、每日时长、头像或讲解偏好")
	}
	return s.Scope().Model(&Profile{}).Updates(map[string]any{
		"nickname": p.Nickname, "minutes": p.Minutes, "timezone": p.Timezone,
		"avatar": p.Avatar, "preference": p.Preference,
	}).Error
}

type TokenBudgetRequest struct {
	TokenBudget *int // A missing value must not disable the limit.
}

func (s Session) UpdateTokenBudget(req TokenBudgetRequest) error {
	if req.TokenBudget == nil || *req.TokenBudget < 0 {
		return Problem("个人 Token 预算须为非负整数")
	}
	return s.Scope().Model(&Profile{}).Update("token_budget", *req.TokenBudget).Error
}

func (s *Store) Authenticate(ctx context.Context, value string) (Session, error) {
	if value == "" {
		return Session{}, Expired
	}
	token, e := repository.NewAuthTokenRepository(s.DB).GetTokenByValue(ctx, digest([]byte(value)))
	if e != nil || token.TokenType != "access" || token.IsRevoked || time.Now().After(token.ExpiresAt) {
		return Session{}, Expired
	}
	u, e := repository.NewUserRepository(s.DB).GetUserByID(ctx, token.UserID)
	if e != nil || !u.IsActive {
		return Session{}, Expired
	}
	return Session{Store: s, Context: ctx, User: u.ID, Email: u.Email, Username: u.Username, RegisteredAt: u.CreatedAt}, nil
}
