//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2134CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2134SignedAppendRefreshCosts(t *testing.T) {
	defer ma2131Mode.Store(0)
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("release corpus")
	}
	bodies := lr651Tar(t, paths[3])
	var names []string
	for k, b := range bodies {
		if len(b) >= 16<<10 {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("pinned real source")
	}
	body := bodies[names[0]][:16<<10]
	for _, prefix := range []int{8, 420} {
		t.Run(fmt.Sprint(prefix), func(t *testing.T) {
			ma2131Mode.Store(0)
			l := newAuthLab(t)
			l.put("target", body)
			mustOK(t, l.s.ensureFeature(agFeature))
			sum := sha256.Sum256(body)
			var pieces []authPiece
			for i := 0; i < len(body); i += 512 {
				b := body[i : i+512]
				sha, e := l.s.casWrite(b)
				if e != nil {
					t.Fatal(e)
				}
				pieces = append(pieces, authPiece{sha, int64(len(b))})
			}
			rec := &authRecord{SHA: sum, Size: int64(len(body)), Form: authFormPin, Pieces: pieces}
			appendOne := func() {
				rec.Gen++
				if e := l.s.authPublish(rec); e != nil {
					t.Fatal("valid durable generation", rec.Gen, e)
				}
			}
			for range prefix {
				appendOne()
			}
			rd, e := OpenStoreShared(l.dir)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			old, e := rd.authLoad(sum)
			if e != nil || old == nil || old.Gen != rec.Gen {
				t.Fatal("earlier authoritative generation", e)
			}
			before := rd.auth.ag.groups[rd.auth.ag.last]
			if before.sealed {
				t.Fatal("test expects one active group")
			}
			var minSize = before.size
			service, sig := newTestServerAndSignerFor(t, rd)
			srv := httptest.NewServer(service)
			defer srv.Close()
			mustRead := func() {
				rsp := doSignedRequest(t, srv.Client(), srv.URL, sig, http.MethodGet, "/b/target", nil, map[string]string{"Range": "bytes=19-4114"})
				b, e := io.ReadAll(rsp.Body)
				rsp.Body.Close()
				if e != nil || rsp.StatusCode != http.StatusPartialContent || !bytes.Equal(b, body[19:4115]) {
					t.Fatal("exact signed source read", e)
				}
			}
			mustRead()
			for _, change := range []bool{false, true} {
				for rep := 0; rep < 7; rep++ {
					for arm := 0; arm < 2; arm++ {
						mode := int32(3 * ((rep + arm) % 2))
						ma2131Mode.Store(mode)
						var elapsed, cpu, alloc int64
						before := rd.auth.rangeReads.Load()
						for range 12 {
							if change {
								appendOne()
							}
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start, cpu0 := time.Now(), ma2134CPU(t)
							mustRead()
							elapsed += time.Since(start).Nanoseconds()
							cpu += ma2134CPU(t) - cpu0
							runtime.ReadMemStats(&b)
							alloc += int64(b.TotalAlloc - a.TotalAlloc)
							if change {
								g := rd.auth.ag.groups[rd.auth.ag.last]
								if g == nil || g.end != l.s.auth.ag.groups[l.s.auth.ag.last].end {
									t.Fatal("signed read did not cover the durable append")
								}
							}
						}
						if got := rd.auth.rangeReads.Load() - before; got != 12 {
							t.Fatal("native authority response missing", got)
						}
						t.Logf("MA2134 row prefix=%d start_group=%d dirty=%v rep=%d mode=%d signed=12 alloc=%d cpu=%d wall=%d", prefix, minSize, change, rep, mode, alloc, cpu, elapsed)
					}
				}
			}
			v, e := rd.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("exact reopened group", v, e)
			}
		})
	}
}
