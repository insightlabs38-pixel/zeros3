//go:build linux

package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestMA1784ArchiveSmallPackLeafCredit(t *testing.T) {
	df56Writer(t, false)
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old; ma1784Credit = false }()
	type lane struct {
		name               string
		n, keep, period    int
		weight             float64
		compressible, busy bool
	}
	for _, l := range []lane{
		{"all-cold-raw", 6, 6, 1, 0, false, false},
		{"expired-cold-raw", 56, 7, 8, 0, false, false},
		{"expensive-migration", 56, 7, 8, 0.35, false, false},
		{"compressible-control", 6, 6, 1, 0, true, false},
		{"nonempty-leaf-control", 6, 6, 1, 0, false, true},
	} {
		for pair := range 2 {
			for step := range 2 {
				ma1784Credit = (pair+step)%2 != 0
				t.Run(fmt.Sprintf("%s/%d/%t", l.name, pair, ma1784Credit), func(t *testing.T) {
					base := t.TempDir()
					s, e := OpenStore(base)
					mustOK(t, e)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					mustOK(t, s.CreateBucket("b"))
					data := func(i int) []byte {
						n := 16 << 10
						if l.compressible {
							n = 1024
						}
						p := make([]byte, n)
						r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 89})
						wrote, e := r.Read(p)
						mustOK(t, e)
						if wrote != len(p) {
							t.Fatal("short fixture")
						}
						if l.compressible {
							return bytes.Repeat(p, 16)
						}
						return p
					}
					for i := range l.n {
						_, e := s.PutObject("b", fmt.Sprintf("obj-%04d", i), data(i), "application/octet-stream", nil)
						mustOK(t, e)
					}
					if l.period > 1 {
						for i := range l.n {
							if i%l.period != 0 {
								mustOK(t, s.DeleteObject("b", fmt.Sprintf("obj-%04d", i)))
							}
						}
						zero := 0
						pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
						mustOK(t, e)
						mustOK(t, s.ApplyHistoryPrune(&pp))
						_, e = s.gcOffline(true)
						mustOK(t, e)
					}
					if l.busy {
						// Legitimate unrelated content in canonical directories is deliberately
						// not an optimization input. Each marker keeps its directory nonempty.
						var dirs []string
						mustOK(t, filepath.WalkDir(filepath.Join(base, "chunks"), func(p string, d os.DirEntry, e error) error {
							if e != nil {
								return e
							}
							if !d.IsDir() {
								dirs = append(dirs, filepath.Dir(p))
							}
							return nil
						}))
						if len(dirs) != l.keep {
							t.Fatal("wrong occupied leaves")
						}
						for _, p := range dirs {
							mustOK(t, os.Mkdir(filepath.Join(p, "untouched"), 0700))
						}
					}
					blockSum := func() int64 {
						var total int64
						mustOK(t, filepath.WalkDir(base, func(p string, d os.DirEntry, e error) error {
							if e != nil {
								return e
							}
							info, e := d.Info()
							if e != nil {
								return e
							}
							total += info.Sys().(*syscall.Stat_t).Blocks * 512
							return nil
						}))
						return total
					}
					before := blockSum()
					r, e := s.reachabilityScan(false, nil)
					mustOK(t, e)
					if !r.OK() || r.CurrentRootCount != l.keep {
						t.Fatal("wrong live inputs")
					}
					opts := defaultCompactOptions()
					opts.TargetBytes = 1 << 20
					opts.MinBytes = opts.TargetBytes / packMinFraction
					opts.PackSmall = true
					opts.MigrationWeight = l.weight
					start := time.Now()
					result, e := s.compactLive(r.liveSet(), opts)
					mustOK(t, e)
					ns := time.Since(start).Nanoseconds()
					after := blockSum()
					mustOK(t, s.Close())
					s, e = OpenStore(base)
					mustOK(t, e)
					h, sig := newTestServerAndSignerFor(t, s)
					for i := 0; i < l.n; i += l.period {
						uri := fmt.Sprintf("/b/obj-%04d", i)
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						q.Header.Set("Range", "bytes=12288-16383")
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), data(i)[12288:]) {
							t.Fatal("post price read differed", w.Code)
						}
					}
					t.Logf("MA1784 row lane=%s pair=%d credit=%t before=%d after=%d pack_bytes=%d packed=%d deferred=%d ns=%d", l.name, pair, ma1784Credit, before, after, result.PackBytes, result.ChunksPacked, result.DeferredChunks, ns)
				})
			}
		}
	}
}
