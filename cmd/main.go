package main

import (
	"fmt"
	"os"

	"winner-spider/internal/app"
)

// 使用方式：
//
//	go run ./cmd/main.go                    # 本地開發模式，使用默認值
//	go run ./cmd/main.go 127.0.0.1:2379     # 連接 ETCD 配置中心
//	./spider 192.168.1.100:2379             # 生產環境部署
func main() {
	var etcdAddr string

	// 解析命令行參數
	if len(os.Args) > 1 {
		etcdAddr = os.Args[1]
		fmt.Printf("使用 ETCD 配置中心: %s\n", etcdAddr)
	} else {
		fmt.Println("未指定 ETCD 地址，使用本地默認配置")
	}

	app.New(etcdAddr).Run()
}
