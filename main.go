package main

import (
	"url_shortner/db"
	"url_shortner/handler"
	redisdb "url_shortner/redis"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func init() {
	err := db.OpenConnection()
	if err != nil {
		panic(err)
	}
}

func main() {
	r := gin.Default()
	r.Use(cors.Default())
	r.GET("/:id", handler.GetURIHandler)
	r.POST("/create", handler.PostURIHandler)
	r.Run(":8080")

	redisdb.RDB.Close()

}
