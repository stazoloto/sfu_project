package sfu

import (
	"testing"

	"github.com/pion/webrtc/v3"
	"github.com/stretchr/testify/require"
)

// Создание комнаты
func TestSFU_GetOrCreateRoom_SameInstance(t *testing.T) {
	s := NewSFU()

	r1 := s.getOrCreateRoom("room1")
	r2 := s.getOrCreateRoom("room1")

	if r1 != r2 {
		t.Fatal("expected same room instance for same roomID")
	}
}

// Инициализация комнаты
func TestSFU_NewRoomInitialized(t *testing.T) {
	s := NewSFU()
	r := s.getOrCreateRoom("room1")

	if r.peers == nil {
		t.Fatal("room.peers must be initialized")
	}
	if r.relays == nil {
		t.Fatal("room.relays must be initialized")
	}
}

// Send не блокируется и кладёт сообщение в очередь
func TestSend_PutsMessageIntoChannel(t *testing.T) {
	p := &Peer{
		ID:   "alice",
		send: make(chan Message, 1),
	}

	msg := Message{Type: "test"}
	Send(p, msg)

	select {
	case got := <-p.send:
		if got.Type != "test" {
			t.Fatalf("expected message type test, got %s", got.Type)
		}
	default:
		t.Fatal("expected message to be sent into channel")
	}
}

// Send не паникует при заполненном канале

func TestSend_ChannelFullDoesNotBlock(t *testing.T) {
	p := &Peer{
		ID:   "alice",
		send: make(chan Message, 1),
	}

	p.send <- Message{Type: "full"}

	// должен просто дропнуть
	Send(p, Message{Type: "drop"})
}

// OnClientAnswer безопасен при неизвестном peer
func TestSFU_OnClientAnswer_UnknownPeer(t *testing.T) {
	s := NewSFU()

	// не должно паниковать
	s.OnClientAnswer("room1", "ghost")
}

func TestPeerNegotiationFlags(t *testing.T) {
	p := &Peer{}

	if !p.beginNegotiation() {
		t.Fatal("expected beginNegotiation to succeed")
	}

	if p.beginNegotiation() {
		t.Fatal("expected second beginNegotiation to fail")
	}

	p.markPending()
	if !p.pending {
		t.Fatal("expected pending to be true")
	}

	p.endNegotiation()

	if !p.takePending() {
		t.Fatal("expected pending to be taken")
	}

	if p.takePending() {
		t.Fatal("pending should be false after take")
	}
}

func TestRelay_AddSub_ReconnectCreatesNewTrack(t *testing.T) {
    r := &Relay{
        codec:    webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
        trackID:  "video1",
        streamID: "stream1",
        subs:     map[string]*webrtc.TrackLocalStaticRTP{},
    }

    t1, err := r.AddSub("alice")
    require.NoError(t, err)

    t2, err := r.AddSub("alice")
    require.NoError(t, err)

    if t1 == t2 {
        t.Fatal("expected new TrackLocal on reconnect, got same")
    }
}

