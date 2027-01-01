package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type User struct {
	ID       uint64    `gorm:"primaryKey"` // 唯一ID
	Username string    `gorm:"not null"`   // 姓名
	Password string    `gorm:"not null"`
	CreateAt time.Time // 创建时间
	UpdateAt time.Time // 最后更新时间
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

type CreateUserRequest struct {
	Username string `form:"username" binding:"required" example:"user"`
	Password string `form:"password" binding:"required" example:"password"`
}

// User godoc
//
//	@Summary		CreateUser
//	@Description	返回用户信息
//	@Tags			system
//	@Param			request	body	CreateUserRequest	true	"创建用户"
//	@Produce		json
//	@Success		200	{object}	map[string]CreateUserRequest
//	@Router			/user/register [post]
func CreateUser(db *gorm.DB) func(*gin.Context) {
	return func(c *gin.Context) {
		var req CreateUserRequest
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 查询数据库，确保不重复
		ctx := context.Background()
		_, err := gorm.G[User](db).Where("username = ?", req.Username).First(ctx)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				user := User{
					Username: req.Username,
					Password: req.Password,
				}
				result := db.Create(&user)
				if result.Error != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				}
			}
		}

		c.JSON(http.StatusOK, gin.H{"data": req})
	}
}

// User godoc
//
//	@Summary		getUser
//	@Description	返回用户ID
//	@Tags			system
//	@Param			id	path	int	true	"用户ID"
//	@Produce		json
//	@Success		200	{object}	map[string]User
//	@Router			/user/{id} [get]
func GetUser(db *gorm.DB) func(*gin.Context) {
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
//	@Param			id	path	int	true	"用户ID"
//	@Param			password	query	string	true	"用户密码"
//	@Produce		json
//	@Success		200	{object}	map[string]User
//	@Router			/user/{id} [post]
func UpdateUser(db *gorm.DB) func(*gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")
		passwd := c.Query("password")

		var user User
		err := db.Model(&user).
			Clauses(clause.Returning{}).
			Where("id = ?", id).
			Update("password", passwd).Error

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
//	@Param			id	path	int	true	"用户ID"
//	@Produce		json
//	@Success		200	{object}	map[string]User
//	@Router			/user/{id} [delete]
func DeleteUser(db *gorm.DB) func(*gin.Context) {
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
