package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/Sh-Annn/basicService/docs"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"

	swaggerFiles "github.com/swaggo/files"     // swagger embed files
	ginSwagger "github.com/swaggo/gin-swagger" // gin-swagger middleware

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/redis/go-redis/v9"
)

// @title			Swagger Example API
// @version		1.0
// @description	This is a sample server celler server.
// @host			localhost:8080
// @BasePath		/api/v1
func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
	defer rdb.Close()
	err := rdb.Set(ctx, "key", "1", 0).Err()
	if err != nil {
		panic(err)
	}

	val, err := rdb.Get(ctx, "key").Result()
	if err != nil {
		panic(err)
	}
	log.Println("key", val)

	// 创建数据库并新增 User 表
	gormDB := NewDB()
	if err := gormDB.AutoMigrate(&User{}); err != nil {
		log.Fatal("迁移失败")
	}

	// AddUser(gormDB)

	router := gin.Default()
	v1 := router.Group("/api/v1")
	{
		v1.GET("/ping", ping)
		v1.GET("/user/:id", getUser(gormDB))
		v1.POST("/user/:id", updateUser(gormDB))
		v1.DELETE("/user/:id", deleteUser(gormDB))
	}

	log.Println("Server Run at 0.0.0.0:8080")
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.Run("0.0.0.0:8080")
}

func NewDB() *gorm.DB {
	cfg := pq.Config{
		Host:           "postgres",
		Port:           5432,
		User:           "root",
		Password:       "yourpassword",
		Database:       "basicservice",
		SSLMode:        "disable",
		ConnectTimeout: 5 * time.Second,
	}
	conn, err := pq.NewConnectorConfig(cfg)
	if err != nil {
		panic(err)
	}

	db := sql.OpenDB(conn)

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn:       db,
		DriverName: "lib/pq",
	}), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	return gormDB
}

func AddUser(gormDB *gorm.DB) {
	// 增删改查
	users := []*User{
		{Name: "dante", Age: 20},
		{Name: "vergil", Age: 20},
	}

	result := gormDB.Create(users)
	if result.Error != nil {
		log.Fatal(result.Error)
	}
	log.Println(result.RowsAffected)
}

type User struct {
	ID       uint64    `gorm:"primaryKey"` // 唯一ID
	Name     string    `gorm:"not null"`   // 姓名
	Age      int       // 年龄
	CreateAt time.Time // 创建时间
	UpdateAt time.Time // 最后更新时间
}
