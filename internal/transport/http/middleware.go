package http

import (
	"net/http"
	"subscription-service/pkg/errors"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrorHandler — перехватывает ошибки и возвращает JSON
func ErrorHandler(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			switch e := err.(type) {
			case *errors.AppError:
				c.JSON(e.StatusCode, gin.H{"error": e.Message})
				if e.StatusCode >= 500 {
					logger.Error("внутренняя ошибка сервера", zap.String("path", c.Request.URL.Path), zap.Error(e.Err))
				}
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
				logger.Error("необработанная ошибка", zap.String("path", c.Request.URL.Path), zap.Error(err))
			}
		}
	}
}

// LoggerMiddleware — логирует HTTP-запросы
func LoggerMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		logger.Info("HTTP запрос",
			zap.Int("status", status),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Duration("latency", latency),
			zap.String("ip", c.ClientIP()),
		)
	}
}
