package main

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"testing"
)

func TestMA439BitPatchPooledSources(t *testing.T) {
	raw, _, id, objects := ma430Fixture(t)
	src := ma429Source(func(h [32]byte) ([]byte, error) {
		p, ok := objects[h]
		if !ok {
			return nil, fmt.Errorf("not found")
		}
		return p, nil
	})
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(4 << 20)}
	r, e := env.loadRep(id)
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 25 {
				off := (i*25 + j) * 25223 % (len(raw) - 4096)
				c := repCall{Rep: r, ID: id, env: env}
				var out bytes.Buffer
				if e := bitPatchRead(&c, int64(off), 4096, &out); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
					t.Error(off, e)
				}
			}
		}()
	}
	wg.Wait()
	// Force a late component fetch to fail, then re-run the same pooled operation.
	seenBad := false
	broken := ma429Source(func(h [32]byte) ([]byte, error) {
		if h == r.Members[1].SHA {
			seenBad = true
			return nil, fmt.Errorf("test read failure")
		}
		return src(h)
	})
	invalid := *env
	invalid.Src = broken
	a := repCall{Rep: r, ID: id, env: &invalid}
	if e := bitPatchRead(&a, 0, int64(len(raw)), io.Discard); e == nil || !seenBad {
		t.Fatal("fault was not returned", e)
	}
	a = repCall{Rep: r, ID: id, env: env}
	var check bytes.Buffer
	if e := bitPatchRead(&a, 0, int64(len(raw)), &check); e != nil || !bytes.Equal(check.Bytes(), raw) {
		t.Fatal("pool did not recover after fault", e)
	}

}
func BenchmarkMA439BitPatchPooledSources(b *testing.B) {
	raw, r, id, objects := ma430Fixture(b)
	src := ma429Source(func(h [32]byte) ([]byte, error) { return objects[h], nil })
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(4 << 20)}
	for _, l := range []struct {
		name  string
		reuse bool
	}{{"layout-only", false}, {"pool", true}} {
		for _, r0 := range []struct {
			name   string
			off, n int
		}{{"sparse4k", 0, 4096}, {"dense4k", 32768, 4096}, {"whole", 0, len(raw)}} {
			b.Run(r0.name+"/"+l.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					c := repCall{Rep: r, ID: id, env: env}
					if e := bitPatchReadMode(&c, int64(r0.off), int64(r0.n), io.Discard, l.reuse); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
