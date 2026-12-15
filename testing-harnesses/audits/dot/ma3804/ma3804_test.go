package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var ma3804Mode int

func TestMA3804GitReplayCopies(t *testing.T) {
	defer func() { ma3804Mode = 0 }()
	exact := func(name string, env *repEnv, id [32]byte, want []byte, rounds int) {
		t.Run(name, func(t *testing.T) {
			sum := sha256.Sum256(want)
			call, e := env.open(id)
			mustOK(t, e)
			if call.Rep.Kind != repKindGit {
				t.Fatal("non-Git fallback")
			}
			meta, tab, e := gitTable(call)
			mustOK(t, e)
			if len(meta) == 0 || len(tab) == 0 {
				t.Fatal("empty stream roster")
			}
			for mode := range 4 {
				ma3804Mode = mode
				var out bytes.Buffer
				n, got, e := env.reconstruct(id, &out)
				if e != nil || n != int64(len(want)) || got != sum || !bytes.Equal(want, out.Bytes()) {
					t.Fatalf("arm %d exact body/trailer mismatch: %v", mode, e)
				}
			}
			for j := range rounds {
				for i := range 4 {
					mode := (i + j) % 4
					ma3804Mode = mode
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					n, got, e := env.reconstruct(id, io.Discard)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					if e != nil || n != int64(len(want)) || got != sum {
						t.Fatalf("timed hash mismatch %d: %v", mode, e)
					}
					t.Logf("MA3804 price name=%s round=%d mode=%d ns=%d alloc=%d mallocs=%d bytes=%d rows=%d", name, j, mode, ns, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs, n, len(tab))
				}
			}
			t.Logf("MA3804 exact: %s sha=%x all four arms", name, sum)
		})
	}
	rounds := 5
	if testRace {
		rounds = 1
	}
	for i, f := range repGitFixtures(t) {
		src := newRepMem()
		for name, b := range f.Objects {
			if fmt.Sprintf("%x", src.put(b)) != name {
				t.Fatal("fixture digest mismatch")
			}
		}
		exact(fmt.Sprintf("legacy-%d", i), &repEnv{Src: src, Limits: repProdLimits}, src.put(f.Root), f.Input, 1)
	}
	for _, name := range []string{"default", "full"} {
		ma3804Mode = 0
		data, e := os.ReadFile(filepath.Join(os.Getenv("MA3804_ASSETS"), name+".pack"))
		mustOK(t, e)
		l := newRepLab(t, repModePrefer)
		key := name + ".pack"
		l.put(key, data)
		_, man := l.manifest(key)
		root := repMustRoot(t, l.s, man.ManifestUUID)
		src := l.s.newRepSource(root.Descs, nil)
		exact(name, &repEnv{Src: src, Limits: repProdLimits}, root.Rep, data, rounds)
		src.close()
		l.close()
	}
}
