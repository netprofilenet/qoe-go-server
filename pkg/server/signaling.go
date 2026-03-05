package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/netprofile/qoe-go-server/pkg/protocol"
	"go.uber.org/zap"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins
	},
}

// HandleSignaling manages WebSocket signaling
func HandleSignaling(c *gin.Context) {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("WebSocket upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()

	peer, err := NewWebRTCPeer(logger, nil)
	if err != nil {
		logger.Error("Failed to create WebRTC peer", zap.Error(err))
		return
	}
	defer peer.Close()

	// ICE candidate callback - send to client
	sendICECandidate := func(candidate string) {
		// Send ICE candidate to client
		// Note: sdpMid and sdpMLineIndex are optional and set by client
		response := protocol.SignalingMessage{
			Type:      "ice",
			Candidate: candidate,
		}
		if err := conn.WriteJSON(response); err != nil {
			logger.Error("Failed to send ICE candidate", zap.Error(err))
		}
	}

	for {
		var msg protocol.SignalingMessage
		if err := conn.ReadJSON(&msg); err != nil {
			// Check if it's a normal close
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseNoStatusReceived) {
				logger.Debug("WebSocket closed normally")
			} else {
				logger.Error("Failed to read message", zap.Error(err))
			}
			break
		}

		switch msg.Type {
		case "offer":
			answer, err := peer.HandleOffer(msg.SDP, sendICECandidate)
			if err != nil {
				sendError(conn, err.Error(), logger)
				continue
			}

			response := protocol.SignalingMessage{
				Type: "answer",
				SDP:  answer,
			}

			if err := conn.WriteJSON(response); err != nil {
				logger.Error("Failed to send answer", zap.Error(err))
				break
			}

		case "ice":
			logger.Debug("Received ICE candidate from client")
			if err := peer.AddICECandidate(msg.Candidate); err != nil {
				logger.Error("Failed to add ICE candidate", zap.Error(err))
			}
		}
	}
}

func sendError(conn *websocket.Conn, message string, logger *zap.Logger) {
	msg := protocol.SignalingMessage{
		Type:    "error",
		Message: message,
	}
	if err := conn.WriteJSON(msg); err != nil {
		logger.Error("Failed to send error", zap.Error(err))
	}
}
