package handler

import (
	"net/http"
	_ "net/http/pprof"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"godemo/stage08-capstone/go/taskflow/internal/apperr"
	"godemo/stage08-capstone/go/taskflow/internal/dto"
	"godemo/stage08-capstone/go/taskflow/internal/middleware"
	"godemo/stage08-capstone/go/taskflow/internal/repository"
	"godemo/stage08-capstone/go/taskflow/internal/service"
)

func NewRouter(svc *service.Service, jwtSecret string) http.Handler {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestIDAndLog(), middleware.ErrorHandler())

	reqs := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "taskflow_http_requests_total", Help: "HTTP 请求总数",
	}, []string{"method", "route", "status"})
	duration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "taskflow_http_request_duration_seconds", Help: "HTTP 请求耗时",
	}, []string{"method", "route"})
	reg := prometheus.NewRegistry()
	reg.MustRegister(reqs, duration)
	r.Use(func(c *gin.Context) {
		start := time.Now()
		defer func() {
			route := c.FullPath()
			if route == "" {
				route = "unmatched"
			}
			reqs.WithLabelValues(c.Request.Method, route, strconv.Itoa(c.Writer.Status())).Inc()
			duration.WithLabelValues(c.Request.Method, route).Observe(time.Since(start).Seconds())
		}()
		c.Next()
	})

	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/readyz", func(c *gin.Context) { c.String(http.StatusOK, "ready") })
	r.GET("/metrics", gin.WrapH(promhttp.HandlerFor(reg, promhttp.HandlerOpts{})))
	r.GET("/debug/pprof/", gin.WrapH(http.DefaultServeMux))

	v1 := r.Group("/api/v1")
	{
		authGroup := v1.Group("")
		authGroup.Use(middleware.LoginRateLimit(5))
		authGroup.POST("/auth/register", func(c *gin.Context) {
			var req dto.RegisterReq
			if err := c.ShouldBindJSON(&req); err != nil {
				middleware.Fail(c, apperr.BadRequest("注册参数错误"))
				return
			}
			out, err := svc.Register(c.Request.Context(), req)
			if err != nil {
				middleware.Fail(c, err)
				return
			}
			c.JSON(http.StatusCreated, out)
		})
		authGroup.POST("/auth/login", func(c *gin.Context) {
			var req dto.LoginReq
			if err := c.ShouldBindJSON(&req); err != nil {
				middleware.Fail(c, apperr.BadRequest("登录参数错误"))
				return
			}
			out, err := svc.Login(c.Request.Context(), req)
			if err != nil {
				middleware.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, out)
		})

		authed := v1.Group("")
		authed.Use(middleware.Auth(jwtSecret))
		authed.GET("/me", func(c *gin.Context) {
			out, err := svc.GetUser(c.Request.Context(), middleware.UID(c))
			if err != nil {
				middleware.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, out)
		})
		authed.GET("/tasks", func(c *gin.Context) {
			page, _ := strconv.Atoi(c.Query("page"))
			size, _ := strconv.Atoi(c.Query("page_size"))
			out, err := svc.ListTasks(c.Request.Context(), middleware.UID(c), repository.ListFilter{
				Status: c.Query("status"), Tag: c.Query("tag"), Sort: c.Query("sort"),
				Page: page, PageSize: size,
			})
			if err != nil {
				middleware.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, out)
		})
		authed.POST("/tasks", func(c *gin.Context) {
			var req dto.TaskReq
			if err := c.ShouldBindJSON(&req); err != nil {
				middleware.Fail(c, apperr.BadRequest("任务参数错误"))
				return
			}
			out, err := svc.CreateTask(c.Request.Context(), middleware.UID(c), req)
			if err != nil {
				middleware.Fail(c, err)
				return
			}
			c.JSON(http.StatusCreated, out)
		})
		authed.GET("/tasks/:id", func(c *gin.Context) {
			id, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil {
				middleware.Fail(c, apperr.BadRequest("非法 id"))
				return
			}
			out, err := svc.GetTask(c.Request.Context(), middleware.UID(c), id)
			if err != nil {
				middleware.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, out)
		})
		authed.PATCH("/tasks/:id", func(c *gin.Context) {
			id, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil {
				middleware.Fail(c, apperr.BadRequest("非法 id"))
				return
			}
			var req dto.TaskPatch
			if err := c.ShouldBindJSON(&req); err != nil {
				middleware.Fail(c, apperr.BadRequest("参数错误"))
				return
			}
			out, err := svc.UpdateTask(c.Request.Context(), middleware.UID(c), id, req)
			if err != nil {
				middleware.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, out)
		})
		authed.DELETE("/tasks/:id", func(c *gin.Context) {
			id, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil {
				middleware.Fail(c, apperr.BadRequest("非法 id"))
				return
			}
			if err := svc.DeleteTask(c.Request.Context(), middleware.UID(c), id); err != nil {
				middleware.Fail(c, err)
				return
			}
			c.Status(http.StatusNoContent)
		})
		authed.GET("/stats", func(c *gin.Context) {
			out, err := svc.Stats(c.Request.Context(), middleware.UID(c))
			if err != nil {
				middleware.Fail(c, err)
				return
			}
			c.JSON(http.StatusOK, out)
		})
	}
	return r
}
