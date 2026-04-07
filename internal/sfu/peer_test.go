package sfu

import "testing"

// beginNegotiation работает один раз
func TestPeer_BeginNegotiation_OnlyOnce(t *testing.T) {
	p := &Peer{}

	ok1 := p.beginNegotiation()
	ok2 := p.beginNegotiation()

	if !ok1 {
		t.Fatal("first beginNegotiation should succeed")
	}
	if ok2 {
		t.Fatal("second beginNegotiation should fail")
	}
}

// endNegotiation разрешает новую negotiation
func TestPeer_EndNegotiation_AllowsNext(t *testing.T) {
	p := &Peer{}

	if !p.beginNegotiation() {
		t.Fatal("beginNegotiation should succeed")
	}

	p.endNegotiation()

	if !p.beginNegotiation() {
		t.Fatal("beginNegotiation should succeed after endNegotiation")
	}
}

// - потерянные renegotiation
// — вечный pending
// — двойные renegotiation
func TestPeer_PendingFlow(t *testing.T) {
	p := &Peer{}

	p.markPending()

	if !p.takePending() {
		t.Fatal("takePending should return true when pending was set")
	}

	if p.takePending() {
		t.Fatal("takePending should return false after pending was consumed")
	}
}

// takePending безопасен, если pending не был установлен
func TestPeer_TakePending_WhenEmpty(t *testing.T) {
	p := &Peer{}

	if p.takePending() {
		t.Fatal("takePending should return false when pending was never set")
	}
}

// Комбинированный сценарий
func TestPeer_NegotiationWithPending(t *testing.T) {
	p := &Peer{}

	// старт negotiation
	if !p.beginNegotiation() {
		t.Fatal("expected beginNegotiation to succeed")
	}

	// пока negotiating — накапливаем pending
	p.markPending()

	// завершаем negotiation
	p.endNegotiation()

	// pending должен быть обработан ровно один раз
	if !p.takePending() {
		t.Fatal("expected pending renegotiation after endNegotiation")
	}

	if p.takePending() {
		t.Fatal("pending should be cleared after takePending")
	}
}

func TestPeer_Negotiation_IsThreadSafe(t *testing.T) {
	p := &Peer{}

	done := make(chan struct{})

	go func() {
		for i := 0; i < 1000; i++ {
			p.beginNegotiation()
			p.endNegotiation()
		}
		done <- struct{}{}
	}()

	go func() {
		for i := 0; i < 1000; i++ {
			p.markPending()
			p.takePending()
		}
		done <- struct{}{}
	}()

	<-done
	<-done
}
