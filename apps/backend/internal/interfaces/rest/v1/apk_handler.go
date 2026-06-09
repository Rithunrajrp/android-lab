package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	apksvc "github.com/greenbotz/android-lab/internal/application/apk"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

type APKHandler struct {
	svc *apksvc.Service
	log *zap.Logger
}

func NewAPKHandler(svc *apksvc.Service, log *zap.Logger) *APKHandler {
	return &APKHandler{svc: svc, log: log.Named("handler.apk")}
}

func (h *APKHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/apks")
	g.GET("", h.List)
	g.POST("/upload", h.Upload)
	g.GET("/:id", h.GetByID)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/install", h.Install)
	g.POST("/:id/uninstall", h.Uninstall)
}

func (h *APKHandler) List(c *gin.Context) {
	apks, err := h.svc.List(c.Request.Context())
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": apks, "total": len(apks)})
}

func (h *APKHandler) GetByID(c *gin.Context) {
	a, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": a})
}

func (h *APKHandler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		respond(c, apperrors.InvalidInput("file", "multipart file 'file' is required"))
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		respond(c, apperrors.Wrap(apperrors.CodeInternal, "opening upload", err))
		return
	}
	defer f.Close()

	a, err := h.svc.Upload(c.Request.Context(), fileHeader, f)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": a})
}

func (h *APKHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type installRequest struct {
	EmulatorID string `json:"emulator_id" binding:"required"`
}

func (h *APKHandler) Install(c *gin.Context) {
	var req installRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, apperrors.InvalidInput("request body", err.Error()))
		return
	}
	if err := h.svc.Install(c.Request.Context(), c.Param("id"), req.EmulatorID); err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "APK installed"})
}

func (h *APKHandler) Uninstall(c *gin.Context) {
	var req installRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, apperrors.InvalidInput("request body", err.Error()))
		return
	}
	if err := h.svc.Uninstall(c.Request.Context(), c.Param("id"), req.EmulatorID); err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "APK uninstalled"})
}
