package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	emuctl "github.com/greenbotz/android-lab/gen/emuctl"
	domemulator "github.com/greenbotz/android-lab/internal/domain/emulator"
)

var screenUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 256 * 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// ScreenInputEvent is sent from the browser to control the emulator.
type ScreenInputEvent struct {
	Type       string  `json:"type"`       // "touch_start","touch_move","touch_end","key","mouse"
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Identifier int32   `json:"identifier"`
	Key        string  `json:"key"`     // W3C key string e.g. "Home", "Enter"
	Buttons    int32   `json:"buttons"` // for mouse events
}

// ScreenHandler streams emulator display frames to the browser via WebSocket
// and forwards touch/key input back to the emulator via gRPC.
type ScreenHandler struct {
	emulatorRepo domemulator.Repository
	log          *zap.Logger
}

func NewScreenHandler(repo domemulator.Repository, log *zap.Logger) *ScreenHandler {
	return &ScreenHandler{emulatorRepo: repo, log: log.Named("ws.screen")}
}

func (h *ScreenHandler) Stream(c *gin.Context) {
	id := c.Param("id")
	em, err := h.emulatorRepo.GetByID(c.Request.Context(), id)
	if err != nil || em.GRPCPort == 0 || !em.Status.IsRunning() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "emulator not running or gRPC port unknown"})
		return
	}

	conn, err := screenUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.log.Warn("screen WS upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Dial the emulator's gRPC service (no TLS on localhost).
	grpcConn, err := grpc.NewClient(
		fmt.Sprintf("localhost:%d", em.GRPCPort),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		h.log.Error("gRPC dial failed", zap.Int("port", em.GRPCPort), zap.Error(err))
		return
	}
	defer grpcConn.Close()

	client := emuctl.NewEmulatorControllerClient(grpcConn)

	// inputCh carries touch/key events from the WebSocket reader to gRPC forwarder.
	inputCh := make(chan ScreenInputEvent, 32)

	// Single WebSocket reader: handles both input events and disconnect detection.
	// Cancels ctx on any read error (including clean close).
	go func() {
		defer cancel()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var ev ScreenInputEvent
			if json.Unmarshal(msg, &ev) != nil {
				continue
			}
			select {
			case inputCh <- ev:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Input forwarder: reads from inputCh and calls gRPC send methods.
	go h.forwardInput(ctx, client, inputCh)

	// Stream screenshot frames and write each PNG as a binary WebSocket message.
	stream, err := client.StreamScreenshot(ctx, &emuctl.ImageFormat{
		Format: emuctl.ImageFormat_PNG,
		Width:  540,
	})
	if err != nil {
		h.log.Error("streamScreenshot failed", zap.Error(err))
		return
	}

	for {
		img, err := stream.Recv()
		if err != nil {
			return
		}
		if err := conn.WriteMessage(websocket.BinaryMessage, img.Image); err != nil {
			return
		}
	}
}

// forwardInput reads ScreenInputEvents from ch and forwards them to the emulator via gRPC.
func (h *ScreenHandler) forwardInput(ctx context.Context, client emuctl.EmulatorControllerClient, ch <-chan ScreenInputEvent) {
	const pressureDown int32 = 1000
	const touchMajor int32 = 20

	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-ch:
			switch ev.Type {
			case "touch_start", "touch_move":
				_, _ = client.SendTouch(ctx, &emuctl.TouchEvent{
					Touches: []*emuctl.Touch{{
						X:          int32(ev.X),
						Y:          int32(ev.Y),
						Identifier: ev.Identifier,
						Pressure:   pressureDown,
						TouchMajor: touchMajor,
					}},
				})
			case "touch_end":
				_, _ = client.SendTouch(ctx, &emuctl.TouchEvent{
					Touches: []*emuctl.Touch{{
						X:          int32(ev.X),
						Y:          int32(ev.Y),
						Identifier: ev.Identifier,
						Pressure:   0,
					}},
				})
			case "key":
				_, _ = client.SendKey(ctx, &emuctl.KeyboardEvent{
					Key:       ev.Key,
					EventType: emuctl.KeyboardEvent_keypress,
				})
			case "mouse":
				_, _ = client.SendMouse(ctx, &emuctl.MouseEvent{
					X:       int32(ev.X),
					Y:       int32(ev.Y),
					Buttons: ev.Buttons,
				})
			}
		}
	}
}
