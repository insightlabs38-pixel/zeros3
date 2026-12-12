//go:build linux

package main

import (
	"bytes"
	"crypto/md5"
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

func TestMA1787SharedPackExpiry(t *testing.T) {
	defer func() { ma1786Arm = 0 }()
	type lane struct {
		name   string
		prefix int
		last   bool
		cap    bool
	}
	for _, l := range []lane{
		{"distinct", 0, false, false},
		{"shared-75-owner-kept", 288 << 10, false, false},
		{"shared-75-owner-expired", 288 << 10, true, false},
		{"shared-90-owner-expired", 352 << 10, true, false},
		{"pack-count-cap", 0, false, true},
	} {
		parts := make([][]byte, 32)
		common := make([]byte, l.prefix)
		rng := rand.NewChaCha8([32]byte{62, 19})
		_, e := rng.Read(common)
		mustOK(t, e)
		for i := range parts {
			p := make([]byte, 384<<10)
			copy(p, common)
			rng := rand.NewChaCha8([32]byte{byte(i), 71})
			_, e := rng.Read(p[l.prefix:])
			mustOK(t, e)
			parts[i] = p
		}
		for pair := range 2 {
			for step := range 2 {
				ma1786Arm = 2 * ((pair + step) % 2)
				t.Run(fmt.Sprintf("%s/%d/%d", l.name, pair, ma1786Arm), func(t *testing.T) {
					old := mediumPackMaxPacks
					if l.cap {
						mediumPackMaxPacks = 0
					}
					defer func() { mediumPackMaxPacks = old }()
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
					type fp struct {
						total, dirs int64
						loose       int
					}
					state := func() fp {
						var z fp
						mustOK(t, filepath.WalkDir(base, func(p string, d os.DirEntry, e error) error {
							if e != nil {
								return e
							}
							info, e := d.Info()
							if e != nil {
								return e
							}
							size := info.Sys().(*syscall.Stat_t).Blocks * 512
							z.total += size
							if rel, e := filepath.Rel(filepath.Join(base, "chunks"), p); e == nil && (rel == "." || (len(rel) >= 2 && rel[:2] != "..")) {
								if d.IsDir() {
									z.dirs += size
								} else {
									z.loose++
								}
							}
							return nil
						}))
						return z
					}
					start := time.Now()
					for i, p := range parts {
						uri := fmt.Sprintf("/b/obj-%04d", i)
						q := httptest.NewRequest(http.MethodPut, uri, bytes.NewReader(p))
						q.ContentLength = -1
						signTestRequest(t, q, sig, uri, "", p, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 200 || w.Header().Get("ETag") != fmt.Sprintf("\"%x\"", md5.Sum(p)) {
							t.Fatal("bad normal put", w.Code, w.Body.String())
						}
					}
					putNS := time.Since(start).Nanoseconds()
					ini := state()
					packs0 := len(s.packSnap().packs)
					survives := func(i int) bool {
						if l.last {
							return i%8 == 7
						}
						return i%8 == 0
					}
					for i := range parts {
						if !survives(i) {
							mustOK(t, s.DeleteObject("b", fmt.Sprintf("obj-%04d", i)))
						}
					}
					zero := 0
					pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
					mustOK(t, e)
					mustOK(t, s.ApplyHistoryPrune(&pp))
					_, e = s.gcOffline(true)
					mustOK(t, e)
					post := state()
					packs1 := len(s.packSnap().packs)
					rr, e := s.reachabilityScan(false, nil)
					mustOK(t, e)
					if !rr.OK() || rr.CurrentRootCount != 4 {
						t.Fatal("unexpected live set")
					}
					out, e := s.repack(&rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 90, Compress: false, Layout: layoutLocality})
					mustOK(t, e)
					final := state()
					packs2 := len(s.packSnap().packs)
					mustOK(t, s.Close())
					s, e = OpenStore(base)
					mustOK(t, e)
					h, sig = newTestServerAndSignerFor(t, s)
					for i, p := range parts {
						if !survives(i) {
							continue
						}
						uri := fmt.Sprintf("/b/obj-%04d", i)
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), p) {
							t.Fatal("whole read differs", w.Code)
						}
					}
					t.Logf("MA1787 row lane=%s pair=%d arm=%d put_ns=%d initial=%d init_loose=%d init_packs=%d post_gc=%d post_dirs=%d post_loose=%d post_packs=%d post_repack=%d repack_packs=%d rewritten=%d", l.name, pair, ma1786Arm, putNS, ini.total, ini.loose, packs0, post.total, post.dirs, post.loose, packs1, final.total, packs2, out.BytesWritten)
				})
			}
		}
	}
}
