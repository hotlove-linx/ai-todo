package main

import (
	"fmt"
	"log"

	"todo-server/config"
	"todo-server/middleware"
	"todo-server/models"
	"todo-server/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ensureDatabase(cfg *config.Config) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.Username, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	db.Exec("CREATE DATABASE IF NOT EXISTS " + cfg.Database.DBName + " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	sqlDB, _ := db.DB()
	sqlDB.Close()
}

func main() {
	cfg := config.Load()

	// Ensure database exists
	ensureDatabase(cfg)

	// Connect to database
	db, err := gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(
		&models.User{},
		&models.Task{},
		&models.Category{},
		&models.Reminder{},
		&models.RepeatRule{},
	); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	log.Println("数据库迁移完成")

	// Setup Gin
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggerMiddleware())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Setup routes
	routes.SetupRoutes(r, db, cfg)

	// Start server
	fmt.Printf("服务启动在 %s\n", cfg.Server.Port)
	if err := r.Run(cfg.Server.Port); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
