package v1

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	emulatorsvc "github.com/greenbotz/android-lab/internal/application/emulator"
	emusvc "github.com/greenbotz/android-lab/internal/emulator"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

var logcatUpgrader = websocket.Upgrader{
	ReadBufferSize:  512,
	WriteBufferSize: 16384,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type EmulatorHandler struct {
	svc *emulatorsvc.Service
	log *zap.Logger
}

func NewEmulatorHandler(svc *emulatorsvc.Service, log *zap.Logger) *EmulatorHandler {
	return &EmulatorHandler{svc: svc, log: log.Named("handler.emulator")}
}

func (h *EmulatorHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/emulators")
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:id", h.GetByID)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/start", h.Start)
	g.POST("/:id/stop", h.Stop)
	g.GET("/:id/metrics", h.GetMetrics)
	g.GET("/:id/screenshot", h.Screenshot)
	g.POST("/:id/input", h.SendInput)
	g.POST("/:id/files", h.PushFile)
	g.POST("/:id/camera", h.SetCamera)
	g.GET("/:id/webcams", h.ListWebcams)
	g.GET("/:id/logcat", h.Logcat)
	g.GET("/:id/logcat/export", h.ExportLogcat)

	// Phase 4
	g.POST("/:id/screenshots", h.CaptureScreenshot)
	g.GET("/:id/screenshots", h.ListScreenshots)
	g.GET("/:id/screenshots/:sid/download", h.DownloadScreenshot)
	g.DELETE("/:id/screenshots/:sid", h.DeleteScreenshot)

	g.POST("/:id/recordings/start", h.StartRecording)
	g.POST("/:id/recordings/stop", h.StopRecording)
	g.GET("/:id/recordings", h.ListRecordings)
	g.GET("/:id/recordings/:rid/download", h.DownloadRecording)
	g.DELETE("/:id/recordings/:rid", h.DeleteRecording)
}

func (h *EmulatorHandler) List(c *gin.Context) {
	emulators, err := h.svc.List(c.Request.Context())
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": emulators, "total": len(emulators)})
}

func (h *EmulatorHandler) GetByID(c *gin.Context) {
	e, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": e})
}

func (h *EmulatorHandler) Create(c *gin.Context) {
	var req emulatorsvc.CreateEmulatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, apperrors.InvalidInput("request body", err.Error()))
		return
	}
	e, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"data": e})
}

func (h *EmulatorHandler) Start(c *gin.Context) {
	var req emulatorsvc.StartEmulatorRequest
	_ = c.ShouldBindJSON(&req)

	e, err := h.svc.Start(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"data": e})
}

func (h *EmulatorHandler) Stop(c *gin.Context) {
	if err := h.svc.Stop(c.Request.Context(), c.Param("id")); err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "emulator stop requested"})
}

func (h *EmulatorHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *EmulatorHandler) GetMetrics(c *gin.Context) {
	m, err := h.svc.GetMetrics(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": m})
}

func (h *EmulatorHandler) Screenshot(c *gin.Context) {
	data, err := h.svc.Screenshot(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.Data(http.StatusOK, "image/png", data)
}

type inputRequest struct {
	Type    string `json:"type"`
	KeyCode int    `json:"key_code,omitempty"`
	X       int    `json:"x,omitempty"`
	Y       int    `json:"y,omitempty"`
	X2      int    `json:"x2,omitempty"`
	Y2      int    `json:"y2,omitempty"`
	Text    string `json:"text,omitempty"`
}

func (h *EmulatorHandler) SendInput(c *gin.Context) {
	var req inputRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, apperrors.InvalidInput("request body", err.Error()))
		return
	}

	cmd := emusvc.InputCommand{
		Type:    emusvc.InputType(req.Type),
		KeyCode: req.KeyCode,
		X:       req.X,
		Y:       req.Y,
		X2:      req.X2,
		Y2:      req.Y2,
		Text:    req.Text,
	}

	if err := h.svc.SendInput(c.Request.Context(), c.Param("id"), cmd); err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "input sent"})
}

// PushFile uploads a media/file payload and pushes it to the running device.
func (h *EmulatorHandler) PushFile(c *gin.Context) {
	header, err := c.FormFile("file")
	if err != nil {
		respond(c, apperrors.InvalidInput("file", err.Error()))
		return
	}
	kind := c.PostForm("kind")

	file, err := header.Open()
	if err != nil {
		respond(c, apperrors.InvalidInput("file", err.Error()))
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		respond(c, apperrors.InvalidInput("file", err.Error()))
		return
	}

	remotePath, err := h.svc.PushFile(c.Request.Context(), c.Param("id"), header.Filename, kind, data)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{
		"remote_path": remotePath,
		"filename":    header.Filename,
		"kind":        kind,
	}})
}

type cameraRequest struct {
	Source string `json:"source"`
}

// SetCamera switches the device camera source and restarts the emulator.
func (h *EmulatorHandler) SetCamera(c *gin.Context) {
	var req cameraRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, apperrors.InvalidInput("request body", err.Error()))
		return
	}
	e, err := h.svc.SetCameraSource(c.Request.Context(), c.Param("id"), req.Source)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"data": e})
}

// ListWebcams lists the host webcams available to the emulator.
func (h *EmulatorHandler) ListWebcams(c *gin.Context) {
	list, err := h.svc.ListWebcams(c.Request.Context())
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "total": len(list)})
}

// ExportLogcat dumps the current logcat buffer and returns it as a text file download.
func (h *EmulatorHandler) ExportLogcat(c *gin.Context) {
	data, err := h.svc.ExportLogcat(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	filename := fmt.Sprintf("logcat_%s_%d.txt", c.Param("id")[:8], time.Now().Unix())
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "text/plain; charset=utf-8", data)
}

// CaptureScreenshot takes a screenshot, saves it to disk, and returns the metadata.
func (h *EmulatorHandler) CaptureScreenshot(c *gin.Context) {
	ss, err := h.svc.CaptureScreenshot(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": ss})
}

func (h *EmulatorHandler) ListScreenshots(c *gin.Context) {
	list, err := h.svc.ListScreenshots(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "total": len(list)})
}

func (h *EmulatorHandler) DownloadScreenshot(c *gin.Context) {
	ss, err := h.svc.GetScreenshot(c.Request.Context(), c.Param("id"), c.Param("sid"))
	if err != nil {
		respond(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename="+ss.Filename)
	c.File(ss.FilePath)
}

func (h *EmulatorHandler) DeleteScreenshot(c *gin.Context) {
	if err := h.svc.DeleteScreenshot(c.Request.Context(), c.Param("id"), c.Param("sid")); err != nil {
		respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *EmulatorHandler) StartRecording(c *gin.Context) {
	rec, err := h.svc.StartRecording(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"data": rec})
}

func (h *EmulatorHandler) StopRecording(c *gin.Context) {
	rec, err := h.svc.StopRecording(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rec})
}

func (h *EmulatorHandler) ListRecordings(c *gin.Context) {
	list, err := h.svc.ListRecordings(c.Request.Context(), c.Param("id"))
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "total": len(list)})
}

func (h *EmulatorHandler) DownloadRecording(c *gin.Context) {
	rec, err := h.svc.GetRecording(c.Request.Context(), c.Param("id"), c.Param("rid"))
	if err != nil {
		respond(c, err)
		return
	}
	if rec.FilePath == "" || rec.Status != "stopped" {
		respond(c, apperrors.New(apperrors.CodeConflict, "recording file is not ready yet"))
		return
	}
	c.Header("Content-Disposition", "attachment; filename="+rec.Filename)
	c.Header("Content-Type", "video/mp4")
	c.File(rec.FilePath)
}

func (h *EmulatorHandler) DeleteRecording(c *gin.Context) {
	if err := h.svc.DeleteRecording(c.Request.Context(), c.Param("id"), c.Param("rid")); err != nil {
		respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Logcat upgrades the connection to WebSocket and streams logcat output.
// Query params: level (V/D/I/W/E/F), tag (single tag filter).
func (h *EmulatorHandler) Logcat(c *gin.Context) {
	conn, err := logcatUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.log.Warn("logcat WS upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()

	id := c.Param("id")
	filter := emusvc.LogFilter{Level: c.Query("level")}
	if tag := c.Query("tag"); tag != "" {
		filter.Tags = []string{tag}
	}

	// Independent context — not tied to the Gin request context so it survives
	// after the handler goroutine returns. Cancelled on client disconnect.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Detect client disconnect: any read error means the client has gone.
	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				cancel()
				return
			}
		}
	}()

	lines, errs, err := h.svc.StreamLogcat(ctx, id, filter)
	if err != nil {
		_ = conn.WriteJSON(gin.H{"error": err.Error()})
		return
	}

	const writeDeadline = 10 * time.Second
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(writeDeadline))
			if err := conn.WriteJSON(line); err != nil {
				return
			}
		case err, ok := <-errs:
			if !ok || err == nil {
				return
			}
			_ = conn.WriteJSON(gin.H{"error": err.Error()})
			return
		case <-ctx.Done():
			return
		}
	}
}
