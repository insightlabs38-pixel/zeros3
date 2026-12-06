package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA179JoinsAndReportsInEmissionOrder(t *testing.T) {
	first := errors.New("earlier emission failed")
	later := errors.New("later emission failed")
	entered := make(chan string, 4)
	release := make(chan struct{})
	var count atomic.Int32
	w := snapshotPageWriter179{parallel: true, write: func(_, p string, _ []byte) error {
		entered <- p
		<-release
		count.Add(1)
		if p == "1" {
			return first
		}
		if p == "3" {
			return later
		}
		return nil
	}}
	if len(snapshotPageCredits179) != 0 {
		t.Fatal("reserved credit before test")
	}
	for i := range 3 {
		if e := w.add(fmt.Sprint(i), []byte("private page")); e != nil {
			t.Fatal(e)
		}
	}
	end := make(chan error, 1)
	go func() { end <- w.add("3", []byte("private page")) }()
	for range 4 {
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			close(release)
			t.Fatal("batch failed to overlap")
		}
	}
	select {
	case e := <-end:
		close(release)
		t.Fatal("returned before joining", e)
	default:
	}
	close(release)
	if e := <-end; !errors.Is(e, first) || count.Load() != 4 || w.n != 0 || len(snapshotPageCredits179) != 0 {
		t.Fatal(e, count.Load(), w.n)
	}
}
func TestMA179CreditExhaustionIsSerial(t *testing.T) {
	for i := 0; i < cap(snapshotPageCredits179); i++ {
		snapshotPageCredits179 <- struct{}{}
	}
	defer func() {
		for i := 0; i < cap(snapshotPageCredits179); i++ {
			<-snapshotPageCredits179
		}
	}()
	var seen []string
	var lock sync.Mutex
	w := snapshotPageWriter179{parallel: true, write: func(_, p string, _ []byte) error {
		lock.Lock()
		seen = append(seen, p)
		lock.Unlock()
		return nil
	}}
	for i := range 4 {
		if e := w.add(fmt.Sprint(i), []byte("private")); e != nil {
			t.Fatal(e)
		}
	}
	for i, p := range seen {
		if p != fmt.Sprint(i) {
			t.Fatal("worker order changed in serial mode", seen)
		}
	}
}
func TestMA179PrefersEarlierWriteOnLaterValidationError(t *testing.T) {
	failure := errors.New("earlier write")
	w := snapshotPageWriter179{parallel: true, write: func(_, p string, _ []byte) error { return failure }}
	if e := w.add("first", []byte("private")); e != nil {
		t.Fatal(e)
	}
	if e := w.preferEarlier(errors.New("later page validation")); !errors.Is(e, failure) || w.n != 0 {
		t.Fatal(e, w.n)
	}
}
func TestMA179KeepsFastWritesSerialAndOnlyWidensOnSlowPrefix(t *testing.T) {
	slow := snapshotPageWriter179{write: func(_, _ string, _ []byte) error { time.Sleep(time.Millisecond); return nil }}
	if slow.parallel {
		t.Fatal("start widened")
	}
	for i := range 3 {
		if e := slow.add(fmt.Sprint(i), nil); e != nil {
			t.Fatal(e)
		}
		if i < 2 && slow.parallel {
			t.Fatal("widened before three observations")
		}
	}
	if !slow.parallel || slow.n != 0 {
		t.Fatal("did not learn slow writes")
	}
	serial := snapshotPageWriter179{probes: 3, slow: 1, write: func(_, _ string, _ []byte) error { return nil }}
	if e := serial.add("one", nil); e != nil || serial.parallel || serial.n != 0 {
		t.Fatal("serial lane changed", e)
	}
}
