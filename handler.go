package main

import (
	"github.com/gin-gonic/gin"
)

// Ping godoc
//
//	@Summary		Ping
//	@Description	返回 pong
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	map[string]string
//	@Router			/ping [get]
func ping(c *gin.Context) {
	c.JSON(200, gin.H{"message": "pong"})
}

// User godoc
//
//	@Summary		getUser
//	@Description	返回用户ID
//	@Tags			system
//	@Param			id	path	 int	true	"用户ID"
//	@Produce		json
//	@Success		200	{object}	map[string]string
//	@Router			/user/{id} [get]
func getUser(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"message": id})
}
