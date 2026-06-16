package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	devicesvc "github.com/greenbotz/android-lab/internal/application/device"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

type DeviceHandler struct {
	svc *devicesvc.Service
	log *zap.Logger
}

func NewDeviceHandler(svc *devicesvc.Service, log *zap.Logger) *DeviceHandler {
	return &DeviceHandler{svc: svc, log: log.Named("handler.device")}
}

func (h *DeviceHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/devices")
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.POST("/:id/launch", h.Launch)
}

type launchDeviceRequest struct {
	Name        string `json:"name"`
	SystemImage string `json:"system_image"`
	APKID       string `json:"apk_id,omitempty"`      // optional — app to install once booted
	AutoLaunch  bool   `json:"auto_launch,omitempty"` // open the app after install
}

// List godoc
// @Summary  List all device replicas
// @Tags     devices
// @Produce  json
// @Success  200 {array} device.Device
// @Router   /api/v1/devices [get]
func (h *DeviceHandler) List(c *gin.Context) {
	devices, err := h.svc.List(c.Request.Context())
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": devices, "total": len(devices)})
}

// GetByID godoc
// @Summary  Get a device replica by ID
// @Tags     devices
// @Produce  json
// @Param    id path string true "Device ID"
// @Success  200 {object} device.Device
// @Failure  404 {object} ErrorResponse
// @Router   /api/v1/devices/{id} [get]
func (h *DeviceHandler) GetByID(c *gin.Context) {
	d, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": d})
}

// Launch godoc
// @Summary  Launch an emulator replicating a device
// @Tags     devices
// @Accept   json
// @Produce  json
// @Param    id path string true "Device ID"
// @Param    body body launchDeviceRequest true "Launch options"
// @Success  201 {object} emulator.Emulator
// @Failure  400,404 {object} ErrorResponse
// @Router   /api/v1/devices/{id}/launch [post]
func (h *DeviceHandler) Launch(c *gin.Context) {
	var req launchDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, apperrors.InvalidInput("request body", err.Error()))
		return
	}

	emu, err := h.svc.Launch(c.Request.Context(), devicesvc.LaunchOptions{
		DeviceID:    c.Param("id"),
		Name:        req.Name,
		SystemImage: req.SystemImage,
		APKID:       req.APKID,
		AutoLaunch:  req.AutoLaunch,
	})
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": emu})
}
