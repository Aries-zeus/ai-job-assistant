package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/agent/server/config"
	"github.com/agent/server/internal/handler"
	"github.com/agent/server/internal/middleware"
	"github.com/agent/server/internal/repository"
	"github.com/agent/server/internal/service"
	"github.com/agent/server/internal/ws"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. 加载配置
	cfg := config.Load()

	// 2. 初始化数据库
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DB.Host, cfg.DB.Port, cfg.DB.User, cfg.DB.Password, cfg.DB.Name,
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("[致命错误] 数据库连接失败: %v", err)
	}
	log.Println("[启动] 数据库连接成功")

	// 3. 自动迁移
	if err := repository.AutoMigrate(db); err != nil {
		log.Fatalf("[致命错误] 数据库迁移失败: %v", err)
	}
	log.Println("[启动] 数据库迁移完成")

	// 4. 初始化各层
	resumeRepo := repository.NewResumeRepo(db)
	interviewRepo := repository.NewInterviewRepo(db)

	agentClient := service.NewAgentClient(cfg.Agent.Host, cfg.Agent.Port)
	resumeSvc := service.NewResumeService(resumeRepo, agentClient, cfg.Upload.Dir)
	interviewSvc := service.NewInterviewService(interviewRepo, resumeRepo, agentClient)

	hub := ws.NewHub()
	go hub.Run()

	resumeHandler := handler.NewResumeHandler(resumeSvc)
	interviewHandler := handler.NewInterviewHandler(interviewSvc, hub)

	// 5. 配置 Gin 路由
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	// 简历路由
	api := r.Group("/api")
	{
		resumes := api.Group("/resumes")
		{
			resumes.POST("/upload", resumeHandler.Upload)
			resumes.GET("", resumeHandler.List)
			resumes.GET("/:id", resumeHandler.GetByID)
			resumes.POST("/:id/analyze", resumeHandler.Analyze)
			resumes.GET("/:id/analysis", resumeHandler.GetAnalysis)
		}

		interviews := api.Group("/interviews")
		{
			interviews.POST("", interviewHandler.Create)
			interviews.GET("/:id", interviewHandler.GetByID)
			interviews.GET("/:id/ws", interviewHandler.WebSocket)
			interviews.POST("/:id/end", interviewHandler.End)
			interviews.GET("/:id/report", interviewHandler.GetReport)
		}
	}

	// 6. 启动 HTTP 服务 + 优雅关闭
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	go func() {
		log.Printf("[启动] Go Server 监听 %s (env=%s)", addr, cfg.Server.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[致命错误] 服务启动失败: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[关闭] 收到信号，开始优雅关闭...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[关闭] 强制关闭: %v", err)
	}
	log.Println("[关闭] 服务已停止")
}
