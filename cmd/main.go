package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"winner-spider/internal/config"
	"winner-spider/internal/database"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("捕獲到 panic:", r)
		}
	}()
	defer fmt.Println("Goodbye")

	// 初始化配置
	if err := config.InitConfig(); err != nil {
		fmt.Printf("配置初始化失敗: %v\n", err)
		os.Exit(1)
	}
	defer config.CloseEtcd()

	// 初始化数据库连接
	if err := database.Init(); err != nil {
		fmt.Printf("数据库初始化失败: %v\n", err)
		os.Exit(1)
	}

	// 使用配置示例
	cfg := config.GetConfig()
	fmt.Printf("App: %s, Env: %s, Debug: %v\n", cfg.App.Name, cfg.App.Env, cfg.App.Debug)

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs // 阻塞直到收到結束信號
}
