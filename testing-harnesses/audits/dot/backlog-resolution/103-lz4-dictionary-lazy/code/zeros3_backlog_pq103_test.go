package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

func pq103cpu() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}

func TestBacklogPQ103(t *testing.T) {
	root := os.Getenv("ZEROS3_PQ103_ROOT")
	names := strings.Split(os.Getenv("ZEROS3_PQ103_CASES"), ",")
	if root == "" || len(names) == 0 || names[0] == "" {
		t.Fatal("fixture arguments required")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, name+".parquet"))
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredParquetLimits()
			lim.Hard = true
			comps := map[repPQID][]byte{}
			beforeDict := hcBrotliz3_theDict.Load() != nil
			var before, after runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&before)
			at, cpu := time.Now(), pq103cpu()
			raw, _, st, e := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, data []byte) error {
				if old, ok := comps[id]; ok && !bytes.Equal(old, data) {
					return fmt.Errorf("component conflict")
				}
				comps[id] = append([]byte(nil), data...)
				return nil
			})
			elapsed, used := time.Since(at), pq103cpu()-cpu
			runtime.ReadMemStats(&after)
			if e != nil {
				t.Fatal(e)
			}
			afterDict := hcBrotliz3_theDict.Load() != nil
			if st.LogicalPages == 0 {
				t.Fatal("no analyzed pages")
			}
			var hard int
			for k, n := range st.CompPages {
				if strings.HasPrefix(k, "lz4") || strings.HasPrefix(k, "brotli") {
					hard += n
				}
			}
			if name != "snappy" && hard == 0 {
				t.Fatalf("no reproduced hard pages: %+v", st.CompPages)
			}
			if strings.Contains(name, "lz4") && !beforeDict && os.Getenv("ZEROS3_PQ103_EXPECT_LAZY") == "1" && afterDict {
				t.Fatal("unrelated dictionary initialized")
			}
			if (strings.Contains(name, "brotli") || name == "mixed") && !afterDict {
				t.Fatal("Brotli dictionary not initialized for Brotli")
			}
			get := func(id repPQID) ([]byte, error) {
				v, ok := comps[id]
				if !ok {
					return nil, fmt.Errorf("missing component")
				}
				if sha256.Sum256(v) != [32]byte(id) {
					return nil, fmt.Errorf("component identity")
				}
				return v, nil
			}
			for _, w := range []string{"1", "4"} {
				t.Setenv("ZEROS3_PQ_WORKERS", w)
				var out bytes.Buffer
				if e := repPQDecode(&out, raw, get, lim); e != nil || !bytes.Equal(out.Bytes(), b) {
					t.Fatalf("full replay workers=%s: %v", w, e)
				}
				for _, r := range [][2]int64{{0, 1}, {17, min(500, int64(len(b))-17)}, {int64(len(b)) / 3, int64(len(b)) / 2}, {int64(len(b)) - 100, 100}} {
					var part bytes.Buffer
					if _, e := repPQDecodeRange(&part, raw, get, r[0], r[1], lim); e != nil || !bytes.Equal(part.Bytes(), b[r[0]:r[0]+r[1]]) {
						t.Fatalf("range %v: %v", r, e)
					}
				}
			}
			ids := make([]repPQID, 0, len(comps))
			for id := range comps {
				ids = append(ids, id)
			}
			sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
			h := sha256.New()
			for _, id := range ids {
				h.Write(id[:])
				h.Write(comps[id])
			}
			t.Logf("name=%s input=%x recipe=%x components=%x logical=%d hard=%d codecs=%v dict=%t->%t after_replay=%t allocated=%d allocs=%d cpu=%s wall=%s",
				name, sha256.Sum256(b), sha256.Sum256(raw), h.Sum(nil), st.LogicalPages, hard, st.CompPages, beforeDict, afterDict, hcBrotliz3_theDict.Load() != nil, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, used, elapsed)
		})
	}
}
