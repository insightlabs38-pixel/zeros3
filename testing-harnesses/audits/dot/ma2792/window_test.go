package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"sync"
	"testing"
	"time"
)

func TestMA2792WindowFlight(t *testing.T) {
	a := make([]byte, 2*packWindowBytes+8192)
	for i := 0; i < len(a); i += 32 {
		h := sha256.Sum256([]byte{byte(i >> 5), byte(i >> 13), byte(i >> 19)})
		copy(a[i:], h[:])
	}
	path := t.TempDir() + "/release.pack"
	mustOK(t, os.WriteFile(path, a, 0600))
	for _, same := range []bool{true, false} {
		const n = 4
		enter := make(chan struct{}, n)
		release := make(chan struct{})
		ready := make(chan struct{})
		ma2792BeforeWindowRead = func() { enter <- struct{}{}; <-release }
		tr := new(packTrace)
		w := &packWindows{tr: tr}
		var g sync.WaitGroup
		for i := 0; i < n; i++ {
			g.Add(1)
			go func(i int) {
				defer g.Done()
				<-ready
				off := 4096 + i*96
				if !same && i%2 == 1 {
					off += packWindowBytes
				}
				got, e := w.get(path, int64(off), 96)
				if e != nil || !bytes.Equal(got, a[off:off+96]) {
					t.Errorf("incorrect joined range %d: %v", i, e)
				}
			}(i)
		}
		close(ready)
		expected := n
		if ma2792Flight {
			expected = 1
			if !same {
				expected = 2
			}
		}
		for i := 0; i < expected; i++ {
			select {
			case <-enter:
			case <-time.After(3 * time.Second):
				close(release)
				g.Wait()
				t.Fatal("expected independent file fetches", i, expected)
			}
		}
		close(release)
		g.Wait()
		if tr.WinReads.Load() != int64(expected) || tr.WinBytes.Load() != int64(expected*packWindowBytes) {
			t.Fatal("wrong physical fetch counters", same, tr.WinReads.Load(), tr.WinBytes.Load())
		}
		if w.Hits != int64(n-expected) || len(w.pending) != 0 {
			t.Fatal("wrong satisfied request counters", w.Hits, len(w.pending))
		}
		ma2792BeforeWindowRead = nil
		t.Logf("MA2792 window diagnostic same=%t readats=%d bytes=%d requests=%d", same, tr.WinReads.Load(), tr.WinBytes.Load(), n)
	}
	// The existing read-at contract allows a short physical read if the
	// complete requested record is present, but never accepts a short record.
	w := &packWindows{}
	got, e := w.get(path, int64(len(a)-96), 96)
	mustOK(t, e)
	if !bytes.Equal(got, a[len(a)-96:]) {
		t.Fatal("short physical tail")
	}
	if got, e = w.get(path, int64(len(a)-12), 48); e != io.ErrUnexpectedEOF || got != nil {
		t.Fatal("short record accepted", e)
	}
}
