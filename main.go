package main

import (
	"log"

	_ "github.com/Sh-Annn/basicService/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"     // swagger embed files
	ginSwagger "github.com/swaggo/gin-swagger" // gin-swagger middleware
)

// @title			Swagger Example API
// @version		1.0
// @description	This is a sample server celler server.
// @host			localhost:8080
// @BasePath		/api/v1
func main() {
	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		v1.GET("/ping", ping)
		v1.GET("/user/:id", getUser)
	}

	log.Println("Server Run at 0.0.0.0:8080")
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.Run("0.0.0.0:8080")
}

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

// Ping godoc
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
