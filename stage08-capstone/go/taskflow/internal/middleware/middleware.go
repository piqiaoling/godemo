package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"godemo/stage08-capstone/go/taskflow/internal/apperr"
	"godemo/stage08-capstone/go/taskflow/internal/auth"
)

const uidKey = "uid"

func UID(c *gin.Context) int64 {
	uid, _ := c.Get(uidKey)
	v, _ := uid.(int64)
	return v
}

func RequestIDAndLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = fmt.Sprintf("%d", time.Now().UnixNano())
		}
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		start := time.Now()
		c.Next()
		slog.Info("request",
			"request_id", id,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		appErr, ok := c.Errors.Last().Err.(*apperr.AppError)
		if !ok {
			appErr = apperr.New(http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		}
		c.AbortWithStatusJSON(appErr.Status, gin.H{"code": appErr.Code, "message": appErr.Message})
	}
}

func Fail(c *gin.Context, err error) {
	var appErr *apperr.AppError
	if !errors.As(err, &appErr) {
		appErr = apperr.New(http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
	}
	_ = c.Error(appErr)
}

func Auth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			Fail(c, apperr.Unauthorized)
			return
		}
		uid, err := auth.ParseToken(jwtSecret, strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			Fail(c, apperr.Unauthorized)
			return
		}
		c.Set(uidKey, uid)
		c.Next()
	}
}

func LoginRateLimit(perSecond int) gin.HandlerFunc {
	tokens := make(chan struct{}, perSecond)
	for range perSecond {
		tokens <- struct{}{}
	}
	go func() {
		ticker := time.NewTicker(time.Second / time.Duration(perSecond))
		defer ticker.Stop()
		for range ticker.C {
			select {
			case tokens <- struct{}{}:
			default:
			}
		}
	}()
	return func(c *gin.Context) {
		select {
		case <-tokens:
			c.Next()
		default:
			Fail(c, apperr.TooMany)
		}
	}
}
