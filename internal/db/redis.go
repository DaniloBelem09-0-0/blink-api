package db

import (
    "context"
    "github.com/redis/go-redis/v9"
)

func ConnectRedis(addr string) *redis.Client {
    rdb := redis.NewClient(&redis.Options{
        Addr: addr,
    })
    rdb.Ping(context.Background())
    return rdb
}
