package server

import (
	"context"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/notification"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	_ "github.com/VishalVijayan-SoftwareDeveloper/device-api/docs"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/device"
)

func NewRouter(handler *device.Handler, notificationHandler *notification.Handler, pool *pgxpool.Pool) *gin.Engine {

	gin.EnableJsonDecoderDisallowUnknownFields()

	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	// The application is not currently behind a trusted proxy.
	router.SetTrustedProxies(nil)

	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"database": "connected",
		})
	})

	api := router.Group("/api/v1")

	handler.RegisterRoutes(api)

	api.GET("/events", notificationHandler.Subscribe)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
