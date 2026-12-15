package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestMA4030SignedZN7Destination(t *testing.T) {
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
	ctx := l.s.newAuthCtx()
	defer ctx.close()
	b, _, e := ctx.body(sha256Sum(want), 0, 1)
	mustOK(t, e)
	zn, ok := b.(*authZN7Body)
	if !ok {
		t.Fatal("test did not get typed ZN7 body")
	}
	zn.directRange = true
	p := bytes.Repeat([]byte{0xaf}, 64)
	off := len(want) - 19
	n, e := zn.ReadAt(p, int64(off))
	if n != 19 || !errors.Is(e, io.EOF) || !bytes.Equal(p[:19], want[off:]) || !bytes.Equal(p[19:], bytes.Repeat([]byte{0xaf}, 45)) {
		t.Fatalf("short EOF or unused tail differs: %d %v", n, e)
	}
	g := bytes.Repeat([]byte{0x5a}, 16)
	_, _, e = zn.obj.readRangeInto(context.Background(), 0, 15, zn.res, zn.opt, g)
	if !errors.Is(e, ncNumcoreErrRange7) || !bytes.Equal(g, bytes.Repeat([]byte{0x5a}, 16)) {
		t.Fatal("wrong destination length not rejected cleanly")
	}
	t.Log("MA4030 exact: four signed ranges, whole, EOF tail and wrong destination size")
}
