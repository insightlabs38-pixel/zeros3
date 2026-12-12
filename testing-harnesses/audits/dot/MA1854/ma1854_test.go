//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma1854CoverNanos, ma1854CoverCalls, ma1854ExtraDigest atomic.Int64

func TestMA1854ColdContextCoverage(t *testing.T) {
	g1CDCSpecific(t, "layout")
	raw, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(raw) < 1<<20 {
		t.Fatal("missing source fixture")
	}
	defer func() { ma1836CoverMode = 0; ma1854Mode = 0 }()
	for _, auth := range []bool{false, true} {
		t.Run(fmt.Sprint("derived=", auth), func(t *testing.T) {
			data := df33SmallObjects(400)
			if auth {
				for i, k := range slices.Sorted(func(y func(string) bool) {
					for k := range data {
						if !y(k) {
							return
						}
					}
				}) {
					off := (i/40)*4591 + (i%40)*135
					// Shared source regions vary across nearby versions; each key has
					// exact, distinct bytes even when the stable source regions overlap.
					data[k] = append([]byte(fmt.Sprintf("Go SSA input %03d\n", i)), raw[off:off+3000]...)
				}
			}
			data = df47Covered(data, false)
			root := df23Native(t, data)
			df47Shrink(t, root, data, func(k string) bool { return df46Gone(k, false) })
			keys := slices.Sorted(func(y func(string) bool) {
				for k := range data {
					if !y(k) {
						return
					}
				}
			})
			for rep := range 3 {
				var expected [32]byte
				var first RepackResult
				for step := range 3 {
					mode := (step + rep) % 3
					t.Run(fmt.Sprintf("rep=%d/mode=%d", rep, mode), func(t *testing.T) {
						cp := t.TempDir()
						mustOK(t, os.CopyFS(cp, os.DirFS(root)))
						ma1836CoverMode = 3
						ma1854Mode = mode
						df33ResetDicts()
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						cv0, cc0 := ma1854CoverNanos.Load(), ma1854CoverCalls.Load()
						cpuBefore := ma1854ProcessCPU(t)
						start := time.Now()
						out, e := repackStore(cp, repackOptions{Tier: "cold", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true})
						ns := time.Since(start).Nanoseconds()
						cpu := ma1854ProcessCPU(t) - cpuBefore
						mustOK(t, e)
						runtime.ReadMemStats(&z)
						cv, cc := ma1854CoverNanos.Load()-cv0, ma1854CoverCalls.Load()-cc0
						if cc == 0 || out.PacksDeleted < 1 || !auth && (out.DictsKept < 1 || out.RecordsTransported < 1) {
							t.Fatal("no cold verification path", auth, cc, out.DictsKept, out.RecordsTransported)
						}
						s, e := OpenStore(cp)
						mustOK(t, e)
						defer s.Close()
						values, dicts := df46ColdRecords(t, s)
						names := make([][32]byte, 0, len(values))
						for k := range values {
							names = append(names, k)
						}
						slices.SortFunc(names, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
						h := sha256.New()
						for _, k := range names {
							h.Write(k[:])
							h.Write(values[k][:])
						}
						sum := [32]byte(h.Sum(nil))
						if step == 0 {
							expected, first = sum, out
						} else if sum != expected || first.BytesWritten != out.BytesWritten || first.RecordsTransported != out.RecordsTransported || first.DictsKept != out.DictsKept {
							t.Fatal("native output differed")
						}
						hh, sig := newTestServerAndSignerFor(t, s)
						for _, key := range []string{keys[0], keys[len(keys)/2], keys[len(keys)-1]} {
							uri := "/b/" + key
							q := httptest.NewRequest(http.MethodGet, uri, nil)
							signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
							w := httptest.NewRecorder()
							hh.ServeHTTP(w, q)
							if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), data[key]) {
								t.Fatal("signed cold read differed", key, w.Code)
							}
						}
						t.Logf("MA1854 row derived=%v rep=%d mode=%d ns=%d cpu_ns=%d alloc=%d mallocs=%d cover_ns=%d cover_calls=%d kept=%d transported=%d written=%d dicts=%d digest=%x", auth, rep, mode, ns, cpu, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, cv, cc, out.DictsKept, out.RecordsTransported, out.BytesWritten, len(dicts), sum)
					})
				}
			}
		})
	}
}

func ma1854ProcessCPU(t *testing.T) int64 {
	var ru syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &ru))
	return ru.Utime.Nano() + ru.Stime.Nano()
}
