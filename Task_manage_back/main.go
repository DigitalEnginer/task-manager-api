package main

import (
	"task-manage-back/config"
	"task-manage-back/handlers"
	"task-manage-back/middleware" 

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	r := gin.Default()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/boards", handlers.CreateBoard)
		protected.GET("/boards", handlers.GetBoards)
		protected.GET("/boards/:id", handlers.GetBoardByID)
		protected.PUT("/boards/:id", handlers.UpdateBoard)
		protected.DELETE("/boards/:id", handlers.DeleteBoard)

		protected.POST("/tasks", handlers.CreateTask)
		protected.GET("/tasks", handlers.GetTasks)
		protected.GET("/tasks/:id", handlers.GetTaskByID)
		protected.PUT("/tasks/:id", handlers.UpdateTask)
		protected.DELETE("/tasks/:id", handlers.DeleteTask)
	}

	r.Run(":8080")
}