package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"wallpaper/internal/app"
	"wallpaper/internal/config"
	"wallpaper/internal/logx"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("wallpaperd", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	configPath := fs.String("config", "config.toml", "配置文件路径")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	boot := logx.New(config.LogConfig{Level: "info", Format: "json"})
	cfg, err := config.Load(*configPath)
	if err != nil {
		boot.Error("配置加载失败", "module", "app", "err", err.Error())
		return 1
	}
	if err := config.ApplyTimezone(cfg.Timezone); err != nil {
		boot.Error("时区设置失败", "module", "app", "err", err.Error(), "timezone", cfg.Timezone)
		return 1
	}

	logger := logx.New(cfg.Log)
	application, err := app.New(cfg, logger)
	if err != nil {
		logger.Error("服务初始化失败", "module", "app", "err", err.Error())
		return 1
	}
	defer application.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("服务启动", "module", "app", "listen", cfg.Listen, "data_dir", cfg.DataDir)
	if err := application.Run(ctx); err != nil {
		logger.Error("服务退出", "module", "app", "err", err.Error())
		return 1
	}
	logger.Info("服务已停止", "module", "app")
	return 0
}
