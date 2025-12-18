package routes

import (
	"notes_app/handlers"
	"notes_app/middleware"

	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine) {
	// Initialize your routes here
	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
			// auth.POST("/logout", handlers.Logout)
			auth.POST("/forgot-password", handlers.ForgotPassword)
			auth.POST("/reset-password", handlers.ResetPassword)
		}

		//api protected routes

		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			// User routes
			protected.GET("/change-password", handlers.ChangePassword)
			protected.POST("/notes", handlers.Createnote)
			protected.GET("/notes", handlers.Getnote)
			protected.GET("/notes/:id", handlers.Getnotes)
			protected.PUT("/notes/:id", handlers.Updatenote)
			protected.DELETE("/notes/:id", handlers.Deletenote)
		}
	}
}
