package main

import (
	"bytes"
	"testing"
)

func TestMA4666NativeRegistryWire(t *testing.T) {
	for _, c := range []struct {
		n, r      int
		alternate bool
	}{{0, 0, false}, {1, 1, true}, {128, 8, true}, {4096, 1024, false}, {32768, 4096, false}} {
		g := newRegistry4636(c.n, c.r, c.alternate)
		a := *g
		want, e := sealJSON(&a, &a.Sum)
		if e != nil {
			t.Fatal(e)
		}
		got, e := g.encode()
		if e != nil || !bytes.Equal(want, got) || a.Sum != g.Sum {
			t.Fatal("different canonical bytes", c, e)
		}
		fresh, e := decodeRemoteRegistry(got)
		if e != nil || fresh.Sum != g.Sum || len(fresh.Roots) != c.n || len(fresh.Released) != c.r {
			t.Fatal("old reader mismatch", c, e)
		}
		t.Logf("MA4666 native roots=%d releases=%d canonical_bytes=%d", c.n, c.r, len(got))
	}
}
