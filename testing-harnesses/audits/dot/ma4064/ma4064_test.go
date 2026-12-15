package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
)

func TestMA4064SignedZN7Combined(t *testing.T) {
	l := zn7Lab(t, 4)
	l.reclaim()
	l.migrate(AuthPolicy{MinSaving: 0.05, MaxDepth: 2, MaxBases: 2, MaxReadAmp: -1, AllowDelta: true})
	l.reclaim()
	var key string
	for i := range 4 {
		candidate := fmt.Sprintf("model/v%d.safetensors", i)
		want := l.want[candidate]
		digest := sha256Sum(want)
		r, e := l.s.authLoad(digest)
		mustOK(t, e)
		if r == nil || r.Form != authFormDelta {
			continue
		}
		ctx := l.s.newAuthCtx()
		ok := authZN7IsContainer(ctx, r)
		ctx.close()
		if ok {
			key = candidate
			break
		}
	}
	if key == "" {
		t.Fatal("no verified ZN7 container in fixture")
	}
	want := l.want[key]
	l.s.SetAuthorityCache(0)
	signed := gf2SignedReader(t, l)
	for _, x := range [][2]int{{47 << 10, 4 << 10}, {(512 << 10) - 8191, 128 << 10}, {64 << 10, 1 << 20}, {19 << 10, len(want) - (64 << 10)}} {
		r, f := l.s.auth.rangeReads.Load(), l.s.auth.fallbacks.Load()
		if p := signed(key, x[0], x[1]); !bytes.Equal(p, want[x[0]:x[0]+x[1]]) || l.s.auth.rangeReads.Load() != r+1 || l.s.auth.fallbacks.Load() != f {
			t.Fatalf("signed direct read differed or bypassed: %v", x)
		}
	}
	if got := signed(key, 0, 0); !bytes.Equal(got, want) {
		t.Fatal("whole route changed")
	}

	man := l.man(key)
	open := func(n int) (*authObjReader, *authZN7Body) {
		reader, e := l.s.authOpenReader(man, byteRange{64 << 10, int64((64 << 10) + n - 1)})
		mustOK(t, e)
		primed, ok := reader.(*primedReader)
		if !ok {
			t.Fatal("test request is not primed authority")
		}
		got, ok := primed.rd.(*authObjReader)
		if !ok {
			t.Fatal("test request is not direct authority")
		}
		zn, ok := got.body.(*authZN7Body)
		if !ok || !zn.directRange {
			t.Fatal("test request is not direct ZN7")
		}
		return got, zn
	}
	short, small := open(4096)
	if small.retainRangeWindows || small.rangeWindows != nil {
		t.Fatal("tiny request retained cache")
	}
	scratch := bytes.Repeat([]byte{0xaf}, 64)
	at := len(want) - 19
	n, e := small.ReadAt(scratch, int64(at))
	if n != 19 || !errors.Is(e, io.EOF) || !bytes.Equal(scratch[:19], want[at:]) || !bytes.Equal(scratch[19:], bytes.Repeat([]byte{0xaf}, 45)) {
		t.Fatalf("short range EOF or tail changed: %d %v", n, e)
	}
	bad := bytes.Repeat([]byte{0x5a}, 16)
	_, _, e = small.obj.readRangeSession(context.Background(), 0, 15, ncNumcore_newSession(small.res, small.opt.CacheBytes), small.opt, bad)
	if !errors.Is(e, ncNumcoreErrRange7) || !bytes.Equal(bad, bytes.Repeat([]byte{0x5a}, 16)) {
		t.Fatal("wrong destination length not rejected cleanly")
	}
	short.close()
	w1, b1 := open(1 << 20)
	defer w1.close()
	if !b1.retainRangeWindows || b1.rangeWindows == nil || b1.rangeWindows.used < 1 || b1.rangeWindows.used > authZN7CarryBytes {
		t.Fatal("first wide piece did not obey carry budget")
	}
	w2, b2 := open(1 << 20)
	defer w2.close()
	if b2.rangeWindows == nil || b1.rangeWindows == b2.rangeWindows {
		t.Fatal("separate requests shared decode state")
	}
	p, e := w1.next()
	mustOK(t, e)
	if !bytes.Equal(p, want[(64<<10)+authReadPiece:(64<<10)+2*authReadPiece]) || b1.rangeWindows.used > authZN7CarryBytes {
		t.Fatal("next exact piece or carry bound differs")
	}
	var wg sync.WaitGroup
	rr, f := l.s.auth.rangeReads.Load(), l.s.auth.fallbacks.Load()
	for k := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			at, n := (501<<10)+k*1229, 550<<10
			if got := signed(key, at, n); !bytes.Equal(got, want[at:at+n]) {
				t.Errorf("concurrent signed range %d differs", k)
			}
		}()
	}
	wg.Wait()
	if l.s.auth.rangeReads.Load()-rr != 4 || l.s.auth.fallbacks.Load() != f {
		t.Fatal("concurrent probe bypassed direct authority")
	}
	t.Log("MA4064 exact: tiny bypass, bounded pieces, separate requests, short EOF/tail and signed concurrency")
}
