//go:build linux

package main

import (
	"bytes"
	"crypto/md5"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestMA1789UnknownLayoutLifecycle(t *testing.T) {
	defer func() { ma1786Arm = 0 }()
	type lane struct {
		name       string
		n, clients int
		size       func(int) int
	}
	for _, l := range []lane{
		{"small", 64, 4, func(int) int { return 16 << 10 }},
		{"medium", 64, 1, func(int) int { return 384 << 10 }},
		{"mixed", 48, 4, func(i int) int { return []int{32 << 10, 256 << 10, 2 << 20}[i%3] }},
	} {
		var fixtures [][]byte
		for i := range l.n {
			p := make([]byte, l.size(i))
			r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 54})
			n, e := r.Read(p)
			mustOK(t, e)
			if n != len(p) {
				t.Fatal("short fixture")
			}
			fixtures = append(fixtures, p)
		}
		for pair := range 3 {
			for step := range 3 {
				ma1786Arm = [...]int{0, 2, 4}[(pair+step)%3]
				t.Run(fmt.Sprintf("%s/%d/%d", l.name, pair, ma1786Arm), func(t *testing.T) {
					base := t.TempDir()
					s, e := OpenStore(base)
					mustOK(t, e)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					mustOK(t, s.CreateBucket("b"))
					h, sig := newTestServerAndSignerFor(t, s)
					type phys struct {
						total, dirs  int64
						loose, packs int
					}
					state := func() phys {
						var z phys
						mustOK(t, filepath.WalkDir(base, func(p string, d os.DirEntry, e error) error {
							if e != nil {
								return e
							}
							info, e := d.Info()
							if e != nil {
								return e
							}
							alloc := info.Sys().(*syscall.Stat_t).Blocks * 512
							z.total += alloc
							if rel, e := filepath.Rel(filepath.Join(base, "chunks"), p); e == nil && (rel == "." || (len(rel) >= 2 && rel[:2] != "..")) {
								if d.IsDir() {
									z.dirs += alloc
								} else {
									z.loose++
								}
							} else if !d.IsDir() && filepath.Dir(p) == filepath.Join(base, "packs") {
								z.packs++
							}
							return nil
						}))
						return z
					}
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					start := time.Now()
					var wg sync.WaitGroup
					errc := make(chan error, l.clients)
					for client := range l.clients {
						wg.Go(func() {
							for i := client; i < l.n; i += l.clients {
								p := fixtures[i]
								uri := fmt.Sprintf("/b/obj-%04d", i)
								q := httptest.NewRequest(http.MethodPut, uri, bytes.NewReader(p))
								q.ContentLength = -1
								if l.name == "mixed" || l.name == "medium" {
									q.Body = io.NopCloser(ma1789Fragment{q.Body})
								}
								signTestRequest(t, q, sig, uri, "", p, time.Now(), nil)
								w := httptest.NewRecorder()
								h.ServeHTTP(w, q)
								if w.Code != 200 || w.Header().Get("ETag") != fmt.Sprintf("\"%x\"", md5.Sum(p)) {
									errc <- fmt.Errorf("normal PUT changed status/body/ETag: %d %s", w.Code, w.Body.String())
									return
								}
							}
						})
					}
					wg.Wait()
					close(errc)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					for e := range errc {
						t.Fatal(e)
					}
					initial := state()
					for i := range l.n {
						if i%8 != 0 {
							mustOK(t, s.DeleteObject("b", fmt.Sprintf("obj-%04d", i)))
						}
					}
					zero := 0
					pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
					mustOK(t, e)
					mustOK(t, s.ApplyHistoryPrune(&pp))
					_, e = s.gcOffline(true)
					mustOK(t, e)
					final := state()
					mustOK(t, s.Close())
					s, e = OpenStore(base)
					mustOK(t, e)
					h, sig = newTestServerAndSignerFor(t, s)
					for i := 0; i < l.n; i += 8 {
						uri := fmt.Sprintf("/b/obj-%04d", i)
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						q.Header.Set("Range", "bytes=0-4095")
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), fixtures[i][:4096]) {
							t.Fatal("reopened bytes changed", i, w.Code)
						}
					}
					t.Logf("MA1789 row lane=%s pair=%d arm=%d ns=%d alloc=%d mallocs=%d initial=%d initial_dir=%d initial_loose=%d initial_packs=%d final=%d final_dir=%d final_loose=%d final_packs=%d", l.name, pair, ma1786Arm, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, initial.total, initial.dirs, initial.loose, initial.packs, final.total, final.dirs, final.loose, final.packs)
				})
			}
		}
	}
}

type ma1789Fragment struct{ io.Reader }

func (r ma1789Fragment) Read(p []byte) (int, error) { return r.Reader.Read(p[:min(4096, len(p))]) }
