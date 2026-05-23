package router

import (
	"embed"
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/keainya/service_temp/config"
	"github.com/keainya/service_temp/middleware"
	"github.com/keainya/service_temp/service"
)

func InitRouter(webFS embed.FS) *gin.Engine {
	cfg := config.AppConfig
	r := gin.Default()

	// ---- CORS 中间件 ----
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// ---- Session 中间件 ----
	store := cookie.NewStore([]byte(cfg.Session.Secret))
	r.Use(sessions.Sessions("note_session", store))

	// ---- 静态文件 ----
	staticFS, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	r.NoRoute(gin.WrapH(http.FileServer(http.FS(staticFS))))

	// ---- 状态检查 ----
	r.GET("/status", service.Status)

	// ---- 认证路由（无需登录） ----
	auth := r.Group("/api/auth")
	{
		auth.GET("/login", service.AuthLogin)
		auth.GET("/callback", service.AuthCallback)
		auth.POST("/logout", middleware.AuthRequired(), service.AuthLogout)
		auth.GET("/me", middleware.AuthRequired(), service.AuthMe)
	}

	// ---- 业务路由（需要登录） ----
	api := r.Group("/api")
	api.Use(middleware.AuthRequired())
	{
		// 笔记
		api.GET("/notes", service.NoteList)
		api.POST("/notes", service.NoteCreate)
		api.GET("/notes/:id", service.NoteDetail)
		api.PUT("/notes/:id", service.NoteUpdate)
		api.DELETE("/notes/:id", service.NoteDelete)
		api.POST("/notes/:id/restore", service.NoteRestore)

		// 标签
		api.GET("/tags", service.TagList)
		api.POST("/tags", service.TagCreate)
		api.PUT("/tags/:id", service.TagUpdate)
		api.DELETE("/tags/:id", service.TagDelete)
	}

	return r
}

// SetMode 设置 Gin 运行模式
func SetMode() {
	gin.SetMode(gin.ReleaseMode)
}
