package main

import (
	"crypto/md5"
	"crypto/sha256"
	"testing"
	"time"
)

func TestMA184OnlyLeasesWhenNeededAndNeverExceedsCap(t *testing.T) {
	p := newIngestPipe(sha256.New(), md5.New())
	ended := false
	defer func() {
		if !ended {
			p.close()
		}
	}()
	if p.leased != 0 || len(p.free) != 0 {
		t.Fatal("eager memory reservation")
	}
	seen := map[*[]byte]bool{}
	b := make([]*pipeBatch, 0, pipeBuffers)
	for i := range pipeBuffers {
		v := p.take()
		if seen[v.pb] || p.leased != i+1 {
			t.Fatal("wrong ownership", p.leased, i)
		}
		v.refs.Store(1)
		seen[v.pb] = true
		b = append(b, v)
	}
	want := b[2]
	done := make(chan *pipeBatch, 1)
	started := make(chan struct{})
	go func() { close(started); done <- p.take() }()
	<-started
	select {
	case <-done:
		t.Fatal("producer escaped hard cap")
	case <-time.After(5 * time.Millisecond):
	}
	p.release(want)
	select {
	case got := <-done:
		if got != want || p.leased != pipeBuffers {
			t.Fatal("did not reuse the released exact buffer")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("producer did not resume")
	}
	p.close()
	ended = true
	for _, pb := range p.owned {
		if pb != nil {
			t.Fatal("leased buffer left owned after close")
		}
	}
}
