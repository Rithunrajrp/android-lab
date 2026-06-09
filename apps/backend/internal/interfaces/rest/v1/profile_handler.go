package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	profilesvc "github.com/greenbotz/android-lab/internal/application/profile"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

type ProfileHandler struct {
	svc *profilesvc.Service
	log *zap.Logger
}

func NewProfileHandler(svc *profilesvc.Service, log *zap.Logger) *ProfileHandler {
	return &ProfileHandler{svc: svc, log: log.Named("handler.profile")}
}

func (h *ProfileHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/profiles")
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:id", h.GetByID)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

// List godoc
// @Summary  List all device profiles
// @Tags     profiles
// @Produce  json
// @Success  200 {array} profile.DeviceProfile
// @Router   /api/v1/profiles [get]
func (h *ProfileHandler) List(c *gin.Context) {
	profiles, err := h.svc.List(c.Request.Context())
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": profiles, "total": len(profiles)})
}

// GetByID godoc
// @Summary  Get a device profile by ID
// @Tags     profiles
// @Produce  json
// @Param    id path string true "Profile ID"
// @Success  200 {object} profile.DeviceProfile
// @Failure  404 {object} ErrorResponse
// @Router   /api/v1/profiles/{id} [get]
func (h *ProfileHandler) GetByID(c *gin.Context) {
	p, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

// Create godoc
// @Summary  Create a device profile
// @Tags     profiles
// @Accept   json
// @Produce  json
// @Param    body body profilesvc.CreateProfileRequest true "Profile"
// @Success  201 {object} profile.DeviceProfile
// @Failure  400 {object} ErrorResponse
// @Router   /api/v1/profiles [post]
func (h *ProfileHandler) Create(c *gin.Context) {
	var req profilesvc.CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, apperrors.InvalidInput("request body", err.Error()))
		return
	}

	p, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": p})
}

// Update godoc
// @Summary  Update a device profile
// @Tags     profiles
// @Accept   json
// @Produce  json
// @Param    id path string true "Profile ID"
// @Param    body body profilesvc.UpdateProfileRequest true "Profile"
// @Success  200 {object} profile.DeviceProfile
// @Failure  400,404,409 {object} ErrorResponse
// @Router   /api/v1/profiles/{id} [put]
func (h *ProfileHandler) Update(c *gin.Context) {
	var req profilesvc.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, apperrors.InvalidInput("request body", err.Error()))
		return
	}

	p, err := h.svc.Update(c.Request.Context(), c.Param("id"), &req)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

// Delete godoc
// @Summary  Delete a device profile
// @Tags     profiles
// @Param    id path string true "Profile ID"
// @Success  204
// @Failure  404,409 {object} ErrorResponse
// @Router   /api/v1/profiles/{id} [delete]
func (h *ProfileHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
