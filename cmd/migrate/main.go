package main

import (
	"flag"
	"fmt"
	"os"

	"goseed/internal/config"
	"goseed/internal/database"
)

func main() {
	urlOnly := flag.Bool("url", false, "仅输出数据库URL")
	flag.Parse()

	if err := config.InitConfig(""); err != nil {
		fmt.Fprintf(os.Stderr, "配置初始化失败: %v\n", err)
		os.Exit(1)
	}
	defer config.CloseEtcd()

	if *urlOnly {
		fmt.Print(database.GetMigrationURL())
		return
	}

	flag.Usage()
}
