package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma415Frames(seq uint64, n int) []byte {
	b := agHeader(seq)
	for i := range n {
		raw := agTomb(sha256.Sum256(fmt.Appendf(nil, "ma415-%d", i)), uint64(i+1))
		b = append(b, raw...)
	}
	return b
}
func TestMA415TailPositions(t *testing.T) {
	const q = 15
	body := ma415Frames(q, 100)
	orig := int64(len(body))
	body = append(body, []byte("retained trailing padding fixture")...)
	body = append(body, agTomb(sha256.Sum256([]byte("new-a")), 17)...)
	body = append(body, agTomb(sha256.Sum256([]byte("new-b")), 18)...)
	body = append(body, agFrame(agSealFrame, []byte{0})...)
	for cut := int(orig); cut <= len(body); cut++ {
		a, ae, as, ad := ma415ScanOriginal(body[:cut], q, orig)
		b, be, bs, bd := agScanAt(body[orig:cut], q, 0, orig)
		if !slices.Equal(a, b) || ae != be || as != bs || !slices.Equal(ad, bd) {
			t.Fatal("absolute scan differs", cut, ae, be, ad, bd)
		}
	}
}

type ma415Receipt struct {
	end, size, live int64
	entries         int
	win             map[[32]byte]agLoc
}

func ma415Measure(t *testing.T, tail bool, n int) (ma415Receipt, int64, uint64) {
	t.Helper()
	l := newAuthLab(t)
	raw := ma415Frames(1, n)
	if e := os.MkdirAll(l.s.agDir(), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(l.s.agPath(1), raw, 0600); e != nil {
		t.Fatal(e)
	}
	if l.s.agDir() != filepath.Join(l.dir, "bodies", agDirName) {
		t.Fatal("expected isolated grouped fixture")
	}
	if e := l.s.agRefresh(); e != nil {
		t.Fatal(e)
	}
	w, e := os.OpenFile(l.s.agPath(1), os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	var elapsed int64
	var volume uint64
	fn := l.s.ma415Original
	if tail {
		fn = l.s.agTailLocked
	}
	x := &l.s.auth.ag
	for j := range 64 {
		// Same content is appended occasionally to exercise winner and older-frame accounting.
		source := j
		if j%3 == 0 {
			source = j + 17
		}
		wire := agTomb(sha256.Sum256(fmt.Appendf(nil, "ma415-%d", source)), uint64(n+j+2))
		if _, e = w.Write(wire); e != nil {
			t.Fatal(e)
		}
		var x0, x1 runtime.MemStats
		runtime.ReadMemStats(&x0)
		start := time.Now()
		x.mu.Lock()
		e = fn()
		x.mu.Unlock()
		elapsed += time.Since(start).Microseconds()
		runtime.ReadMemStats(&x1)
		volume += x1.TotalAlloc - x0.TotalAlloc
		if e != nil {
			t.Fatal(e)
		}
	}
	x.mu.RLock()
	g := x.groups[1]
	out := ma415Receipt{g.end, g.size, g.live, len(g.ents), map[[32]byte]agLoc{}}
	for s, v := range x.win {
		out.win[s] = v
	}
	x.mu.RUnlock()
	return out, elapsed, volume
}
func TestMA415NativeTail(t *testing.T) {
	for _, n := range []int{500, 15000} {
		var want ma415Receipt
		for i, v := range []bool{false, true, true, false, false, true} {
			a, us, alloc := ma415Measure(t, v, n)
			if i == 0 {
				want = a
			} else if !reflect.DeepEqual(want, a) {
				t.Fatal("native reread altered winners", n, i)
			}
			t.Logf("MA415 prefix_frames %d tail_only %t trial %d rereads 64 cumulative_us %d allocations_B %d final_size %d final_entries %d winners %d", n, v, i, us, alloc, a.size, a.entries, len(a.win))
		}
	}
}
