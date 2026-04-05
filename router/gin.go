package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/matlockx/go-http-bench/payload"
)

func init() {
	// AIDEV-NOTE: Set release mode once at init time, not per-handler creation.
	// In release mode, Gin uses json-iterator/go instead of encoding/json,
	// which may give it a slight serialization advantage over stdlib-based JSON.
	gin.SetMode(gin.ReleaseMode)

	Register(Framework{
		Name:     "gin",
		Category: CategoryFramework,
		Handler:  newGinHandler,
	})
}

func newGinHandler() http.Handler {
	// Using gin.New() instead of gin.Default() to disable
	// logger and recovery middleware for fair benchmarking.
	r := gin.New()

	r.GET("/small/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, payload.SmallPayload())
	})

	r.GET("/medium/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, payload.MediumPayload())
	})

	r.POST("/small", func(c *gin.Context) {
		var u payload.UserSmall
		if err := c.ShouldBindJSON(&u); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, u)
	})

	r.POST("/medium", func(c *gin.Context) {
		var u payload.UserMedium
		if err := c.ShouldBindJSON(&u); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, u)
	})

	return r
}
