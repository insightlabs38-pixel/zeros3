package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma908Mode atomic.Int64
var ma908Cold atomic.Bool
var ma908Scans, ma908Indexes atomic.Int64

func ma908CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA908NativeCAR(t *testing.T) {
	for _, f := range []struct {
		name                   string
		refs, block, pad, kind int
	}{
		{"derived-narrow", 383, 320, 0, 2},
		{"derived-wide-padded", 16384, 72, 513, 2},
		{"no-index", 407, 320, 0, 1},
		{"carv1", 419, 320, 0, 0},
	} {
		t.Run(f.name, func(t *testing.T) {
			blocks := repTestBlocks(f.refs, f.block, int64(f.refs))
			data1 := repTestCAR(blocks)
			data := data1
			bodyStart, bodyEnd, idxStart := 0, len(data1), 0
			if f.kind > 0 {
				original := repTestCARv2(data1, blocks)
				var index []byte
				if f.kind == 2 {
					j := int(binary.LittleEndian.Uint64(original[carV2PragmaLen+32:]))
					index = original[j:]
				}
				h := carDeriveHeader(make([]byte, 16), f.pad, int64(len(data1)), f.pad, f.kind == 2)
				data = append(append([]byte(nil), carV2Pragma...), h[:]...)
				data = append(data, make([]byte, f.pad)...)
				bodyStart = len(data)
				data = append(data, data1...)
				bodyEnd = len(data)
				data = append(data, make([]byte, f.pad)...)
				idxStart = len(data)
				data = append(data, index...)
			}
			l := newAuthLab(t)
			l.put("sample.car", data)
			root, _, e := l.s.repConstructAt(l.man("sample.car"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != repKindCAR {
				t.Fatal("not native CAR")
			}
			p, e := carOf(call)
			mustOK(t, e)
			if len(p.refs) != f.refs || p.v2 != (f.kind > 0) || (p.indexMode == carIndexDerived) != (f.kind == 2) || len(p.hdrExact) != 0 {
				t.Fatalf("unexpected recipe refs=%d v2=%v index=%d hdrExact=%d", len(p.refs), p.v2, p.indexMode, len(p.hdrExact))
			}
			src.close()
			d := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			cr := Credentials{AccessKeyID: "MA908_LOCAL", SecretAccessKey: "local-test-key-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			type lane struct {
				name      string
				lo, width int
				index     bool
			}
			lanes := []lane{{"head", 0, 30, false}, {"early", bodyStart + 115, 4096, false}, {"late", bodyEnd - 4096, 4096, false}}
			if f.pad > 0 {
				lanes = append(lanes, lane{"padding", bodyEnd + 9, 128, false})
			}
			if f.kind == 2 {
				lanes = append(lanes, lane{"index", idxStart + 9, 1024, true}, lane{"cross", bodyEnd - 17, idxStart - bodyEnd + 256, true})
			}
			for _, ln := range lanes {
				for _, cold := range []bool{false, true} {
					if cold && (ln.name == "late" || f.kind != 2) {
						continue
					}
					lo, n := ln.lo, ln.width
					end := lo + n - 1
					head := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, end)}
					content := fmt.Sprintf("bytes %d-%d/%d", lo, end, len(data))
					read := func() {
						res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.car", nil, head)
						b, e := io.ReadAll(res.Body)
						res.Body.Close()
						mustOK(t, e)
						if res.StatusCode != 206 || res.ContentLength != int64(n) || res.Header.Get("Content-Range") != content || !bytes.Equal(b, data[lo:lo+n]) {
							t.Fatalf("wrong bytes lane=%s status=%d", ln.name, res.StatusCode)
						}
					}
					for rep := range 5 {
						for j := range 4 {
							arm := (rep + j) % 4
							ma908Mode.Store(int64(arm))
							ma908Cold.Store(cold)
							read()
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							ix, sc, nr := ma908Indexes.Load(), ma908Scans.Load(), l.s.rep.rangeReads.Load()
							const requests = 8
							w0, c0 := time.Now(), ma908CPU()
							for range requests {
								read()
							}
							wall, cpu := time.Since(w0).Microseconds(), ma908CPU()-c0
							runtime.ReadMemStats(&b)
							ix = ma908Indexes.Load() - ix
							sc = ma908Scans.Load() - sc
							want := int64(0)
							if cold && f.kind == 2 {
								want = requests
							}
							expectedScan := int64(0)
							if f.kind > 0 && arm&2 == 0 {
								expectedScan = requests
							}
							if got := l.s.rep.rangeReads.Load() - nr; got != requests || ix != want || sc != expectedScan {
								t.Fatalf("route=%d ix=%d/%d scans=%d/%d lane=%s cold=%v arm=%d", got, ix, want, sc, expectedScan, ln.name, cold, arm)
							}
							t.Logf("MA908 fixture=%s lane=%s cold=%v round=%d arm=%d counts=%d ix=%d scans=%d cpu=%d wall=%d B=%d N=%d", f.name, ln.name, cold, rep, arm, requests, ix, sc, cpu, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
						}
					}
				}
			}
		})
	}
	ma908Mode.Store(0)
	ma908Cold.Store(false)
}

func TestMA908VarintWidth(t *testing.T) {
	check := func(n uint64) {
		if x, w := ma908UvarintLen(n), int64(len(binary.AppendUvarint(nil, n))); x != w {
			t.Fatalf("%d => %d != %d", n, x, w)
		}
	}
	check(0)
	check(^uint64(0))
	for i := 0; i < 64; i++ {
		u := uint64(1) << i
		check(u - 1)
		check(u)
		check(u + 1)
	}
	var n uint64 = 233
	for range 4096 {
		n ^= n << 13
		n ^= n >> 7
		n ^= n << 17
		check(n)
	}
}
