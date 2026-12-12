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

func ma2136CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2136SignedMixedRefreshFrequency(t *testing.T) {
	defer ma2131Mode.Store(0)
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "zstd-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("release corpus")
	}
	bodies := lr651Tar(t, paths[2])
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
	for _, prefix := range []int{420} {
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
			ma2136Observer.Store(rd)
			defer ma2136Observer.Store(nil)
			old, e := rd.authLoad(sum)
			if e != nil || old == nil || old.Gen != rec.Gen {
				t.Fatal("earlier authoritative generation", e)
			}
			before := rd.auth.ag.groups[rd.auth.ag.last]
			if before.sealed {
				t.Fatal("test expects one active group")
			}
			t.Logf("MA2136 initial group bytes=%d", before.size)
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
			for rep := 0; rep < 7; rep++ {
				for lane := 0; lane < 3; lane++ {
					every := []int{0, 100, 10}[(rep+lane)%3]
					for arm := 0; arm < 2; arm++ {
						mode := int32(3 * ((rep + arm) % 2))
						ma2131Mode.Store(mode)
						var elapsed, cpu, alloc int64
						initialReads, initialTail := rd.auth.rangeReads.Load(), ma2136TailReads.Load()
						var intended int64
						for k := 0; k < 200; k++ {
							if every > 0 && (k+1)%every == 0 {
								appendOne()
								intended++
							}
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start, cpu0 := time.Now(), ma2136CPU(t)
							mustRead()
							elapsed += time.Since(start).Nanoseconds()
							cpu += ma2136CPU(t) - cpu0
							runtime.ReadMemStats(&b)
							alloc += int64(b.TotalAlloc - a.TotalAlloc)
						}
						if got := rd.auth.rangeReads.Load() - initialReads; got != 200 {
							t.Fatal("native auth response missing", got)
						}
						if got := ma2136TailReads.Load() - initialTail; got != intended {
							t.Fatal("active tail refresh frequency changed", got, intended)
						}
						t.Logf("MA2136 row every=%d dirty_reads=%d rep=%d mode=%d signed=200 alloc=%d cpu=%d wall=%d", every, intended, rep, mode, alloc, cpu, elapsed)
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
