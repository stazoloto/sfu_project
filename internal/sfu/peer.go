package sfu

import (
	"sync"

	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v3"
)

type Peer struct {
	ID string
	PC *webrtc.PeerConnection
	WS *websocket.Conn

	send chan Message

	negMu       sync.Mutex
	negotiating bool
	pending     bool
}

func (p *Peer) beginNegotiation() bool {
	p.negMu.Lock()
	defer p.negMu.Unlock()
	if p.negotiating {
		return false
	}
	p.negotiating = true
	return true
}

func (p *Peer) endNegotiation() {
	p.negMu.Lock()
	p.negotiating = false
	p.negMu.Unlock()
}

func (p *Peer) markPending() {
	p.negMu.Lock()
	p.pending = true
	p.negMu.Unlock()
}

func (p *Peer) takePending() bool {
	p.negMu.Lock()
	defer p.negMu.Unlock()
	if p.pending {
		p.pending = false
		return true
	}
	return false
}
