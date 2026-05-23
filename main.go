package main

import (
	"fmt"
	"log"

	"github.com/keainya/service_temp/config"
	"github.com/keainya/service_temp/object"
	"github.com/keainya/service_temp/router"
)

func main() {
	// 加载配置
	if err := config.Load("config.toml"); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	cfg := config.AppConfig

	if object.Database == nil {
		log.Fatal("数据库初始化失败")
	}

	router.SetMode()
	r := router.InitRouter(webFS)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("笔记系统已启动: http://localhost%s\n", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
