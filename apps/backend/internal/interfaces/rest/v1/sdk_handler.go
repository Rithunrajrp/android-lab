package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	emusvc "github.com/greenbotz/android-lab/internal/emulator"
)

type SDKHandler struct {
	android emusvc.Service
	log     *zap.Logger
}

func NewSDKHandler(android emusvc.Service, log *zap.Logger) *SDKHandler {
	return &SDKHandler{android: android, log: log.Named("handler.sdk")}
}

func (h *SDKHandler) Register(rg *gin.RouterGroup) {
	rg.GET("/system-images", h.ListSystemImages)
}

func (h *SDKHandler) ListSystemImages(c *gin.Context) {
	images, err := h.android.ListSystemImages(c.Request.Context())
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": images, "total": len(images)})
}
