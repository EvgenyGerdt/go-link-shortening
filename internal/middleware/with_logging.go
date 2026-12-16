package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func WithLogging(logger *zap.SugaredLogger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		url := c.Request.URL.String()
		method := c.Request.Method

		c.Next()

		end := time.Now()
		latency := end.Sub(start)
		statusCode := c.Writer.Status()
		requestSize := c.Writer.Size()

		logger.Infow("Request info: ",
			"url", url,
			"method", method,
			"statusCode", statusCode,
			"latency", latency,
			"size", requestSize,
		)
	}
}
