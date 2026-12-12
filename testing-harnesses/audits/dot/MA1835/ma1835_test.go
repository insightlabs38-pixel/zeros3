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
	"testing"
	"time"
)

var ma1835Decoded, ma1835Scratch atomic.Int64

func TestMA1835PlainCarryDecodeMemory(t *testing.T) {
	g1CDCSpecific(t, "layout")
	raw, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(raw) < 1<<20 {
		t.Fatal("missing source fixture")
	}
	defer func() { ma1835Reuse = false }()
	for _, auth := range []bool{false, true} {
		for rep := range 3 {
			var expected [32]byte
			var first RepackResult
			for j := range 2 {
				arm := (j + rep) % 2
				t.Run(fmt.Sprintf("derived=%v/rep=%d/arm=%d", auth, rep, arm), func(t *testing.T) {
					objs := df47TextObjects(96)
					if auth {
						for i := range 96 {
							off := i * 98171 % (len(raw) - (96 << 10))
							name := fmt.Sprintf("t%03d", i)
							objs[name] = bytes.Clone(raw[off : off+(96<<10)])
						}
					}
					ma1835Reuse = false
					dir := df47Warm(t, objs)
					before := df47Payloads(t, dir, packCodecDeflate)
					if len(before) < 32 {
						t.Fatal("too few native deflate records", len(before))
					}
					df47Shrink(t, dir, objs, func(k string) bool { return k[len(k)-1] == '3' || k[len(k)-1] == '7' })
					ma1835Reuse = arm == 1
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					oldD, oldS := ma1835Decoded.Load(), ma1835Scratch.Load()
					start := time.Now()
					out, e := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true})
					ns := time.Since(start).Nanoseconds()
					mustOK(t, e)
					runtime.ReadMemStats(&z)
					dec, scratch := ma1835Decoded.Load()-oldD, ma1835Scratch.Load()-oldS
					if out.PlainTransported < 32 || arm == 1 && dec < 1<<20 || arm == 0 && (dec != 0 || scratch != 0) {
						t.Fatal("carry fixture not exercised", out.PlainTransported, dec, scratch)
					}
					after := df47Payloads(t, dir, packCodecDeflate)
					sums := make([][32]byte, 0, len(after))
					for sum, b := range after {
						if !bytes.Equal(b, before[sum]) {
							t.Fatal("transport recoded a surviving record")
						}
						sums = append(sums, sum)
					}
					slices.SortFunc(sums, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
					h := sha256.New()
					for _, sum := range sums {
						h.Write(sum[:])
						h.Write(after[sum])
					}
					digest := [32]byte(h.Sum(nil))
					if j == 0 {
						expected, first = digest, out
					} else if digest != expected || first.BytesWritten != out.BytesWritten || first.PlainTransported != out.PlainTransported || first.PacksDeleted != out.PacksDeleted {
						t.Fatal("arms differ")
					}
					s, e := OpenStore(dir)
					mustOK(t, e)
					defer s.Close()
					handler, sig := newTestServerAndSignerFor(t, s)
					for _, key := range []string{"t000", "t040", "t092"} {
						uri := "/b/" + key
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						q.Header.Set("Range", "bytes=4096-8191")
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						handler.ServeHTTP(w, q)
						if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), objs[key][4096:8192]) {
							t.Fatal("exact signed range differed", key, w.Code)
						}
					}
					t.Logf("MA1835 row derived=%v pair=%d arm=%d ns=%d alloc=%d mallocs=%d decoded=%d scratch=%d transported=%d written=%d digest=%x", auth, rep, arm, ns, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, dec, scratch, out.PlainTransported, out.BytesWritten, digest)
				})
			}
		}
	}
}
