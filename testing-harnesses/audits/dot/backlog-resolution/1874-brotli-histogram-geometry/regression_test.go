package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeBrotliHistogramGeometry1874(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ok(hcBrotliEnsureDict())
	dir := os.Getenv("ZS_DOT_BROTLI1874")
	if dir == "" {
		dir = "/tmp/zs-resume/studies/1874/data"
	}
	b, e := os.ReadFile(filepath.Join(dir, "..", "manifest.json"))
	ok(e)
	var m struct {
		Rows []struct {
			Name, RawSHA, PackedSHA string
			Quality, LgWin, LgBlock int
			Flushes                 []uint64
		}
	}
	ok(json.Unmarshal(b, &m))
	if len(m.Rows) != 5 {
		t.Fatal("fixture inventory")
	}
	for _, f := range m.Rows {
		t.Run(f.Name, func(t *testing.T) {
			body, e := os.ReadFile(filepath.Join(dir, f.Name+".raw"))
			ok(e)
			pack, e := os.ReadFile(filepath.Join(dir, f.Name+".br"))
			ok(e)
			if fmt.Sprintf("%x", sha256.Sum256(body)) != f.RawSHA || fmt.Sprintf("%x", sha256.Sum256(pack)) != f.PackedSHA {
				t.Fatal("fixture bytes")
			}
			params := hcBrotliz3Params{Quality: f.Quality, LgWin: f.LgWin, LgBlock: f.LgBlock, SizeHint: uint32(len(body))}
			encode := func(profile bool) ([]byte, []histGeometry1874) {
				var w bytes.Buffer
				st, e := hcBrotliz3NewStream(params, &w)
				ok(e)
				defer st.Close()
				var g []histGeometry1874
				pos := uint64(0)
				for _, end := range f.Flushes {
					if profile {
						ok(st.profileRun1874(hcBrotliz3OpFlush, body[pos:end], &g))
					} else {
						ok(st.Write(hcBrotliz3OpFlush, body[pos:end]))
					}
					pos = end
				}
				if profile {
					ok(st.profileRun1874(hcBrotliz3OpFinish, body[pos:], &g))
				} else {
					ok(st.Write(hcBrotliz3OpFinish, body[pos:]))
				}
				return w.Bytes(), g
			}
			native, _ := encode(false)
			probe, g := encode(true)
			if !bytes.Equal(native, probe) {
				t.Fatal("profile changed producer bytes")
			}
			decode, trace, e := hcBrotliz3DecodeTrace(native, len(body))
			ok(e)
			if !bytes.Equal(decode, body) {
				t.Fatal("full body")
			}
			actual, _, e := hcBrotliz3DecodeTrace(pack, len(body))
			ok(e)
			if !bytes.Equal(actual, body) {
				t.Fatal("external full body")
			}
			var total, used, largest int64
			for i, x := range g {
				allocated := 4 * int64(x.litAlloc+x.cmdAlloc+x.distAlloc)
				live := 4 * int64(x.litUsed+x.cmdUsed+x.distUsed)
				total += allocated
				used += live
				largest = max(largest, allocated)
				t.Logf("file=%s compressedBlock=%d bytes=%d staticContexts=%d lit=%d/%d cmd=%d/%d dist=%d/%d histBytes=%d usedBytes=%d", f.Name, i, x.bytes, x.nctx, x.litUsed, x.litAlloc, x.cmdUsed, x.cmdAlloc, x.distUsed, x.distAlloc, allocated, live)
			}
			t.Logf("file=%s byteLen=%d traceBlocks=%d compressedAttemptBlocks=%d totalHistBytes=%d usedHistBytes=%d largestBlockHist=%d externalExact=%t nativeSHA=%x", f.Name, len(body), len(trace.Blocks), len(g), total, used, largest, bytes.Equal(native, pack), sha256.Sum256(native))
			for pair := range 3 {
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				p, _ := encode(false)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&z)
				if !bytes.Equal(p, native) {
					t.Fatal("native repeat")
				}
				t.Logf("file=%s pair=%d stockWall=%v stockAlloc=%d totalHistBytes=%d", f.Name, pair, elapsed, z.TotalAlloc-a.TotalAlloc, total)
			}
		})
	}
}
