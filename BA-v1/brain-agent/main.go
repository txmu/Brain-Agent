package main

import (
	"brain-agent/internal/config"
	"brain-agent/internal/server"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// 1. 初始化结构化日志
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// 2. 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// 3. 创建服务器实例 - [修正点 1]
	// 将 logger 传递给 NewServer
	srv := server.NewServer(cfg, logger)

	// 4. 启动服务器 (在goroutine中) - [修正点 2]
	// 使用 go 关键字启动，并且不再接收返回值
	go srv.Start()

	// 5. 等待中断信号以实现优雅停机
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutdown signal received, starting graceful shutdown")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("server exited properly")
}
