package main

import (
	"context"
	"runtime"
	"testing"
	"time"
)

type s1Probe struct {
	beginBG     func() (uint64, bool)
	endBG       func(uint64)
	beginDemand func() bool
	endDemand   func()
	settle      func()
	close       func(time.Duration, context.CancelFunc)
	state       func() (uint64, bool, int)
}

func TestMA2574MixedDrainObservers(t *testing.T) {
	for _, label := range []string{"stock-a", "stock-b", "bounded-wakes"} {
		t.Run(label, func(t *testing.T) {
			for _, size := range []int{1, 64, 2048} {
				var a s1StockFills
				var b s1LeanFills
				p := s1Probe{a.startBG, a.doneBG, a.startDemand, a.doneDemand, a.settle, a.shut, func() (uint64, bool, int) {
					a.mu.Lock()
					defer a.mu.Unlock()
					return a.epoch, a.closed, a.inspectionWakes
				}}
				if label == "bounded-wakes" {
					p = s1Probe{b.startBG, b.doneBG, b.startDemand, b.doneDemand, b.settle, b.shut, func() (uint64, bool, int) {
						b.mu.Lock()
						defer b.mu.Unlock()
						return b.epoch, b.closed, b.inspectionWakes
					}}
				}
				for range size {
					if !p.beginDemand() {
						t.Fatal("open demand rejected")
					}
				}
				epoch, ok := p.beginBG()
				if !ok {
					t.Fatal("open background rejected")
				}
				for range size - 1 {
					if e, ok := p.beginBG(); !ok || e != epoch {
						t.Fatal("wrong background epoch")
					}
				}
				settled, finished := make(chan struct{}), make(chan struct{})
				go func() { p.settle(); close(settled) }()
				waitStage := func(fn func(uint64, bool) bool) {
					end := time.Now().Add(3 * time.Second)
					for {
						epoch, closed, _ := p.state()
						if fn(epoch, closed) {
							return
						}
						if time.Now().After(end) {
							t.Fatal("observer did not enter")
						}
						runtime.Gosched()
					}
				}
				waitStage(func(e uint64, _ bool) bool { return e > epoch })
				go func() { p.close(15*time.Second, func() {}); close(finished) }()
				waitStage(func(_ uint64, c bool) bool { return c })
				if p.beginDemand() {
					t.Fatal("closed demand admitted")
				}
				if _, ok = p.beginBG(); ok {
					t.Fatal("closed background admitted")
				}
				for range size - 1 {
					p.endBG(epoch)
					p.endDemand()
					runtime.Gosched()
				}
				_, _, partial := p.state()
				if label == "bounded-wakes" && partial != 0 {
					t.Fatalf("partial completions caused %d wakes", partial)
				}
				select {
				case <-settled:
					t.Fatal("existing BG not settled")
				default:
				}
				select {
				case <-finished:
					t.Fatal("close did not wait")
				default:
				}
				p.endBG(epoch)
				select {
				case <-settled:
				case <-time.After(3 * time.Second):
					t.Fatal("settle incorrectly waits on demand")
				}
				select {
				case <-finished:
					t.Fatal("close did not wait on admitted demand")
				default:
				}
				p.endDemand()
				select {
				case <-finished:
				case <-time.After(3 * time.Second):
					t.Fatal("close did not drain")
				}
				_, _, total := p.state()
				t.Logf("MA2574 arm=%s per_type=%d partial_wakes=%d total_wakes=%d", label, size, partial, total)
			}
		})
	}
}
