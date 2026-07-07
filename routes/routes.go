package routes

import (
	"github.com/angel/vapt-management-system/config"
	"github.com/angel/vapt-management-system/internal/controller"
	"github.com/angel/vapt-management-system/middleware"
	"github.com/angel/vapt-management-system/internal/repository"
	"github.com/angel/vapt-management-system/internal/service"
	jwtpkg "github.com/angel/vapt-management-system/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func SetupRouter(cfg *config.Config, router *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	jwtManager := jwtpkg.NewManager(cfg.JWT.Secret)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	evidenceRepo := repository.NewEvidenceRepository(db)
	reportRepo := repository.NewReportRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	checklistRepo := repository.NewChecklistRepository(db)
	auditLogRepo := repository.NewAuditLogRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	fileMetadataRepo := repository.NewFileMetadataRepository(db)

	// Base Services
	auditLogService := service.NewAuditLogService(auditLogRepo)
	notificationService := service.NewNotificationService(notificationRepo, rdb)

	// Main Services
	authService := service.NewAuthService(cfg, userRepo, jwtManager, auditLogService)
	userService := service.NewUserService(cfg, userRepo, notificationService, auditLogService)
	checklistService := service.NewChecklistService(checklistRepo, auditLogService)
	taskService := service.NewTaskService(taskRepo, userRepo, auditLogService, notificationService)
	evidenceService := service.NewEvidenceService(cfg, evidenceRepo, taskRepo, checklistRepo, fileMetadataRepo, auditLogService, userRepo)
	reportService := service.NewReportService(cfg, reportRepo, taskRepo, userRepo, fileMetadataRepo, auditLogService, notificationService)
	reviewService := service.NewReviewService(reviewRepo, reportRepo, taskRepo, notificationService, auditLogService, userRepo)
	dashboardService := service.NewDashboardService(userRepo, taskRepo)

	// Controllers
	authController := controller.NewAuthController(authService)
	userController := controller.NewUserController(userService)
	checklistController := controller.NewChecklistController(checklistService)
	taskController := controller.NewTaskController(taskService)
	evidenceController := controller.NewEvidenceController(evidenceService)
	reportController := controller.NewReportController(reportService)
	reviewController := controller.NewReviewController(reviewService)
	dashboardController := controller.NewDashboardController(dashboardService)
	auditLogController := controller.NewAuditLogController(auditLogService)

	api := router.Group("/api")
	{
		api.POST("/auth/login", authController.Login)

		authenticated := api.Group("")
		authenticated.Use(middleware.JWTAuth(jwtManager))
		{
			authenticated.POST("/auth/change-password", authController.ChangePassword)
			authenticated.GET("/users", middleware.RequireRole("ADMIN"), userController.ListUsers)
			authenticated.POST("/users", middleware.RequireRole("ADMIN"), userController.CreateUser)
			authenticated.PUT("/users/:id", middleware.RequireRole("ADMIN"), userController.UpdateUser)
			authenticated.DELETE("/users/:id", middleware.RequireRole("ADMIN"), userController.DeleteUser)

			authenticated.POST("/tasks", middleware.RequireRole("ADMIN"), taskController.CreateTask)
			authenticated.GET("/tasks", taskController.ListTasks)
			authenticated.GET("/tasks/:id", taskController.GetTask)
			authenticated.POST("/tasks/:id/assign-auditor", middleware.RequireRole("ADMIN"), taskController.AssignAuditor)
			authenticated.POST("/tasks/:id/assign-reviewer", middleware.RequireRole("ADMIN"), taskController.AssignReviewer)

			authenticated.POST("/tasks/:id/checklists/:checklistId/evidence", evidenceController.UploadEvidence)
			authenticated.GET("/tasks/:id/evidence", evidenceController.ListEvidence)
			authenticated.GET("/evidence/:id/download", evidenceController.DownloadEvidence)
			authenticated.DELETE("/evidence/:id", evidenceController.DeleteEvidence)

			authenticated.GET("/checklists", checklistController.ListChecklist)
			
			authenticated.POST("/tasks/:id/reports", reportController.CreateOrUpdateReport)
			authenticated.GET("/tasks/:id/report", reportController.GetTaskReport)
			authenticated.GET("/reports/:id/download", reportController.DownloadReport)
			
			authenticated.POST("/tasks/:id/reviews", reviewController.CreateReview)
			authenticated.GET("/tasks/:id/reviews", reviewController.GetReviews)
			authenticated.PUT("/tasks/:id/reviews",reviewController.UpdateReview)

			authenticated.GET("/dashboard/admin", middleware.RequireRole("ADMIN"), dashboardController.GetAdminDashboard)
			authenticated.GET("/audit-logs", middleware.RequireRole("ADMIN"), auditLogController.ListLogs)
		}
	}
}
