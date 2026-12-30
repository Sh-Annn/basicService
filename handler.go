package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
//	@Success		200	{object}	map[string]User
//	@Router			/user/{id} [get]
func getUser(db *gorm.DB) func(*gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")

		ctx := context.Background()
		user, err := gorm.G[User](db).Where("id = ?", id).First(ctx)
		if err != nil {
			log.Println("查询发生错误 err:", err)
			c.JSON(404, gin.H{"message": "error"})
		}
		c.JSON(200, gin.H{"user": user})
	}
}

// User godoc
//
//	@Summary		updateUser
//	@Description	返回用户ID
//	@Tags			system
//	@Param			id	path	 int	true	"用户ID"
//	@Param			age	query	 int	true	"用户Age"
//	@Produce		json
//	@Success		200	{object}	map[string]User
//	@Router			/user/{id} [post]
func updateUser(db *gorm.DB) func(*gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")
		age := c.Query("age")

		var user User
		err := db.Model(&user).
			Clauses(clause.Returning{}).
			Where("id = ?", id).
			Update("age", age).Error

		if err != nil {
			log.Println("更新发生错误 err:", err)
			c.JSON(404, gin.H{"message": "error"})
		}
		log.Println("user:", user)
		c.JSON(200, gin.H{"user": user})
	}
}

// User godoc
//
//	@Summary		deleteUser
//	@Description	返回用户ID
//	@Tags			system
//	@Param			id	path	 int	true	"用户ID"
//	@Produce		json
//	@Success		200	{object}	map[string]User
//	@Router			/user/{id} [delete]
func deleteUser(db *gorm.DB) func(*gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")

		var user User

		err := db.Clauses(clause.Returning{}).Where("id = ?", id).Delete(&user).Error

		if err != nil {
			log.Println("更新发生错误 err:", err)
			c.JSON(404, gin.H{"message": "error"})
		}
		log.Println("user:", user)
		c.JSON(200, gin.H{"user": user})
	}
}
