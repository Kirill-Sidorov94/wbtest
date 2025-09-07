package router

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	internalServerErr = "internal server error"
)

type handler interface {
	Ping(c *gin.Context)
	GetOrder(c *gin.Context)
}

type Options struct {
	Handler handler
}

func New(o *Options) *gin.Engine {
	r := gin.Default()

	r.Use(handlePanic())

	r.GET("/ping", o.Handler.Ping)
	r.GET("/", func(c *gin.Context) {
        c.File("./internal/templates/index.html")
    })
	v1 := r.Group("/api/v1")
	{
		v1.GET("/orders/:uid", o.Handler.GetOrder)
	}
	return r
}

func handlePanic() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("router.handlePanic(): %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": internalServerErr})
			}
		}()
		c.Next()
	}
}
