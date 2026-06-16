package rest

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	v1 "github.com/greenbotz/android-lab/internal/interfaces/rest/v1"
	"github.com/greenbotz/android-lab/internal/interfaces/ws"
)

type RouterConfig struct {
	AllowedOrigins  string
	ProfileHandler  *v1.ProfileHandler
	DeviceHandler   *v1.DeviceHandler
	EmulatorHandler *v1.EmulatorHandler
	APKHandler      *v1.APKHandler
	SessionHandler  *v1.SessionHandler
	SDKHandler      *v1.SDKHandler
	WSHandler       *ws.Handler
	ScreenHandler   *ws.ScreenHandler
	WSHub           *ws.Hub
	Log             *zap.Logger
}

func NewRouter(cfg RouterConfig) *gin.Engine {
	r := gin.New()

	// Middleware
	r.Use(gin.Recovery())
	r.Use(requestLogger(cfg.Log))
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.AllowedOrigins},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health check (no version prefix)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"service":   "android-lab",
			"clients":   cfg.WSHub.ClientCount(),
			"timestamp": time.Now().UTC(),
		})
	})

	// WebSocket
	r.GET("/ws", cfg.WSHandler.Connect)
	r.GET("/ws/emulators/:id/screen", cfg.ScreenHandler.Stream)

	// REST v1
	api := r.Group("/api/v1")
	cfg.ProfileHandler.Register(api)
	cfg.DeviceHandler.Register(api)
	cfg.EmulatorHandler.Register(api)
	cfg.APKHandler.Register(api)
	cfg.SessionHandler.Register(api)
	cfg.SDKHandler.Register(api)

	return r
}

func requestLogger(log *zap.Logger) gin.HandlerFunc {
	l := log.Named("http")
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		l.Info("request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", c.ClientIP()),
		)
	}
}
