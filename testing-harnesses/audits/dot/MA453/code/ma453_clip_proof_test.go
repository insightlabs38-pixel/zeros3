package main

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestMA453ClippedFrameRetainsWholeProof(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	basis := lr222Read(t, root, "nginx-1.28.2.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3")
	target := lr222Read(t, root, "nginx-1.28.3.tar.gz", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918")
	c := lr232Compile(t, basis, target, lr232Fixed(len(basis), 32<<10))
	for slot, f := range c.plan.index.Frames {
		if f.Raw {
			continue
		}
		a := c.plan.index.HeaderLen + f.Start/8
		b := c.plan.index.HeaderLen + (f.End+7)/8
		if b-a < 48 {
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
		return
	}
	t.Fatal("no suitable translated frame in exact fixture")
}
