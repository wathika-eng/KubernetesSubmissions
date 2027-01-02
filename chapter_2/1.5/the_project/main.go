package main

import (
	"log"
	"sync/atomic"
	"time"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := router()
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("Could not start server: %s", err.Error())
	}
}

func router() *gin.Engine {
	w := gin.Default()
	var pong atomic.Int64

	w.GET("/", func(ctx *gin.Context) {
		now := time.Now().UTC().String()
		templ.Handler(Time(now)).ServeHTTP(ctx.Writer, ctx.Request)
	})
	w.GET("/pingpong", func(ctx *gin.Context) {
		current := pong.Add(1)
		ctx.JSON(200, gin.H{
			"pong": current,
		})
	})
	return w
}
