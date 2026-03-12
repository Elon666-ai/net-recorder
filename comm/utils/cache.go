package utils

import (
	"fmt"
	"strconv"
	"time"

	//"strings"
	//"encoding/json"

	"github.com/go-redis/redis"
)

var redisConn *redis.Client = nil

func InitCache(host string, port int, passwd string, db int, clear bool) error {

	redisConn = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", host, port),
		Password: passwd,
		DB:       db,
	})

	_, err := redisConn.Ping().Result()
	if err != nil {
		fmt.Printf("ping cache-server error=%v\n", err)
		redisConn.Close()
		return err
	}

	//redisConn.Select(RedisSetting.Db)
	if clear {
		redisConn.FlushDB()
		fmt.Printf("clear redis-cache. db=7\n")
	}

	return nil
}

// func FlushCache() error {

// 	conn := redis.NewClient(&redis.Options{
// 		Addr:     "localhost:6379",
// 		Password: "",
// 		DB:       7,
// 	})

// 	_, err := conn.Ping().Result()
// 	if err != nil {
// 		fmt.Printf("ping cache-server error=%v\n", err)
// 	}

// 	conn.FlushDB()
// 	fmt.Printf("clear redis-cache. db=%d\n", 7)
// 	conn.Close()

// 	return err
// }

func CloseCache() {
	if redisConn != nil {
		redisConn.Close()
		redisConn = nil
	}
}

func CacheSet(key string, value string, expire time.Duration) error {
	return redisConn.Set(key, value, expire).Err()
}

func CacheSetNX(key string, value string, expire time.Duration) error {
	return redisConn.SetNX(key, value, expire).Err()
}

func CacheGet(key string) (string, error) {
	return redisConn.Get(key).Result()
}

func CacheGetInt(key string) (int, error) {
	var v int = 0
	val, err := redisConn.Get(key).Result()
	if err == nil {
		v, _ = strconv.Atoi(val)
	}
	return v, err
}

func CacheHLen(key string) (int64, error) {
	return redisConn.HLen(key).Result()
}

func CacheDel(key string) {
	redisConn.Del(key)
}

func CacheDecr(key string) (int64, error) {
	return redisConn.Decr(key).Result()
}
func CacheDecrBy(key string, decr int64) (int64, error) {
	return redisConn.DecrBy(key, decr).Result()
}

func CacheIncr(key string) (int64, error) {
	return redisConn.Incr(key).Result()
}

func CacheIncrBy(key string, incr int64) (int64, error) {
	return redisConn.IncrBy(key, incr).Result()
}

func CacheHSet(key string, field string, value string) error {
	return redisConn.HSet(key, field, value).Err()
}
func CacheHGet(key string, field string) (string, error) {
	return redisConn.HGet(key, field).Result()
}
func CacheHAdd(key string, field string, value string) error {
	val, err := redisConn.HGet(key, field).Result()
	if err == nil {
		val += "," + value
		return redisConn.HSet(key, field, val).Err()
	} else {
		return redisConn.HSet(key, field, value).Err()
	}
}

func CacheHSetInt(key string, field string, value int) error {
	var v = fmt.Sprintf("%d", value)
	return redisConn.HSet(key, field, v).Err()
}

func CacheHIncrBy(key string, field string, incr int64) error {
	var v int64 = 0
	val, err := redisConn.HGet(key, field).Result()
	if err == nil {
		v, _ = strconv.ParseInt(val, 10, 8)
	}
	v += incr
	var vs = fmt.Sprintf("%d", v)
	return redisConn.HSet(key, field, vs).Err()
}

func CacheHGetInt(key string, field string) (int, error) {
	var v int = 0
	val, err := redisConn.HGet(key, field).Result()
	if err == nil {
		v, _ = strconv.Atoi(val)
	}

	return v, err
}

func CacheHDel(key string, field string) {
	redisConn.HDel(key, field)
}

// func CacheHIncrBy(key string, field string, incr int64) (int64, error) {
//     return redisConn.HIncrBy(key, field, incr).Result()
// }

func GetCacheHdl() *redis.Client {
	return redisConn
}

func CacheRPush(key string, value string) error {
	if redisConn != nil {
		return redisConn.RPush(key, value).Err()
	} else {
		return nil
	}
}

func CacheLPop(key string) (string, error) {
	return redisConn.LPop(key).Result()
}

func HasRedisConnection() bool {
	return redisConn != nil
}
