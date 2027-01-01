package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestReadPinExpiry5303(t *testing.T) {
	specs, root := fixture(t)
	a := specs[0]
	capacity, _ := measure(t, []Spec{a})
	l := Ledger{Dir: t.TempDir()}
	tok, e := l.Reserve(capacity, 1, 5, a)
	must(t, e)
	stageAll(t, l, capacity, 1, a, tok, root)
	barrier := make(chan struct{}, 2)
	release := make(chan struct{})
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			done <- l.WithLeaseRead(capacity, 2, a, tok, func(read func(Part, io.Writer) error) error {
				barrier <- struct{}{}
				<-release
				for _, p := range a.Parts {
					var b bytes.Buffer
					if e := read(p, &b); e != nil {
						return e
					}
					if digest(b.Bytes()) != p.SHA256 || int64(b.Len()) != p.Length {
						return errors.New("borrowed payload mismatch")
					}
				}
				return nil
			})
		}()
	}
	for i := 0; i < 2; i++ {
		select {
		case <-barrier:
		case <-time.After(5 * time.Second):
			t.Fatal("read pin blocked")
		}
	}
	must(t, l.Expire(capacity, 5))
	s, _, n := state(t, l, capacity)
	if len(s.Entries) != 1 || n != capacity || physical(t, l) != capacity {
		t.Fatal("borrowed expiry must remain charged")
	}
	if e = l.WithLeaseRead(capacity, 5, a, tok, func(func(Part, io.Writer) error) error { return nil }); e == nil {
		t.Fatal("new borrow expired")
	}
	if _, e = l.Reserve(capacity, 5, 9, a); e == nil {
		t.Fatal("expired pin replaced")
	}
	b := a
	b.Key = "same-parts-alias"
	bTok, e := l.Reserve(capacity, 5, 9, b)
	must(t, e)
	stageAll(t, l, capacity, 5, b, bTok, root)
	distinct := a
	distinct.Key = "extra"
	distinct.Parts = append(append([]Part(nil), a.Parts...), Part{"chunks", digest([]byte("new")), 3})
	if _, e = l.Reserve(capacity, 5, 9, distinct); e == nil {
		t.Fatal("unaccounted pin capacity")
	}
	close(release)
	for i := 0; i < 2; i++ {
		must(t, <-done)
	}
	must(t, l.Expire(capacity, 5))
	s, _, n = state(t, l, capacity)
	if len(s.Entries) != 1 || n != capacity {
		t.Fatal("alias ownership")
	}
	must(t, l.Expire(capacity, 9))
	_, _, n = state(t, l, capacity)
	if n != 0 || physical(t, l) != 0 {
		t.Fatal("reclamation")
	}
	t.Logf("two simultaneous exact readers, unrelated shared-alias staging, expired retention=%d bytes until last pin released", capacity)
}
func TestReadPinExitHelper5303(t *testing.T) {
	if os.Getenv("ZS_PIN_CHILD5303") == "" {
		return
	}
	specs, root := fixture(t)
	_ = root
	a := specs[0]
	cap, _ := measure(t, []Spec{a})
	l := Ledger{Dir: os.Getenv("ZS_PIN_CHILD5303")}
	s, _, _ := state(t, l, cap)
	tok := s.Entries[key(a)].Token
	must(t, l.WithLeaseRead(cap, 2, a, tok, func(read func(Part, io.Writer) error) error {
		must(t, read(a.Parts[0], io.Discard))
		os.Exit(73)
		return nil
	}))
}
func TestReadPinExit5303(t *testing.T) {
	specs, root := fixture(t)
	a := specs[0]
	cap, _ := measure(t, []Spec{a})
	l := Ledger{Dir: t.TempDir()}
	tok, e := l.Reserve(cap, 1, 5, a)
	must(t, e)
	stageAll(t, l, cap, 1, a, tok, root)
	if os.Getenv("ZS_LEASE_FIXTURE") == "" {
		t.Skip("native fixture required for child reproducibility")
	}
	cmd := exec.Command(os.Args[0], "-test.run", "^TestReadPinExitHelper5303$")
	cmd.Env = append(os.Environ(), "ZS_PIN_CHILD5303="+l.Dir)
	b, e := cmd.CombinedOutput()
	ex, ok := e.(*exec.ExitError)
	if !ok || ex.ExitCode() != 73 {
		t.Fatal("child exit", e, string(b))
	}
	must(t, l.Expire(cap, 5))
	_, _, n := state(t, l, cap)
	if n != 0 || physical(t, l) != 0 {
		t.Fatal("exit pin retained")
	}
	if _, e = os.Stat(filepath.Join(l.Dir, "pins", key(a))); e != nil {
		t.Fatal("stable pin inode", e)
	}
	t.Log("child terminated with a borrowed actual part; next expiry reclaimed exact closure")
}
