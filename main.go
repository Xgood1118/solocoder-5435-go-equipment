package main

import (
	"equipment-management/internal/config"
	"equipment-management/internal/middleware"
	"equipment-management/internal/store"
	"equipment-management/internal/equipment"
	"equipment-management/internal/repair"
	"equipment-management/internal/spare"
	"equipment-management/internal/inspection"
	"equipment-management/internal/downtime"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	store.Init()

	r := gin.Default()

	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	api := r.Group("/api/v1")
	{
		equipment.RegisterRoutes(api)
		repair.RegisterRoutes(api)
		spare.RegisterRoutes(api)
		inspection.RegisterRoutes(api)
		downtime.RegisterRoutes(api)
	}

	log.Printf("设备台账管理系统启动，端口: %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
