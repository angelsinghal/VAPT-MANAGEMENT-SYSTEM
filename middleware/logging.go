package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		gin.DefaultWriter.Write([]byte("[request] method=" + c.Request.Method + " path=" + c.Request.URL.Path + " status=" + strconv.Itoa(c.Writer.Status()) + " latency=" + latency.String() + "\n"))
	}
}
