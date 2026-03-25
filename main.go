package main

import (
	"github.com/Hebron609/sdpb/db"
	"github.com/Hebron609/sdpb/handlers"
	"github.com/Hebron609/sdpb/models"
	"github.com/gin-gonic/gin"
)

func init() {
	connection := db.Connect()
	err := connection.AutoMigrate()
	if err != nil {
		return
	}
	err = connection.AutoMigrate(models.User{})
	if err != nil {
		return
	}
	err = connection.AutoMigrate(models.Task{})
	if err != nil {
		return
	}
}

func main() {
	app := gin.Default()

	v1 := app.Group("/api/v1")
	{
		v1.GET("/status", handlers.StatusHandler)
		taskRoutes := v1.Group("/tasks")
		{
			taskRoutes.GET("/", handlers.GetTasks)
			taskRoutes.POST("/", handlers.CreateTask)
		}
		usersRoutes := v1.Group("/users")
		{
			usersRoutes.GET("/", handlers.AllUsers)
		}
		userRoutes := v1.Group("/user")
		{
			userRoutes.GET("/:id", handlers.FetchUser)
			userRoutes.POST("/", handlers.AddUser)
			userRoutes.DELETE("/:id", handlers.DeleteUser)
		}
	}
	err := app.Run(":8000")
	if err != nil {
		return
	}
}
