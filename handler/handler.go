package handler

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"math/big"
	"net/http"
	"strings"
	"time"
	"url_shortner/db"
	"url_shortner/models"
	redisdb "url_shortner/redis"
	"url_shortner/utils"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type URLForm struct {
	Key string `json:"key"`
	URL string `json:"url"`
}

// /user_id-url_id-uuid
func GetURIHandler(c *gin.Context) {
	id := c.Param("id")
	// search in redis
	ctx := context.Background()
	redis_str := redisdb.RDB.Get(ctx, id)
	val2, err := redis_str.Result()
	if err == redis.Nil {

		model := models.UrlModel{}

		if err := db.DB.Where("url_key=?", id).Find(&model).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			}
			return
		}
		// add it in redis
		c.Redirect(http.StatusPermanentRedirect, model.URL)
		pCtx := context.Background()
		ctx, _ := context.WithTimeout(pCtx, time.Duration(time.Second*2))

		n, err := rand.Int(rand.Reader, big.NewInt(100))
		if err != nil {
			log.Default().Println(err)
			return
		}
		redisdb.RDB.Set(ctx, id, model.URL, time.Duration(int64((time.Minute*5))+n.Int64()))
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	} else {
		// Found
		c.Redirect(http.StatusPermanentRedirect, val2)
	}

}

func PostURIHandler(c *gin.Context) {
	form := URLForm{}
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !strings.HasPrefix(form.URL, "https://") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Url"})
		return
	}

	for _ = range 5 {
		url_model := models.UrlModel{}
		key, err := utils.RandomIdGenerator(8)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if err := db.DB.Where("url_key=?", key).Find(&url_model).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			// add it in redis
			c.JSON(http.StatusCreated, gin.H{"data": url_model})

			return

		}

	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "maximum collision detected"})
}
