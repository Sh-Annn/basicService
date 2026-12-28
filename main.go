package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/Sh-Annn/basicService/docs"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
	swaggerFiles "github.com/swaggo/files"     // swagger embed files
	ginSwagger "github.com/swaggo/gin-swagger" // gin-swagger middleware
)

// @title			Swagger Example API
// @version		1.0
// @description	This is a sample server celler server.
// @host			localhost:8080
// @BasePath		/api/v1
func main() {
	cfg := pq.Config{
		Host:           "localhost",
		Port:           5432,
		User:           "root",
		Password:       "secret",
		Database:       "basicservice",
		SSLMode:        "disable",
		ConnectTimeout: 5 * time.Second,
	}
	conn, err := pq.NewConnectorConfig(cfg)
	if err != nil {
		panic(err)
	}

	db := sql.OpenDB(conn)
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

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
