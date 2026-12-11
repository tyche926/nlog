// nlog 后端服务入口。
// 启动顺序：加载配置 → 连接 MySQL（重试）→ 连接 Redis → 导出目录就绪
// → 启动导出 Worker 与定时任务 → HTTP 服务 → 优雅退出。
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/tyche926/nlog/internal/config"
	"github.com/tyche926/nlog/internal/cron"
	"github.com/tyche926/nlog/internal/queue"
	"github.com/tyche926/nlog/internal/repository"
	"github.com/tyche926/nlog/internal/router"
	"github.com/tyche926/nlog/internal/service"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	db := mustConnectMySQL(cfg)
	rdb := mustConnectRedis(cfg)

	// 导出目录就绪
	if err := os.MkdirAll(cfg.ExportDir, 0o755); err != nil {
		log.Fatalf("创建导出目录 %s 失败: %v", cfg.ExportDir, err)
	}

	// 异步导出 Worker（2 个并发）+ 定时任务（回收站清理/导出文件清理）
	exportRepo := repository.NewExportRepo(db)
	exportSvc := service.NewExportService(cfg,
		repository.NewNoteRepo(db), repository.NewNotebookRepo(db), exportRepo)
	queue.StartExportWorkers(2, exportRepo, exportSvc)
	cron.New(
		repository.NewTrashRepo(db),
		exportRepo,
		&cron.RemoveExportFileService{Remove: exportSvc.RemoveFile},
	).Start()

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router.New(cfg, db, rdb),
	}

	go func() {
		log.Printf("nlog server listening on :%s (env=%s)", cfg.AppPort, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP 服务异常退出: %v", err)
		}
	}()

	// 优雅退出：等待中断信号 → 30s 内排空连接
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("收到退出信号，正在关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("服务关闭异常: %v", err)
	}
	log.Println("服务已退出")
}

func mustConnectMySQL(cfg *config.Config) *gorm.DB {
	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= 10; attempt++ {
		db, err = gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
			Logger: gormlogger.Default.LogMode(gormlogger.Warn),
		})
		if err == nil {
			sqlDB, perr := db.DB()
			if perr == nil {
				sqlDB.SetMaxIdleConns(10)
				sqlDB.SetMaxOpenConns(100)
				sqlDB.SetConnMaxLifetime(time.Hour)
			}
			log.Printf("MySQL 连接成功: %s:%s/%s", cfg.DBHost, cfg.DBPort, cfg.DBName)
			return db
		}
		log.Printf("MySQL 连接失败（第 %d/10 次）：%v，3 秒后重试", attempt, err)
		time.Sleep(3 * time.Second)
	}
	log.Fatalf("MySQL 连接失败: %v", err)
	return nil
}

func mustConnectRedis(cfg *config.Config) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr(),
		Password: cfg.RedisPassword,
	})
	if rdb == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		// v0.1：Redis 不可用不阻断启动（限流/缓存/白名单降级，见开发日志）
		log.Printf("[warn] Redis 连接失败（将以降级模式运行）: %v", err)
		return nil
	}
	log.Printf("Redis 连接成功: %s", cfg.RedisAddr())
	return rdb
}
