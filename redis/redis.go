package redisdb

import (
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

func OpenRedisConnection() {
	Addr := os.Getenv("REDIS_ADDR")
	PASSWORD := os.Getenv("REDIS_PASSWORD")
	DB_str := os.Getenv("REDIS_DB")
	DB, err := strconv.ParseInt(DB_str, 10, 64)
	if err != nil {
		panic(err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: PASSWORD, // no password set
		DB:       int(DB),  // use default DB
	})
	RDB = rdb

}
