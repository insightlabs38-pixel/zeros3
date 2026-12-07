package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

func ma427Layout(n int) *repCall {
	p := &repObject{Kind: repKindBitPatch, Size: 4096}
	p.Recipe = binary.AppendUvarint(nil, uint64(n))
	for j := range n {
		c := sha256.Sum256(fmt.Appendf(nil, "ma427-%d", j))
		p.Members = append(p.Members, repMember{SHA: c, Role: repStored, Size: int64(1 + j%15)})
	}
	p.Members = append(p.Members, repMember{SHA: sha256.Sum256([]byte("frame")), Role: repStored, Size: 4097})
	h := sha256.Sum256([]byte("frame-output"))
	p.Recipe = append(p.Recipe, h[:]...)
	wire, e := p.marshal()
	if e != nil {
		panic(e)
	}
	return &repCall{Rep: p, ID: sha256.Sum256(wire), env: &repEnv{Cache: newRepReadCache(1 << 20)}}
}
func TestMA427BitPatchLayoutIdentity(t *testing.T) {
	for _, n := range []int{1, 17, 256, 4096} {
		c := ma427Layout(n)
		old, e := parseBitPatchLayout(c.Rep)
		if e != nil {
			t.Fatal(e)
		}
		for range 4 {
			p, e := bitPatchCallLayout(c)
			if e != nil || old.frames != p.frames || !slices.Equal(old.sourceEnd, p.sourceEnd) {
				t.Fatal("layout differs", n, e)
			}
		}
		if _, ok := c.env.Cache.getDerived(c.ID).(bitPatchLayout); !ok {
			t.Fatal("no immutable exact layout hit")
		}
		broken := *c.Rep
		broken.Recipe = nil
		// A constructed invalid object without an authenticated identity must not borrow a cache hit.
		tmp := &repCall{Rep: &broken, env: c.env}
		if _, e := bitPatchCallLayout(tmp); e == nil {
			t.Fatal("invalid uncached layout was accepted")
		}
	}
}

var ma427TestLayout bitPatchLayout

func BenchmarkMA427BitPatchLayout(b *testing.B) {
	for _, n := range []int{16, 256, 4096} {
		c := ma427Layout(n)
		if _, e := bitPatchCallLayout(c); e != nil {
			b.Fatal(e)
		}
		for _, hot := range []bool{false, true} {
			b.Run(fmt.Sprintf("sources%d/hit%t", n, hot), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var e error
					if hot {
						ma427TestLayout, e = bitPatchCallLayout(c)
					} else {
						ma427TestLayout, e = parseBitPatchLayout(c.Rep)
					}
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
