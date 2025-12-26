package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"winner-spider/internal"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("捕獲到 panic:", r)
		}
	}()
	defer fmt.Println("Goodbye")

	// 初始化配置
	if err := internal.InitConfig(); err != nil {
		fmt.Printf("配置初始化失敗: %v\n", err)
		os.Exit(1)
	}
	defer internal.CloseEtcd()

	// 使用配置示例
	config := internal.GetConfig()
	fmt.Printf("App: %s, Env: %s, Debug: %v\n", config.App.Name, config.App.Env, config.App.Debug)

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs // 阻塞直到收到結束信號
}
