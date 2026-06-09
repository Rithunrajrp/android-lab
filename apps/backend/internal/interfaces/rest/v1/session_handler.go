package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	sessionsvc "github.com/greenbotz/android-lab/internal/application/session"
)

type SessionHandler struct {
	svc *sessionsvc.Service
	log *zap.Logger
}

func NewSessionHandler(svc *sessionsvc.Service, log *zap.Logger) *SessionHandler {
	return &SessionHandler{svc: svc, log: log.Named("handler.session")}
}

func (h *SessionHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/sessions")
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
}

func (h *SessionHandler) List(c *gin.Context) {
	emulatorID := c.Query("emulator_id")
	sessions, err := h.svc.List(c.Request.Context(), emulatorID)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": sessions, "total": len(sessions)})
}

func (h *SessionHandler) GetByID(c *gin.Context) {
	s, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": s})
}
