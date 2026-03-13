package routes

import (
	"todo-server/config"
	"todo-server/handlers"
	"todo-server/middleware"
	"todo-server/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	// Services
	authService := services.NewAuthService(db, cfg)
	taskService := services.NewTaskService(db)
	categoryService := services.NewCategoryService(db)
	reminderService := services.NewReminderService(db)
	repeatRuleService := services.NewRepeatRuleService(db)
	statsService := services.NewStatsService(db)

	// Handlers
	authHandler := handlers.NewAuthHandler(authService)
	taskHandler := handlers.NewTaskHandler(taskService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	reminderHandler := handlers.NewReminderHandler(reminderService)
	repeatRuleHandler := handlers.NewRepeatRuleHandler(repeatRuleService)
	statsHandler := handlers.NewStatsHandler(statsService)

	api := r.Group("/api")

	// Public routes (no auth required)
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	// Protected routes (auth required)
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// Auth
		protected.POST("/auth/logout", authHandler.Logout)
		protected.PUT("/user/password", authHandler.ChangePassword)

		// Tasks
		tasks := protected.Group("/tasks")
		{
			tasks.POST("", taskHandler.Create)
			tasks.GET("", taskHandler.List)
			tasks.GET("/:id", taskHandler.GetByID)
			tasks.PUT("/:id", taskHandler.Update)
			tasks.DELETE("/:id", taskHandler.Delete)
			tasks.PUT("/:id/complete", taskHandler.Complete)
			tasks.PUT("/:id/restore", taskHandler.Restore)

			// Reminders under tasks
			tasks.POST("/:id/reminders", reminderHandler.Create)
			tasks.GET("/:id/reminders", reminderHandler.ListByTask)

			// Repeat rules under tasks
			tasks.POST("/:id/repeat", repeatRuleHandler.Create)
		}

		// Categories
		categories := protected.Group("/categories")
		{
			categories.POST("", categoryHandler.Create)
			categories.GET("", categoryHandler.List)
			categories.PUT("/:id", categoryHandler.Update)
			categories.DELETE("/:id", categoryHandler.Delete)
		}

		// Reminders (standalone)
		reminders := protected.Group("/reminders")
		{
			reminders.PUT("/:id", reminderHandler.Update)
			reminders.DELETE("/:id", reminderHandler.Delete)
			reminders.GET("/pending", reminderHandler.GetPending)
		}

		// Repeat rules (standalone)
		repeatRules := protected.Group("/repeat-rules")
		{
			repeatRules.PUT("/:id", repeatRuleHandler.Update)
			repeatRules.DELETE("/:id", repeatRuleHandler.Delete)
		}

		// Stats
		stats := protected.Group("/stats")
		{
			stats.GET("/overview", statsHandler.GetOverview)
			stats.GET("/category", statsHandler.GetCategoryStats)
			stats.GET("/trend", statsHandler.GetTrend)
			stats.GET("/priority", statsHandler.GetPriorityStats)
		}
	}
}
