package main

import (
	"fmt"
	"log"

	"easyload/api"
	"easyload/config"
	"easyload/model"
	"easyload/service"
	"easyload/websocket"

	"os"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	config.InitDB(cfg)
	defer config.Close()

	config.InitRedis(cfg)
	config.InitMongoDB(cfg)

	// 自动迁移
	config.DB.AutoMigrate(
		&model.Admin{},
		&model.Category{},
		&model.Tool{},
		&model.Version{},
		&model.UploadChunk{},
		&model.SystemConfig{},
	)

	// 初始化默认管理员
	adminSvc := service.NewAdminService()
	adminSvc.InitDefaultAdmin()

	// 创建下载目录
	os.MkdirAll(cfg.Storage.Path, 0755)

	// 启动WebSocket Hub
	go websocket.GlobalHub.Run()

	// 设置路由
	r := api.SetupRouter()

	// 启动服务
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("易载(EasyLoad)服务启动于 %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
