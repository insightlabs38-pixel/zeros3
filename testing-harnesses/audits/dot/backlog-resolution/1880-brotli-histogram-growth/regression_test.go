package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeBrotliHistogramGrowth1880(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ok(hcBrotliEnsureDict())
	// Exact adversarially diverse but ordinary offline symbol distributions,
	// grow through many actual block types and retain the final work row.
	for _, nctx := range []int{1, 3, 13} {
		var oldSplit, newSplit hcBrotliz3_blockSplit
		n := 512 * 300
		a := stockNewSplitter1880(256, nctx, 512, 400, n, &oldSplit)
		b := hcBrotliz3_newSplitter(256, nctx, 512, 400, n, &newSplit)
		for i := 0; i < n; i++ {
			symbol := (i / 512) % 256
			c := i % nctx
			a.add(symbol, c)
			b.add(symbol, c)
		}
		a.finish(true)
		b.finish(true)
		if !reflect.DeepEqual(oldSplit, newSplit) || a.nHist != b.nHist || !reflect.DeepEqual(a.hist[:a.nHist*256], b.hist[:b.nHist*256]) {
			t.Fatal("exact splitter growth", nctx)
		}
		t.Logf("dense controlled contexts=%d types=%d stockHist=%d candidateHist=%d used=%d", nctx, newSplit.numTypes, len(a.hist), len(b.hist), b.nHist*256)
	}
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
	usage := func() int64 {
		var r syscall.Rusage
		ok(syscall.Getrusage(syscall.RUSAGE_SELF, &r))
		return r.Utime.Nano() + r.Stime.Nano()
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
			encode := func(profile, stock bool) ([]byte, []histGeometry1880) {
				var w bytes.Buffer
				st, e := hcBrotliz3NewStream(params, &w)
				ok(e)
				defer st.Close()
				var g []histGeometry1880
				pos := uint64(0)
				for _, end := range f.Flushes {
					if profile {
						ok(st.profileRun1880(hcBrotliz3OpFlush, body[pos:end], &g, stock))
					} else {
						ok(st.Write(hcBrotliz3OpFlush, body[pos:end]))
					}
					pos = end
				}
				if profile {
					ok(st.profileRun1880(hcBrotliz3OpFinish, body[pos:], &g, stock))
				} else {
					ok(st.Write(hcBrotliz3OpFinish, body[pos:]))
				}
				return w.Bytes(), g
			}
			native, _ := encode(false, false)
			old, a := encode(true, true)
			newp, z := encode(true, false)
			if !bytes.Equal(native, old) || !bytes.Equal(native, newp) || !bytes.Equal(native, pack) {
				t.Fatal("exact external/native output")
			}
			decoded, _, e := hcBrotliz3DecodeTrace(native, len(body))
			ok(e)
			if !bytes.Equal(decoded, body) {
				t.Fatal("whole body exact")
			}
			if len(a) != len(z) {
				t.Fatal("split block count")
			}
			var oldHist, newHist, used int64
			for i, x := range a {
				y := z[i]
				if x.bytes != y.bytes || x.nctx != y.nctx || x.litUsed != y.litUsed || x.cmdUsed != y.cmdUsed || x.distUsed != y.distUsed {
					t.Fatal("native histogram decisions")
				}
				oldHist += 4 * int64(x.litAlloc+x.cmdAlloc+x.distAlloc)
				newHist += 4 * int64(y.litAlloc+y.cmdAlloc+y.distAlloc)
				used += 4 * int64(y.litUsed+y.cmdUsed+y.distUsed)
			}
			t.Logf("fixture=%s blocks=%d finalBlockHistBytes=%d/%d used=%d wireSHA=%x", f.Name, len(a), oldHist, newHist, used, sha256.Sum256(native))
			for pair := range 3 {
				for arm := range 2 {
					stock := (pair+arm)%2 == 0
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					cpu := usage()
					start := time.Now()
					p, _ := encode(true, stock)
					elapsed := time.Since(start)
					c := usage() - cpu
					runtime.ReadMemStats(&m1)
					if !bytes.Equal(p, native) {
						t.Fatal("panel exact")
					}
					t.Logf("fixture=%s stock=%t pair=%d wall=%v cpu=%d alloc=%d", f.Name, stock, pair, elapsed, c, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		})
	}
}
