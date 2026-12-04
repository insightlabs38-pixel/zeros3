package main

import (
	"fmt"
	"os"
	"testing"
)

func TestLR21SectionIdentities(t *testing.T) {
	p := lr21GitFixture(t, 1, os.Getenv("LR21_CORPUS"))
	l := newRepLab(t, repModePrefer)
	for i, raw := range p {
		key := fmt.Sprintf("rev%03d", i)
		l.put(key, raw)
		e, _ := l.manifest(key)
		root := repMustRoot(t, l.s, e.manifestUUID)
		src := l.s.newRepSource(root.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		c, err := env.open(root.Rep)
		src.close()
		if err != nil || c.Rep.Kind != repKindMerkle {
			t.Fatalf("open owning recipe: %v", err)
		}
		t.Logf("LR21IDENTITY key=%s digest=%x indexes=%d", key, root.Rep, len(c.Rep.Indexes))
		for j, x := range c.Rep.Indexes {
			t.Logf("LR21IDENTITY key=%s ord=%d ref=%x count=%d", key, j, x.Ref, x.Count)
		}
	}
}
