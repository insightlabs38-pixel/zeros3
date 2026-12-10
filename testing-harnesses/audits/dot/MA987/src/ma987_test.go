package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

var ma987Mode atomic.Bool
var ma987Seen, ma987Eligible, ma987Applied, ma987PageCalls atomic.Int64

func TestMA987NestedSQLiteFileSource(t *testing.T) {
	b, e := os.ReadFile("../../ma982/data/current-1024.db")
	mustOK(t, e)
	var plain bytes.Buffer
	tw := tar.NewWriter(&plain)
	mustOK(t, tw.WriteHeader(&tar.Header{Name: "independent.db", Size: int64(len(b)), Mode: 0600}))
	_, e = tw.Write(b)
	mustOK(t, e)
	mustOK(t, tw.Close())
	var gz bytes.Buffer
	z := gzip.NewWriter(&gz)
	_, e = z.Write(plain.Bytes())
	mustOK(t, e)
	mustOK(t, z.Close())
	for _, route := range []struct {
		name     string
		bytes    []byte
		explicit bool
	}{
		{"explicit-tar-file", plain.Bytes(), true}, {"manifest-gzip-tar", gz.Bytes(), false},
	} {
		t.Run(route.name, func(t *testing.T) {
			var want [32]byte
			for _, enabled := range []bool{false, true} {
				ma987Mode.Store(enabled)
				start, eligible, applied, calls := ma987Seen.Load(), ma987Eligible.Load(), ma987Applied.Load(), ma987PageCalls.Load()
				l := newAuthLab(t)
				l.put("input", route.bytes)
				m := l.man("input")
				var root *repRoot
				if route.explicit {
					path := filepath.Join(t.TempDir(), "fixture.tar")
					mustOK(t, os.WriteFile(path, route.bytes, 0600))
					f, e := os.Open(path)
					mustOK(t, e)
					root, _, e = l.s.repConstructAt(m, f, nil, 0, false)
					f.Close()
					mustOK(t, e)
				} else {
					root, e = l.s.repConstruct(m)
					mustOK(t, e)
				}
				if !enabled {
					want = root.Rep
				} else if root.Rep != want {
					t.Fatal("nested representation identity changed")
				}
				src := l.s.newRepSource(root.Descs, nil)
				env := &repEnv{Src: src, Limits: repProdLimits}
				var out bytes.Buffer
				n, sum, e := env.reconstruct(root.Rep, &out)
				src.close()
				mustOK(t, e)
				if n != int64(len(route.bytes)) || sum != sha256.Sum256(route.bytes) || !bytes.Equal(out.Bytes(), route.bytes) {
					t.Fatal("nested whole replay changed")
				}
				active := ma987Applied.Load() - applied
				if route.explicit && enabled && active == 0 {
					t.Fatal("known nested file source did not use the guard")
				}
				if !enabled && active != 0 {
					t.Fatal("inactive guard ran")
				}
				t.Logf("MA987 route=%s on=%v seen=%d file=%d windows=%d pages=%d rep=%x sha=%x", route.name, enabled, ma987Seen.Load()-start, ma987Eligible.Load()-eligible, active, ma987PageCalls.Load()-calls, root.Rep, sum)
			}
		})
	}
	ma987Mode.Store(false)
}
