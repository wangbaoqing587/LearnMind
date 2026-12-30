// User and token repositories and bcrypt verification are adapted from the upstream project.
// LearnMind has one private account boundary and no workspace administrator.
package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"learnmind/internal/application/repository"
	"learnmind/internal/types"
)

func digest(value []byte) string { d := sha256.Sum256(value); return hex.EncodeToString(d[:]) }

type throttle struct {
	until time.Time
	n     int
}
type Credentials struct{ Email, Password, Code, Action, Timezone string }
type Verification struct {
	Email         string `gorm:"primaryKey"`
	Purpose, Hash string
	Expires       time.Time
}

func sendMail(email, subject, body string) error {
	host, from := os.Getenv("SMTP_HOST"), os.Getenv("SMTP_FROM")
	if host == "" || from == "" {
		return Problem("未配置邮件服务，请设置 SMTP_HOST 和 SMTP_FROM")
	}
	var auth smtp.Auth
	if name := os.Getenv("SMTP_USER"); name != "" {
		auth = smtp.PlainAuth("", name, os.Getenv("SMTP_PASSWORD"), host)
	}
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	msg := "From: " + from + "\r\nTo: " + email + "\r\nSubject: LearnMind " + subject + "\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body
	if e := smtp.SendMail(host+":"+port, auth, from, []string{email}, []byte(msg)); e != nil {
		return Problem("邮件发送失败，请检查 SMTP 配置")
	}
	return nil
}
func (s *Store) allow(key string, max int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	a := s.attempts[key]
	if now.After(a.until) {
		a = throttle{until: now.Add(time.Minute)}
	}
	a.n++
	s.attempts[key] = a
	if len(s.attempts) > 2048 {
		for k, x := range s.attempts {
			if now.After(x.until) {
				delete(s.attempts, k)
			}
		}
	}
	return a.n <= max
}
func (s *Store) Account(ctx context.Context, req Credentials, ip string) (map[string]string, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	addr, e := mail.ParseAddress(email)
	if e != nil || addr.Address != email || len(email) > 250 {
		return nil, Problem("邮箱地址无效")
	}
	if !s.allow(ip, 120) || !s.allow(req.Action+":"+email, 10) {
		return nil, Problem("尝试过于频繁，请稍后再试")
	}
	output := map[string]string{}
	if req.Action == "verify" || req.Action == "forgot" {
		code := rand.Text()
		if !s.LocalMail {
			body := "你的 LearnMind 一次性验证码为 " + code + "，10 分钟内有效。"
			if req.Action == "forgot" && os.Getenv("PUBLIC_URL") != "" {
				body += "\n重置密码链接 " + strings.TrimRight(os.Getenv("PUBLIC_URL"), "/") + "/#reset=" + code
			}
			if e = s.Mail(email, req.Action, body); e != nil {
				return nil, e
			}
		} else {
			output["LocalCode"] = code
		}
		return output, s.DB.Save(&Verification{email, req.Action, digest([]byte(code)), time.Now().Add(10 * time.Minute)}).Error
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		return nil, Problem("密码长度应为 8 至 72 字节")
	}
	repo := repository.NewUserRepository(s.DB)
	if req.Action == "register" || req.Action == "reset" {
		purpose := "verify"
		if req.Action == "reset" {
			purpose = "forgot"
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		e = s.DB.Transaction(func(tx *gorm.DB) error {
			r := tx.Where("email=? AND purpose=? AND hash=? AND expires>?", email, purpose, digest([]byte(req.Code)), time.Now()).Delete(&Verification{})
			if r.RowsAffected != 1 {
				return Problem("验证码错误、已使用或过期")
			}
			if purpose == "forgot" {
				user, err := repository.NewUserRepository(tx).GetUserByEmail(ctx, email)
				if err != nil {
					return Problem("帐号不存在")
				}
				return setPassword(tx, user.ID, hash)
			}
			user := &types.User{ID: uuid.NewString(), Email: email, Username: email, PasswordHash: string(hash), IsActive: true}
			if err := repository.NewUserRepository(tx).CreateUser(ctx, user); err != nil {
				return Problem("邮箱已注册或暂时无法创建帐号")
			}
			tz := req.Timezone
			if _, err := time.LoadLocation(tz); err != nil || tz == "" {
				tz = "Asia/Shanghai"
			}
			return tx.Create(&Profile{Record: Record{ID: uuid.NewString(), Owner: user.ID}, Nickname: strings.Split(email, "@")[0], Minutes: 30, Timezone: tz}).Error
		})
		if e != nil || purpose == "forgot" {
			return output, e
		}
	} else if req.Action != "login" {
		return nil, Problem("未知操作")
	}
	user, e := repo.GetUserByEmail(ctx, email)
	if e != nil || !user.IsActive || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return nil, Problem("邮箱或密码错误")
	}
	token := rand.Text() + rand.Text()
	e = repository.NewAuthTokenRepository(s.DB).CreateToken(ctx, &types.AuthToken{ID: uuid.NewString(), Token: digest([]byte(token)), UserID: user.ID, TokenType: "access", ExpiresAt: time.Now().Add(7 * 24 * time.Hour)})
	output["Token"] = token
	return output, e
}
func setPassword(tx *gorm.DB, id string, hash []byte) error {
	if e := tx.Model(&types.User{}).Where("id=?", id).Update("password_hash", string(hash)).Error; e != nil {
		return e
	}
	return repository.NewAuthTokenRepository(tx).RevokeTokensByUserID(context.Background(), id)
}
func (s Session) ChangePassword(old, next string, remove bool) error {
	defer s.Lock()()
	user, e := repository.NewUserRepository(s.DB).GetUserByID(s.Context, s.User)
	if e != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(old)) != nil {
		return Problem("当前密码不正确")
	}
	if remove {
		return s.withDeletion("account", s.User, func() error { return s.eraseAccount(user) })
	}
	if len(next) < 8 || len(next) > 72 {
		return Problem("新密码长度应为 8 至 72 字节")
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	return s.DB.Transaction(func(tx *gorm.DB) error { return setPassword(tx, user.ID, hash) })
}

func (s Session) Logout(token string) error {
	return s.DB.Model(&types.AuthToken{}).Where("user_id=? AND token=?", s.User, digest([]byte(token))).Update("is_revoked", true).Error
}

func (s Session) eraseAccount(user *types.User) error {
	var e error
	var ids []string
	if e = s.Scope().Model(&Document{}).Pluck("id", &ids).Error; e != nil {
		return e
	}
	if len(ids) > 0 {
		if e = s.Index.DeleteByKnowledgeIDList(s.Context, ids, 0, ""); e != nil {
			return e
		}
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		for _, obj := range []any{&Profile{}, &Model{}, &ModelPrice{}, &Library{}, &Usage{}, &Document{}, &Passage{}, &Course{}, &Plan{}, &Task{}, &Paper{}, &Conversation{}, &Annotation{}, &Generation{}} {
			if e := tx.Where("owner=?", s.User).Delete(obj).Error; e != nil {
				return e
			}
		}
		if e := tx.Where("email=?", user.Email).Delete(&Verification{}).Error; e != nil {
			return e
		}
		if e := tx.Where("user_id=?", s.User).Delete(&types.AuthToken{}).Error; e != nil {
			return e
		}
		return tx.Unscoped().Delete(user).Error
	})
}
