package sfu

import (
	"sync"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v3"
)

type Relay struct {
	remote *webrtc.TrackRemote

	codec    webrtc.RTPCodecCapability
	streamID string
	trackID  string

	mu   sync.RWMutex
	subs map[string]*webrtc.TrackLocalStaticRTP

	lastPLI         time.Time
	requestKeyframe func()
	isVideo         bool
}

func NewRelay(remote *webrtc.TrackRemote, isVideo bool, requestKeyframe func()) *Relay {
	return &Relay{
		remote: remote,

		codec:           remote.Codec().RTPCodecCapability,
		trackID:         remote.ID(),
		streamID:        remote.StreamID(),

		subs:            map[string]*webrtc.TrackLocalStaticRTP{},
		requestKeyframe: requestKeyframe,
		isVideo:         isVideo,
	}
}

// AddSub добавляет подписчика и возвращает его персональный TrackLocal
func (r *Relay) AddSub(peerID string) (*webrtc.TrackLocalStaticRTP, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.subs, peerID)

	if t, ok := r.subs[peerID]; ok {
		return t, nil
	}

	local, err := webrtc.NewTrackLocalStaticRTP(
		r.codec,
		r.trackID,
		r.streamID,
	)
	if err != nil {
		return nil, err
	}

	r.subs[peerID] = local

	if r.isVideo && r.requestKeyframe != nil {
		if time.Since(r.lastPLI) > 800*time.Millisecond {
			r.requestKeyframe()
			r.lastPLI = time.Now()
		}
	}

	return local, nil
}

func (r *Relay) RemoveSub(peerID string) {
	r.mu.Lock()
	delete(r.subs, peerID)
	r.mu.Unlock()
}

// Start: 1 reader -> N writers (+ очень простой pacing для video)
func (r *Relay) Start() {
	go func() {
		buf := make([]byte, 1500)

		// минимальный pacing для видео (сглаживает рывки)
		var lastTS uint32
		lastWall := time.Now()

		for {
			n, _, err := r.remote.Read(buf)
			if err != nil {
				return
			}

			if r.isVideo {
				var pkt rtp.Packet
				if err := pkt.Unmarshal(buf[:n]); err == nil {
					if lastTS != 0 {
						delta := pkt.Timestamp - lastTS
						wait := time.Duration(delta) * time.Second / 90000
						elapsed := time.Since(lastWall)
						if wait > elapsed && wait-elapsed < 50*time.Millisecond {
							time.Sleep(wait - elapsed)
						}
					}
					lastTS = pkt.Timestamp
					lastWall = time.Now()
				}
			}

			r.mu.RLock()
			for _, t := range r.subs {
				_, _ = t.Write(buf[:n])
			}
			r.mu.RUnlock()
		}
	}()
}

func (r *Relay) RequestKeyFrame() {
	if r.isVideo && r.requestKeyframe != nil {
		r.requestKeyframe()
	}
}
