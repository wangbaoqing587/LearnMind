package handler

import (
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"io"
	svc "learnmind/internal/application/service"
	"log"
	"net/http"
	"strings"
)

func message(e error) string {
	var problem svc.Problem
	if errors.As(e, &problem) {
		return problem.Error()
	}
	log.Printf("operation failed (%T)", e)
	return "暂时无法完成操作，请重试"
}
func reply(c *gin.Context, v any, e error) {
	if e != nil {
		code := 400
		if errors.Is(e, svc.Missing) {
			code = 404
		}
		if errors.Is(e, svc.Expired) {
			code = 401
		}
		c.AbortWithStatusJSON(code, gin.H{"error": message(e)})
		return
	}
	c.JSON(200, v)
}
func session(c *gin.Context) svc.Session { return c.MustGet("session").(svc.Session) }
func call[I, O any](fn func(svc.Session, I) (O, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input I
		if err := c.ShouldBindJSON(&input); err != nil {
			reply(c, nil, svc.Problem("请求格式无效"))
			return
		}
		v, e := fn(session(c), input)
		reply(c, v, e)
	}
}
func change[I any](fn func(svc.Session, I) error) gin.HandlerFunc {
	return call(func(s svc.Session, in I) (bool, error) { e := fn(s, in); return e == nil, e })
}
func Register(r *gin.Engine, store *svc.Store) {
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok", "version": "1.0.0"}) })
	api := r.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		limit := int64(2 << 20)
		if c.Request.URL.Path == "/api/v1/documents/upload" {
			limit = 55 << 20
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	})
	api.POST("/account", func(c *gin.Context) {
		var in svc.Credentials
		if c.ContentType() != "application/json" || c.ShouldBindJSON(&in) != nil {
			reply(c, nil, svc.Problem("请求格式无效"))
			return
		}
		v, e := store.Account(c.Request.Context(), in, c.ClientIP())
		reply(c, v, e)
	})
	api.Use(func(c *gin.Context) {
		s, e := store.Authenticate(c.Request.Context(), strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
		if e != nil {
			reply(c, nil, e)
			return
		}
		c.Set("session", s)
	})
	api.POST("/workspace", func(c *gin.Context) { w, e := session(c).Snapshot(); reply(c, w, e) })
	api.POST("/profile", change(svc.Session.UpdateProfile))
	api.POST("/profile/token-budget", change(svc.Session.UpdateTokenBudget))
	api.POST("/profile/password", change(func(s svc.Session, in struct {
		Old, New string
		Remove   bool
	}) error {
		return s.ChangePassword(in.Old, in.New, in.Remove)
	}))
	api.POST("/logout", func(c *gin.Context) {
		e := session(c).Logout(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
		reply(c, true, e)
	})
	api.GET("/models/providers", ListModelProviders)
	api.POST("/models/price", call(svc.Session.LookupPrice))
	api.POST("/models/usage", call(svc.Session.ModelUsage))
	api.POST("/models", change(svc.Session.Configure))
	api.POST("/libraries", call(svc.Session.SaveLibrary))
	api.POST("/documents/upload", upload)
	api.POST("/documents/cancel", change(func(s svc.Session, in struct{ ID string }) error { return s.CancelImport(in.ID) }))
	api.POST("/documents/edit", change(func(s svc.Session, in struct {
		Document svc.Document
		Retry    bool
	}) error {
		return s.EditDocument(in.Document, in.Retry)
	}))
	api.POST("/documents/read", call(func(s svc.Session, in svc.Range) ([]svc.Passage, error) {
		return s.Passages(in.DocumentID, in.Start, in.End)
	}))
	api.POST("/documents/remove", change(func(s svc.Session, in struct {
		ID      string
		Library bool
	}) error {
		return s.Remove(in.ID, in.Library)
	}))
	api.GET("/documents/:id/file", func(c *gin.Context) {
		var d svc.Document
		if e := session(c).Load(c.Param("id"), &d); e != nil {
			reply(c, nil, e)
			return
		}
		c.Header("Content-Disposition", "attachment")
		c.Data(200, "application/octet-stream", d.Original)
	})
	api.POST("/generations", call(svc.Session.Enqueue))
	api.POST("/generations/action", call(svc.Session.GenerationAction))
	api.POST("/courses/save", call(svc.Session.SaveCourse))
	api.POST("/plans/preview", call(svc.Session.PreviewPlan))
	api.POST("/plans/confirm", call(svc.Session.ConfirmPlan))
	api.POST("/tasks/read", change(svc.Session.Read))
	api.POST("/marks", change(svc.Session.Mark))
	api.POST("/marks/remove", change(func(s svc.Session, in struct{ ID string }) error {
		return s.RemoveMark(in.ID)
	}))
	api.POST("/search", call(svc.Session.Search))
	api.POST("/assistant", ask)
	api.POST("/messages", change(svc.Session.UpdateMessage))

	api.POST("/papers/answer", call(svc.Session.Answer))
	api.POST("/papers/review", call(svc.Session.ReviewQuestion))
}
func upload(c *gin.Context) {
	file, e := c.FormFile("file")
	if e != nil || file.Size > svc.MaxFile {
		reply(c, nil, svc.Problem("上传失败，请选择 25 MB 内的文件"))
		return
	}
	f, e := file.Open()
	if e != nil {
		reply(c, nil, e)
		return
	}
	defer f.Close()
	raw, e := io.ReadAll(f)
	if e != nil {
		reply(c, nil, e)
		return
	}
	d, e := session(c).Import(c.PostForm("library"), file.Filename, c.PostForm("mode"), raw, c.PostForm("pages"))
	reply(c, d, e)
}
func ask(c *gin.Context) {
	var in svc.Inquiry
	if c.ShouldBindJSON(&in) != nil {
		reply(c, nil, svc.Problem("请输入问题"))
		return
	}
	c.Header("Content-Type", "application/x-ndjson")
	c.Header("X-Accel-Buffering", "no")
	encoder := json.NewEncoder(c.Writer)
	response, e := session(c).Ask(in, func(text string) { encoder.Encode(gin.H{"delta": text}); c.Writer.Flush() })
	if e != nil {
		encoder.Encode(gin.H{"error": message(e)})
		return
	}
	encoder.Encode(gin.H{"message": response})
}
