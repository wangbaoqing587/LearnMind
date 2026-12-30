package router

import (
	"github.com/gin-gonic/gin"
	"learnmind/internal/application/service"
	"learnmind/internal/handler"
	"learnmind/web"
	"net/http"
)

func New(store *service.Store) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.SetTrustedProxies(nil)
	r.Use(gin.CustomRecovery(func(c *gin.Context, _ any) { c.AbortWithStatusJSON(500, gin.H{"error": "服务异常"}) }))
	r.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-Frame-Options", "DENY")
	})
	handler.Register(r, store)
	fs := http.FileServer(http.FS(web.Files))
	r.GET("/", gin.WrapH(fs))
	r.GET("/assets/*path", gin.WrapH(fs))
	return r
}
