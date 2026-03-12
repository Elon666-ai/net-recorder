package apis

import (
	// "fmt"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"

	"mediamtx/comm/utils"
	// "mediamtx/comm/tracer"
)

func GinCors() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method

		c.Header("Access-Control-Allow-Origin", "*")
		//c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
		//c.Header("Access-Control-Allow-Headers", "*")
		//c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Cache-Control, Content-Language, Content-Type")
		//c.Header("Access-Control-Allow-Credentials", "true")

		if method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
		}
		//fmt.Println(c.Header)
		c.Next()
	}
}

func PollHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{"app": utils.APP_NAME, "version": utils.VERSION},
	})
}

func NewRouter() *gin.Engine {

	gin.SetMode("release")

	//Default returns an Engine instance with the Logger and Recovery middleware already attached.
	r := gin.Default()
	// r.Use(GinCors())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "OPTIONS", "GET"},
		AllowHeaders:     []string{"Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * 60 * 60,
	}))
	store := cookie.NewStore([]byte("dvr"))
	r.Use(sessions.Sessions("dvr", store))
	store.Options(sessions.Options{
		MaxAge: 120,
	})

	v1 := r.Group("/")
	{
		v1.GET("health", PollHealth)
	}
	api := r.Group("/api/", utils.RateLimitMiddleware())
	{
		api.POST("split-rec", ApiPostRecordSplit)
	}

	return r
}
