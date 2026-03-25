package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AllUsers(c *gin.Context) {
	data := map[string]string{}
	c.JSON(http.StatusOK, data)
}

func AddUser(c *gin.Context) {
	data := map[string]string{}
	c.JSON(http.StatusOK, data)
}

func FetchUser(c *gin.Context) {
	data := map[string]string{}
	c.JSON(http.StatusOK, data)
}

func DeleteUser(c *gin.Context) {
	data := map[string]string{}
	c.JSON(http.StatusOK, data)
}

func UpdateUser(c *gin.Context) {
	data := map[string]string{}
	c.JSON(http.StatusOK, data)
}