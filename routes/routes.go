package routes

import (
	"notes_app/handlers"
	"notes_app/middleware"

	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine) {
	// Initialize your routes here
	r.POST("/auth/register", handlers.Register)
	r.POST("/auth/login", handlers.Login)

	//api protected routes

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		api.POST("/notes", handlers.Createnote)
		api.GET("/notes", handlers.Getnote)
		api.GET("/notes/:id", handlers.Getnotes)
		api.PUT("/notes/:id", handlers.Updatenote)
		api.DELETE("/notes/:id", handlers.Deletenote)
	}
}
