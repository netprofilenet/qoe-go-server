package server

import (
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/netprofile/qoe-go-server/pkg/protocol"
	"go.uber.org/zap"
)

// WebRTCPeer manages a WebRTC peer connection
type WebRTCPeer struct {
	peerConnection *webrtc.PeerConnection
	dataChannel    *webrtc.DataChannel
	logger         *zap.Logger
}

// WebRTCPeerCallbacks provides callbacks for signaling
type WebRTCPeerCallbacks struct {
	OnICECandidate func(candidate string, sdpMid *string, sdpMLineIndex *uint16)
}

// NewWebRTCPeer creates a new WebRTC peer
func NewWebRTCPeer(logger *zap.Logger, callbacks *WebRTCPeerCallbacks) (*WebRTCPeer, error) {
	peer := &WebRTCPeer{
		logger: logger,
	}

	// Will set up peer connection in HandleOffer
	return peer, nil
}

// SetICECandidateHandler sets callback for ICE candidates
func (p *WebRTCPeer) SetICECandidateHandler(handler func(candidate string)) {
	if p.peerConnection != nil {
		p.peerConnection.OnICECandidate(func(candidate *webrtc.ICECandidate) {
			if candidate != nil {
				handler(candidate.ToJSON().Candidate)
			}
		})
	}
}

// HandleOffer processes an SDP offer and returns an answer
func (p *WebRTCPeer) HandleOffer(offerSDP string, onICECandidate func(candidate string)) (string, error) {
	p.logger.Info("Handling WebRTC offer")

	// Create WebRTC API
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	pc, err := webrtc.NewPeerConnection(config)
	if err != nil {
		return "", err
	}

	p.peerConnection = pc

	// Set up ICE candidate handler
	pc.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate != nil {
			p.logger.Debug("Generated ICE candidate")
			if onICECandidate != nil {
				// Send the full candidate string (includes all ICE candidate fields)
				onICECandidate(candidate.ToJSON().Candidate)
			}
		}
	})

	// Set up connection state handler
	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		p.logger.Info("Peer connection state changed", zap.String("state", state.String()))
	})

	// Set up data channel handler
	pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		p.logger.Info("Data channel opened", zap.String("label", dc.Label()))
		p.dataChannel = dc

		// Handle messages
		dc.OnMessage(func(msg webrtc.DataChannelMessage) {
			p.handleDataChannelMessage(msg.Data, dc)
		})
	})

	// Set remote description (offer)
	offer := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  offerSDP,
	}

	if err := pc.SetRemoteDescription(offer); err != nil {
		return "", err
	}

	// Create answer
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		return "", err
	}

	if err := pc.SetLocalDescription(answer); err != nil {
		return "", err
	}

	return answer.SDP, nil
}

// handleDataChannelMessage echoes packets with server timestamp
func (p *WebRTCPeer) handleDataChannelMessage(data []byte, dc *webrtc.DataChannel) {
	packet, err := protocol.DeserializeWebRTCPacket(data)
	if err != nil {
		p.logger.Error("Failed to deserialize packet", zap.Error(err))
		return
	}

	// Add server timestamp
	now := uint64(time.Now().UnixMicro())
	packet.ServerTimestamp = &now

	p.logger.Debug("Echoing packet", zap.Uint32("sequence", packet.Sequence))

	// Echo back
	response := packet.Serialize()
	if err := dc.Send(response); err != nil {
		p.logger.Error("Failed to send response", zap.Error(err))
	}
}

// AddICECandidate adds an ICE candidate
func (p *WebRTCPeer) AddICECandidate(candidate string) error {
	if p.peerConnection == nil {
		return nil
	}

	init := webrtc.ICECandidateInit{
		Candidate: candidate,
	}

	return p.peerConnection.AddICECandidate(init)
}

// Close closes the peer connection
func (p *WebRTCPeer) Close() error {
	if p.peerConnection != nil {
		return p.peerConnection.Close()
	}
	return nil
}
