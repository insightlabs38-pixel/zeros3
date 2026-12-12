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
	"syscall"
	"testing"
	"time"
)

func TestMA1849NativeSizedPackVerify(t *testing.T) {
	g1CDCSpecific(t, "layout")
	raw, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(raw) < 1<<20 {
		t.Fatal("missing source fixture")
	}
	defer func() { ma1844Sized = false }()
	for _, auth := range []bool{false, true} {
		data := df47SmallObjects(400)
		if auth {
			for i := range 400 {
				// Distinct nearby Go-source windows plus stable lane-specific header.
				off := ((i/20)*8221 + (i%20)*43) % (len(raw) - 1800)
				key := fmt.Sprintf("o%03d", i)
				b := append([]byte(fmt.Sprintf("selected Go compiler inputs, sample %03d:\n", i)), raw[off:off+1800]...)
				data[key] = b
			}
		}
		root := t.TempDir()
		first, second := map[string][]byte{}, map[string][]byte{}
		for key, b := range data {
			if key < "o300" {
				first[key] = b
			} else {
				second[key] = b
			}
		}
		s, e := OpenStore(root)
		mustOK(t, e)
		b5PutAll(t, s, first)
		mustOK(t, s.Close())
		b5Repack(t, root, repackOptions{})
		s, e = OpenStore(root)
		mustOK(t, e)
		b5PutAll(t, s, second)
		mustOK(t, s.Close())
		b5Repack(t, root, repackOptions{MinBenefit: archiveMinBenefit})
		contexts := df47Contexts(t, root)
		if len(contexts) < 2 {
			t.Fatal("need two physical contexts", auth, len(contexts))
		}
		for rep := range 3 {
			var expected [32]byte
			var firstRes RepackResult
			for step := range 2 {
				mode := (step + rep) % 2
				t.Run(fmt.Sprintf("derived=%v/rep=%d/mode=%d", auth, rep, mode), func(t *testing.T) {
					cp := t.TempDir()
					mustOK(t, os.CopyFS(cp, os.DirFS(root)))
					ma1844Sized = mode == 1
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					cpuBefore := ma1849ProcessCPU(t)
					start := time.Now()
					out, e := repackStore(cp, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 95, Compress: true, ConsolidateBelow: 8 << 20, ConsolidateMin: 2})
					ns := time.Since(start).Nanoseconds()
					cpu := ma1849ProcessCPU(t) - cpuBefore
					mustOK(t, e)
					runtime.ReadMemStats(&z)
					if out.PresetTransported == 0 || out.PacksDeleted < 2 || out.KeepRefused != 0 {
						t.Fatal("distinct preset coverage fixture not exercised", auth, out.PresetTransported, out.PacksDeleted, out.KeepRefused)
					}
					values := df47Payloads(t, cp, packCodecPreset, packCodecPresetDict)
					names := make([][32]byte, 0, len(values))
					for k := range values {
						names = append(names, k)
					}
					slices.SortFunc(names, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
					digest := sha256.New()
					for _, k := range names {
						digest.Write(k[:])
						digest.Write(values[k])
					}
					sum := [32]byte(digest.Sum(nil))
					if step == 0 {
						expected, firstRes = sum, out
					} else if sum != expected || firstRes.BytesWritten != out.BytesWritten || firstRes.PresetTransported != out.PresetTransported {
						t.Fatal("native output differed")
					}
					store, e := OpenStore(cp)
					mustOK(t, e)
					defer store.Close()
					h, sig := newTestServerAndSignerFor(t, store)
					for _, key := range []string{"o000", "o250", "o399"} {
						uri := "/b/" + key
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), data[key]) {
							t.Fatal("signed object differed", key, w.Code)
						}
					}
					t.Logf("MA1849 row derived=%v rep=%d mode=%d ns=%d cpu_ns=%d alloc=%d mallocs=%d transported=%d written=%d digest=%x", auth, rep, mode, ns, cpu, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.PresetTransported, out.BytesWritten, sum)
				})
			}
		}
	}
}

func ma1849ProcessCPU(t *testing.T) int64 {
	var ru syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &ru))
	return ru.Utime.Nano() + ru.Stime.Nano()
}
