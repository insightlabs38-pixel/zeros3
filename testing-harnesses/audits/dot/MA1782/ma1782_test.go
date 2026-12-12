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

func TestMA1782NativeLayoutCohorts(t *testing.T) {
	type lane struct {
		name                string
		count, size         int
		unknown, forceLoose bool
	}
	for _, l := range []lane{
		{"default-small", 512, 16 << 10, false, false},
		{"default-medium", 64, 384 << 10, false, false},
		{"default-unknown-medium", 64, 384 << 10, true, false},
		{"forced-loose-small", 512, 16 << 10, false, true},
	} {
		for repeat := range 2 {
			t.Run(fmt.Sprintf("%s/%d", l.name, repeat), func(t *testing.T) {
				prev := smallObjectSegments
				if l.forceLoose {
					smallObjectSegments = false
					df56Writer(t, false)
				}
				defer func() { smallObjectSegments = prev }()
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				defer func() { mustOK(t, s.Close()) }()
				mustOK(t, s.CreateBucket("b"))
				newBody := func(i int) []byte {
					p := make([]byte, l.size)
					r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 21})
					n, e := r.Read(p)
					mustOK(t, e)
					if n != len(p) {
						t.Fatal("short fixture generator")
					}
					return p
				}
				take := func(phase string) {
					chunks := filepath.Join(root, "chunks")
					var dirs, files int
					var dirBytes, chunkBytes int64
					mustOK(t, filepath.WalkDir(chunks, func(p string, entry os.DirEntry, e error) error {
						if e != nil {
							return e
						}
						info, e := entry.Info()
						if e != nil {
							return e
						}
						blocks := info.Sys().(*syscall.Stat_t).Blocks * 512
						if entry.IsDir() {
							dirs++
							dirBytes += blocks
						} else {
							files++
							chunkBytes += blocks
						}
						return nil
					}))
					var total int64
					mustOK(t, filepath.WalkDir(root, func(p string, entry os.DirEntry, e error) error {
						if e != nil {
							return e
						}
						info, e := entry.Info()
						if e != nil {
							return e
						}
						total += info.Sys().(*syscall.Stat_t).Blocks * 512
						return nil
					}))
					t.Logf("MA1782 row lane=%s phase=%s repeat=%d dirs=%d loose=%d dirs_bytes=%d loose_bytes=%d total=%d", l.name, phase, repeat, dirs, files, dirBytes, chunkBytes, total)
				}
				h, sig := newTestServerAndSignerFor(t, s)
				for i := range l.count {
					uri := fmt.Sprintf("/b/o%05d", i)
					p := newBody(i)
					q := httptest.NewRequest(http.MethodPut, uri, bytes.NewReader(p))
					if l.unknown {
						q.ContentLength = -1
					}
					signTestRequest(t, q, sig, uri, "", p, time.Now(), nil)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != 200 {
						t.Fatalf("normal put %s %d %s", l.name, w.Code, w.Body.String())
					}
				}
				take("ingested")
				for i := 1; i < l.count; i++ {
					if i%8 != 0 {
						mustOK(t, s.DeleteObject("b", fmt.Sprintf("o%05d", i)))
					}
				}
				keep := 0
				plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
				mustOK(t, e)
				mustOK(t, s.ApplyHistoryPrune(&plan))
				_, e = s.gcOffline(true)
				mustOK(t, e)
				take("pruned")
				mustOK(t, s.Close())
				s, e = OpenStore(root)
				mustOK(t, e)
				h, sig = newTestServerAndSignerFor(t, s)
				for i := 0; i < l.count; i += 8 {
					uri := fmt.Sprintf("/b/o%05d", i)
					q := httptest.NewRequest(http.MethodGet, uri, nil)
					q.Header.Set("Range", "bytes=0-4095")
					signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), newBody(i)[:4096]) {
						t.Fatal("wrong reopened payload", l.name, i, w.Code)
					}
				}
			})
		}
	}
}
