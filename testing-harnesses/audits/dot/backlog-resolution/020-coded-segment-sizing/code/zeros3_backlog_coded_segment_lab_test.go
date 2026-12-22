//go:build backloglab

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
	"time"
)

func TestBacklogCodedSegmentSizing(t *testing.T) {
	for _, shape := range []string{"mostly-copy", "alternating", "literal"} {
		t.Run(shape, func(t *testing.T) {
			const n = 2 << 20
			r := rand.New(rand.NewPCG(31, 7))
			base := make([]byte, n)
			for i := range base {
				base[i] = byte(r.Uint32())
			}
			tgt := bytes.Clone(base)
			switch shape {
			case "mostly-copy":
				for i := 0; i < n; i += 8191 {
					tgt[i] ^= 11
				}
			case "alternating":
				for i := 0; i < n; i += 1024 {
					for j := i; j < i+512; j++ {
						tgt[j] = byte(r.Uint32())
					}
				}
			case "literal":
				for i := range tgt {
					tgt[i] = byte(r.Uint32())
				}
			}
			wp := configuredAuthWParams(2, int64(n), authWindowTuning{windowKiB: 64, segmentKiB: 16})
			wp.Coded, wp.Resid, wp.Demote = true, true, true
			idx, e := dwDcoreBuildWIndex(dwDcore_mem(base), int64(n), wp.Anchor, wp.Workers, nil)
			if e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			var rec bytes.Buffer
			_, e = dwDcoreWEncode(&rec, dwDcore_mem(tgt), int64(n), dwDcore_mem(base), int64(n), idx, wp)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&post)
			if e != nil {
				t.Fatal(e)
			}
			data := rec.Bytes()
			t.Logf("shape=%s elapsed=%s allocated=%d mallocs=%d bytes=%d digest=%x", shape, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, len(data), sha256.Sum256(data))
			rd, e := dwDcoreOpenWRecord(bytes.NewReader(data), int64(len(data)))
			if e != nil {
				t.Fatal(e)
			}
			var out bytes.Buffer
			if _, e = rd.Decode(&out, dwDcore_mem(base), wp); e != nil || !bytes.Equal(tgt, out.Bytes()) {
				t.Fatalf("whole decode: %v", e)
			}
			for _, at := range []int64{0, 4093, 65535, n - 4096} {
				got, _, e := rd.DecodeRange(dwDcore_mem(base), wp, at, 4096)
				if e != nil || !bytes.Equal(got, tgt[at:at+4096]) {
					t.Fatalf("range %d: %v", at, e)
				}
			}
		})
	}
	// An explicit legitimate split-literal case whose length exceeds
	// xdLitSplit: record the native coded result independently of window size.
	t.Run("literal-split", func(t *testing.T) {
		data := make([]byte, xdLitSplit+37)
		for i := range data {
			data[i] = byte(i * 19)
		}
		ops := []dwDcoreOp{{TPos: 0, N: int64(len(data)), Base: -1, Lit: data}}
		view := dwDcore_newPageView(dwDcore_mem(data), int64(len(data)), 64<<10, 2)
		mode, pay := dwDcore_codedSegment(ops, data, 0, int64(len(data)), view, int64(len(data)), false, false)
		t.Logf("split mode=%d bytes=%d digest=%x", mode, len(pay), sha256.Sum256(pay))
		if len(pay) == 0 {
			t.Fatal(fmt.Errorf("empty coded segment"))
		}
	})
}
