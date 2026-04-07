package sfu

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v3"
)

type SFU struct {
	mu    sync.RWMutex
	rooms map[string]*Room
	api   *webrtc.API
}

type Room struct {
	mu     sync.RWMutex
	peers  map[string]*Peer
	relays []*Relay
}

func NewSFU() *SFU {
	var m webrtc.MediaEngine
	_ = m.RegisterDefaultCodecs()
	api := webrtc.NewAPI(webrtc.WithMediaEngine(&m))
	return &SFU{
		rooms: map[string]*Room{},
		api:   api,
	}
}

func (s *SFU) getOrCreateRoom(roomID string) *Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.rooms[roomID]; ok {
		return r
	}
	r := &Room{
		peers:  map[string]*Peer{},
		relays: []*Relay{},
	}
	s.rooms[roomID] = r
	return r
}

func (s *SFU) Join(roomID, peerID string, ws *websocket.Conn) (*Peer, error) {
	room := s.getOrCreateRoom(roomID)

	pc, err := s.api.NewPeerConnection(webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{URLs: []string{"stun:stun.l.google.com:19302"}},
		},
	})
	if err != nil {
		return nil, err
	}

	// SFU должен уметь и получать, и отправлять
	_, _ = pc.AddTransceiverFromKind(webrtc.RTPCodecTypeVideo,
		webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendrecv})
	_, _ = pc.AddTransceiverFromKind(webrtc.RTPCodecTypeAudio,
		webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendrecv})

	peer := &Peer{
		ID:   peerID,
		PC:   pc,
		WS:   ws,
		send: make(chan Message, 32),
	}

	go func(p *Peer) {
		for msg := range p.send {
			b, _ := json.Marshal(msg)
			if err := p.WS.WriteMessage(websocket.TextMessage, b); err != nil {
				return
			}
		}
	}(peer)

	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}

		payload, _ := json.Marshal(c.ToJSON())
		Send(peer, Message{
			Type:    "candidate",
			Room:    roomID,
			From:    "sfu",
			To:      peerID,
			Payload: payload,
		})
	})

	pc.OnTrack(func(remote *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		log.Printf("SFU OnTrack room=%s from=%s kind=%s stream=%s track=%s",
			roomID, peerID, remote.Kind(), remote.StreamID(), remote.ID())
		log.Printf("codec=%s", remote.Codec().MimeType)

		isVideo := remote.Kind() == webrtc.RTPCodecTypeVideo
		requestKeyframe := func() {
			if !isVideo {
				return
			}
			_ = pc.WriteRTCP([]rtcp.Packet{
				&rtcp.PictureLossIndication{MediaSSRC: uint32(remote.SSRC())},
			})
		}

		relay := NewRelay(remote, isVideo, requestKeyframe)

		room.mu.Lock()
		room.relays = append(room.relays, relay)
		room.mu.Unlock()

		// подписать текущих peers
		room.mu.RLock()
		for id, p := range room.peers {
			if id == peerID {
				continue
			}
			s.subscribePeerToRelay(roomID, p, relay)
		}
		room.mu.RUnlock()

		relay.Start()
	})

	// register peer
	room.mu.Lock()
	room.peers[peerID] = peer
	room.mu.Unlock()

	// late join: подписать нового peer на существующие relays
	room.mu.RLock()
	existing := append([]*Relay(nil), room.relays...)
	room.mu.RUnlock()
	for _, relay := range existing {
		s.subscribePeerToRelay(roomID, peer, relay)
	}

	return peer, nil
}

func (s *SFU) subscribePeerToRelay(roomID string, peer *Peer, relay *Relay) {
	local, err := relay.AddSub(peer.ID)
	if err != nil {
		return
	}

	sender, err := peer.PC.AddTrack(local)
	if err != nil {
		relay.RemoveSub(peer.ID)
		return
	}

	// RTCP читать обязательно
	go func() {
		buf := make([]byte, 1500)
		for {
			if _, _, err := sender.Read(buf); err != nil {
				return
			}
		}
	}()

	s.requestRenegotiation(roomID, peer)

	if relay.isVideo {
		go func ()  {
			for i := 0; i < 5; i++ {
				time.Sleep(time.Duration(200 * (i+1)) * time.Millisecond)
				relay.RequestKeyFrame()
			}
		}()
	}
}

func Send(p *Peer, msg Message) {
	select {
	case p.send <- msg:
	default:
		log.Println("channel is full")
	}
}

func (s *SFU) requestRenegotiation(roomID string, peer *Peer) {
	if !peer.beginNegotiation() {
		peer.markPending()
		return
	}

	if peer.PC.SignalingState() != webrtc.SignalingStateStable {
		peer.endNegotiation()
		peer.markPending()
		return
	}

	offer, err := peer.PC.CreateOffer(nil)
	if err != nil {
		peer.endNegotiation()
		return
	}
	if err := peer.PC.SetLocalDescription(offer); err != nil {
		peer.endNegotiation()
		return
	}

	payload, _ := json.Marshal(offer)
	Send(peer, Message{
		Type:    "offer",
		Room:    roomID,
		From:    "sfu",
		To:      peer.ID,
		Payload: payload,
	})
}

func (s *SFU) OnClientAnswer(roomID, peerID string) {
	room := s.getOrCreateRoom(roomID)
	room.mu.RLock()
	peer := room.peers[peerID]
	room.mu.RUnlock()
	if peer == nil {
		return
	}

	peer.endNegotiation()

	if peer.takePending() {
		s.requestRenegotiation(roomID, peer)
	}
}
