package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateTask(c *gin.Context) {
	json := map[string]string{"message": "task created"}
	c.JSON(http.StatusOK, json)
}


func GetTasks(c *gin.Context) {
	json := map[string]any{"tasks": "......."}
	c.JSON(http.StatusOK, json)
}
func GetTask(c *gin.Context) {
	task, _status := c.Params.Get("id")
	json := map[string]any{"task": task, "status": _status}
	c.JSON(http.StatusOK, json)
}

func DeleteTask(c *gin.Context) {
	status := map[string]any{"task": ".......", "status": "task deleted"}
	c.JSON(http.StatusOK, status)
}

func EditTask(c *gin.Context) {
	status := map[string]any{"task": ".......", "status": "task edited"}
	c.JSON(http.StatusOK, status)
}


