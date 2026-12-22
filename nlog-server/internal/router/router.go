// Package router 路由注册。
// 中间件顺序：RequestID → Recovery → Logger → CORS → RateLimit → (Auth 受保护组)。
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/tyche926/nlog/internal/config"
	"github.com/tyche926/nlog/internal/controller"
	"github.com/tyche926/nlog/internal/mcp"
	"github.com/tyche926/nlog/internal/middleware"
	"github.com/tyche926/nlog/internal/pkg/version"
	"github.com/tyche926/nlog/internal/repository"
	"github.com/tyche926/nlog/internal/service"
)

func New(cfg *config.Config, db *gorm.DB, rdb *redis.Client) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if !cfg.IsProd() {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()
	r.MaxMultipartMemory = 8 << 20 // 导入文件读取上限 8MB（100 个 × 64KB 足够）

	r.Use(middleware.RequestID(), middleware.Recovery(), middleware.Logger(), middleware.CORS(cfg.CORSOrigins))

	// ---- 依赖装配 ----
	userRepo := repository.NewUserRepo(db)
	nbRepo := repository.NewNotebookRepo(db)
	noteRepo := repository.NewNoteRepo(db)
	trashRepo := repository.NewTrashRepo(db)
	exportRepo := repository.NewExportRepo(db)

	authSvc := service.NewAuthService(cfg, rdb, userRepo)
	nbSvc := service.NewNotebookService(rdb, nbRepo)
	noteSvc := service.NewNoteService(rdb, noteRepo, nbRepo)
	trashSvc := service.NewTrashService(rdb, trashRepo, noteRepo, nbRepo)
	exportSvc := service.NewExportService(cfg, noteRepo, nbRepo, exportRepo)
	tokenSvc := service.NewTokenService(db)

	authCtl := controller.NewAuthController(authSvc)
	nbCtl := controller.NewNotebookController(nbSvc)
	noteCtl := controller.NewNoteController(noteSvc)
	trashCtl := controller.NewTrashController(trashSvc)
	exportCtl := controller.NewExportController(cfg, noteSvc, exportSvc)
	kbCtl := controller.NewKnowledgeController()
	tokenCtl := controller.NewTokenController(tokenSvc)

	api := r.Group("/api/v1")
	api.Use(middleware.RateLimit(rdb, 100))

	// 健康检查（供容器 HEALTHCHECK），返回代码版本信息
	api.GET("/health", func(c *gin.Context) {
		if err := db.Exec("SELECT 1").Error; err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "msg": "数据库不可用"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "ok",
			"data": gin.H{
				"version":    version.Version,
				"git_commit": version.GitCommit,
				"build_time": version.BuildTime,
			},
		})
	})

	// ---- 认证（未登录，登录/注册单独收紧限流 20次/分钟） ----
	auth := api.Group("/auth")
	auth.Use(middleware.RateLimit(rdb, 20))
	{
		auth.POST("/register", authCtl.Register)
		auth.POST("/login", authCtl.Login)
		auth.POST("/refresh", authCtl.Refresh)
	}

	// ---- 受保护路由 ----
	authed := api.Group("")
	authed.Use(middleware.AuthMiddleware(rdb, cfg.JWTSecret))
	{
		authed.POST("/auth/logout", authCtl.Logout)

		authed.GET("/notebooks", nbCtl.Tree)
		authed.POST("/notebooks", nbCtl.Create)
		authed.PUT("/notebooks/:id", nbCtl.Rename)
		authed.PUT("/notebooks/:id/sort", nbCtl.Sort)
		authed.DELETE("/notebooks/:id", nbCtl.Trash)

		authed.GET("/notes", noteCtl.List)
		authed.POST("/notes", noteCtl.Create)
		authed.POST("/notes/import", noteCtl.Import)
		authed.GET("/notes/:id", noteCtl.Detail)
		authed.PUT("/notes/:id", noteCtl.Update)
		authed.PUT("/notes/:id/move", noteCtl.Move)
		authed.DELETE("/notes/:id", noteCtl.Trash)
		authed.GET("/notes/:id/export", exportCtl.Single)

		// API Token 管理（供 MCP 鉴权，明文仅创建时返回一次）
		authed.POST("/tokens", tokenCtl.Create)
		authed.GET("/tokens", tokenCtl.List)
		authed.DELETE("/tokens/:id", tokenCtl.Delete)

		authed.GET("/trash", trashCtl.List)
		authed.POST("/trash/restore", trashCtl.Restore)
		authed.DELETE("/trash/items", trashCtl.DeleteForever)
		authed.DELETE("/trash/empty", trashCtl.Empty)

		authed.POST("/export/tasks", exportCtl.CreateTask)
		authed.GET("/export/tasks/:task_no", exportCtl.TaskStatus)
		authed.GET("/export/tasks/:task_no/download", exportCtl.Download)
		authed.DELETE("/export/tasks/:task_no", exportCtl.DeleteTask)

		// 知识库 v0.1 预留：统一 501
		authed.GET("/knowledge/stats", kbCtl.Stats)
		authed.POST("/knowledge/search", kbCtl.Search)
		authed.POST("/knowledge/ask", kbCtl.Ask)
		authed.POST("/knowledge/rebuild", kbCtl.Rebuild)
		authed.GET("/knowledge/tasks/:task_id", kbCtl.TaskStatus)
		authed.POST("/knowledge/notes/:id/reindex", kbCtl.Reindex)
	}

	// ---- 内嵌 MCP Server（Streamable HTTP，API Token 鉴权）----
	// 支持 JSON-RPC 的 POST / SSE 的 GET / 会话关闭的 DELETE。
	mcpHandler := mcp.NewStreamableHTTPHandler(noteSvc, nbSvc)
	r.Any("/mcp", middleware.APITokenAuth(tokenSvc), gin.WrapH(mcpHandler))

	return r
}
