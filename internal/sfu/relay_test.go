package sfu

import (
	"testing"

	"github.com/pion/webrtc/v3"
)

func newTestRelay() *Relay {
	return &Relay{
		codec:    webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
		trackID:  "track1",
		streamID: "stream1",
		subs:     map[string]*webrtc.TrackLocalStaticRTP{},
		isVideo:  false,
	}
}

// AddSub создаёт TrackLocal
func TestRelay_AddSub_CreatesTrack(t *testing.T) {
	r := newTestRelay()

	tr, err := r.AddSub("alice")
	if err != nil {
		t.Fatalf("AddSub returned error: %v", err)
	}
	if tr == nil {
		t.Fatal("expected TrackLocal, got nil")
	}

	if len(r.subs) != 1 {
		t.Fatalf("expected 1 sub, got %d", len(r.subs))
	}
}

// Каждый peer получает свой TrackLocal
func TestRelay_AddSub_DifferentPeersDifferentTracks(t *testing.T) {
	r := newTestRelay()

	t1, _ := r.AddSub("alice")
	t2, _ := r.AddSub("bob")

	if t1 == t2 {
		t.Fatal("expected different TrackLocal for different peers")
	}
}


// Reconnect с тем же peerID → новый TrackLocal
func TestRelay_AddSub_ReconnectCreatesTrack(t *testing.T) {
	r := newTestRelay()

	t1, _ := r.AddSub("alice")
	t2, _ := r.AddSub("alice")

	if t1 == t2 {
		t.Fatal("expected new TrackLocal on reconnect, got same")
	}

	if len(r.subs) != 1 {
		t.Fatalf("expected 1 sub after reconnect, got %d", len(r.subs))
	}
}

// RemoveSub реально удаляет подписчика
func TestRelay_RemoveSub(t *testing.T) {
	r := newTestRelay()

	_, _ = r.AddSub("alice")
	r.RemoveSub("alice")

	if len(r.subs) != 0 {
		t.Fatal("expected subs to be empty after RemoveSub")
	}
}

// requestKeyframe вызывается для video
func TestRelay_AddSub_RequestsKeyframeForVideo(t *testing.T) {
	called := 0

	r := &Relay{
		codec:    webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
		trackID:  "video",
		streamID: "stream",
		subs:     map[string]*webrtc.TrackLocalStaticRTP{},
		isVideo:  true,
		requestKeyframe: func() {
			called++
		},
	}

	_, _ = r.AddSub("alice")

	if called != 1 {
		t.Fatalf("expected requestKeyframe to be called once, got %d", called)
	}
}

// PLI троттлинг работает
func TestRelay_KeyframeThrottling(t *testing.T) {
	called := 0

	r := &Relay{
		codec:    webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
		trackID:  "video",
		streamID: "stream",
		subs:     map[string]*webrtc.TrackLocalStaticRTP{},
		isVideo:  true,
		requestKeyframe: func() {
			called++
		},
	}

	_, _ = r.AddSub("alice")
	_, _ = r.AddSub("bob")

	if called != 1 {
		t.Fatalf("expected keyframe request to be throttled, got %d calls", called)
	}
}

// Thread-safety
func TestRelay_AddRemove_IsThreadSafe(t *testing.T) {
	r := newTestRelay()

	done := make(chan struct{})

	go func() {
		for i := 0; i < 1000; i++ {
			r.AddSub("alice")
			r.RemoveSub("alice")
		}
		done <- struct{}{}
	}()

	go func() {
		for i := 0; i < 1000; i++ {
			r.AddSub("bob")
			r.RemoveSub("bob")
		}
		done <- struct{}{}
	}()

	<-done
	<-done
}
