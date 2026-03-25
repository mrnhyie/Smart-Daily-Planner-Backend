package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func StatusHandler(c *gin.Context) {
	json := map[string]string{"host": "localhost", "port": "8000", "status": "running"}
	c.JSON(http.StatusOK, json)
}
