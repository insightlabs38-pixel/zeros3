package main

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestMA453WideClippedFrameRetainsWholeProof(t *testing.T) {
	root := os.Getenv("LR236_INPUT")
	if root == "" {
		t.Fatal("set LR236_INPUT")
	}
	basis := lr222Read(t, root, "zlib-1.3.2.tar.gz", "bb329a0a2cd0274d05519d61c667c062e06990d72e125ee2dfa8de64f0119d16")
	target := lr222Read(t, root, "zlib-1.4.tar.gz", "02dd159783677a749c04adbdd02b55b8a2bcc7e054f51b76b549199a916ad584")
	c := lr232Compile(t, basis, target, lr232Fixed(len(basis), 32<<10))
	for slot, f := range c.plan.index.Frames {
		if f.Raw {
			continue
		}
		a := c.plan.index.HeaderLen + f.Start/8
		b := c.plan.index.HeaderLen + (f.End+7)/8
		if b-a < 64<<10 {
			continue
		}
		fetch := func(_ int, d [32]byte) ([]byte, error) { return c.get(d) }
		for _, r := range [][2]int{{a + 2, a + 31}, {a - 1, a + 31}, {b - 31, b + 1}} {
			pos, end := max(0, r[0]), min(len(target), r[1])
			p, work, e := c.plan.readMembersContext(t.Context(), pos, end-pos, len(c.recipe), fetch)
			if e != nil || !bytes.Equal(p, target[pos:end]) || work <= int64(len(c.recipe)) {
				t.Fatal("clip not exact", r, e, work)
			}
			changed := *c.plan
			changed.index.Frames = slices.Clone(c.plan.index.Frames)
			changed.index.Frames[slot].Sum[0] ^= 1
			p, _, e = changed.readMembersContext(t.Context(), pos, end-pos, len(c.recipe), fetch)
			if p != nil || !errors.Is(e, errDeflateTranslate) {
				t.Fatal("released bytes without complete frame proof", r, e, len(p))
			}
		}
		t.Logf("verified clipped frame width %d", b-a)
		return
	}
	t.Fatal("no suitable translated frame in exact fixture")
}
