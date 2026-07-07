package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/angel/vapt-management-system/config"
	"github.com/angel/vapt-management-system/internal/model"
	"github.com/angel/vapt-management-system/internal/repository"
	"github.com/angel/vapt-management-system/routes"
	"github.com/angel/vapt-management-system/internal/service"
	"github.com/angel/vapt-management-system/pkg/logger"
	"github.com/angel/vapt-management-system/pkg/mailer"
	"github.com/angel/vapt-management-system/worker/notification"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logg := logger.New(cfg.App.LogLevel)
	_ = logg

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	dsn := cfg.DSN()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	
	seedAdminUser(db)

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	routes.SetupRouter(cfg, router, db, rdb)
	
// Start email worker to process notification queue
	go func() {
		notificationRepo := repository.NewNotificationRepository(db)
		_ = service.NewNotificationService(notificationRepo, rdb)
		// Start the background worker that consumes from Redis and sends emails
		notification.StartEmailWorker(context.Background(), rdb, mailer.NewClient(cfg))
	}()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	port := cfg.App.Port
	if port == "" {
		port = "8080"
	}
	if err := router.Run("0.0.0.0:" + port); err != nil {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}

func seedAdminUser(db *gorm.DB) {
	var count int64
	if err := db.Model(&model.User{}).Count(&count).Error; err != nil {
		log.Printf("seed admin check failed: %v", err)
		return
	}
	if count > 0 {
		return
	}
	passwordHash, err := service.HashPassword("Admin@123")
	if err != nil {
		log.Printf("hash admin password: %v", err)
		return
	}
// Seed admin user without explicit Role assignment (role handled elsewhere)
	admin := model.User{Name: "Admin", Email: "admin@example.com", PasswordHash: passwordHash, Status: "ACTIVE"}
	if err := db.Create(&admin).Error; err != nil {
		log.Printf("create admin user: %v", err)
	}
}
