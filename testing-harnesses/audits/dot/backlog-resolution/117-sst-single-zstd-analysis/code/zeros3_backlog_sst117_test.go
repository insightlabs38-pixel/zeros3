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
	"testing"
	"time"
)

func TestBacklogSST117(t *testing.T) {
	root := os.Getenv("ZEROS3_SST117_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.sst"))
	if e != nil || len(files) != 6 {
		t.Fatal("fixture count", e, len(files))
	}
	sort.Strings(files)
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			b, e := os.ReadFile(f)
			if e != nil {
				t.Fatal(e)
			}
			for _, form := range []repSSForm{repSSFormUKV, 0} {
				var before, after runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&before)
				at, cpu := time.Now(), heat93CPU()
				comps := map[repSSID][]byte{}
				lim := repStructuredSSTLimits()
				raw, _, st, e := repSSEncode(bytes.NewReader(b), int64(len(b)), repSSOptions{Form: form, Cutter: &repSSHashCutter{Target: 16 << 10, Max: 64 << 10}, Limits: lim}, func(_ string, id repSSID, data []byte) error {
					if old, ok := comps[id]; ok && !bytes.Equal(old, data) {
						return fmt.Errorf("duplicate identity mismatch")
					}
					comps[id] = append([]byte(nil), data...)
					return nil
				})
				elapsed, used := time.Since(at), heat93CPU()-cpu
				runtime.ReadMemStats(&after)
				if e != nil {
					t.Fatal("native SST representation", e)
				}
				if st.Blocks == 0 || strings.HasPrefix(filepath.Base(f), "zstd-") && st.CompBlocks[repSSCompZstd] == 0 {
					t.Fatalf("no real compressed SST blocks: %+v", st.CompBlocks)
				}
				get := func(id repSSID) ([]byte, error) {
					p, ok := comps[id]
					if !ok || sha256.Sum256(p) != [32]byte(id) {
						return nil, fmt.Errorf("component unavailable")
					}
					return p, nil
				}
				var out bytes.Buffer
				if e = repSSDecode(&out, raw, get, lim); e != nil || !bytes.Equal(out.Bytes(), b) {
					t.Fatal("full native restore", e)
				}
				for _, w := range [][2]int64{{0, 1}, {17, min(4096, int64(len(b))-17)}, {int64(len(b)) / 3, int64(len(b)) / 2}, {int64(len(b)) - 100, 100}} {
					var p bytes.Buffer
					if _, e := repSSDecodeRange(&p, raw, get, w[0], w[1], lim); e != nil || !bytes.Equal(p.Bytes(), b[w[0]:w[0]+w[1]]) {
						t.Fatal("native range", w, e)
					}
				}
				ids := make([]repSSID, 0, len(comps))
				for id := range comps {
					ids = append(ids, id)
				}
				sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
				h := sha256.New()
				for _, id := range ids {
					h.Write(id[:])
					h.Write(comps[id])
				}
				t.Logf("form=%d input=%x recipe=%x components=%x blocks=%d codecs=%v decoded=%d records=%d recipe_bytes=%d allocated=%d allocs=%d CPU=%s wall=%s", form, sha256.Sum256(b), sha256.Sum256(raw), h.Sum(nil), st.Blocks, st.CompBlocks, st.DecodedBytes, st.Records, len(raw), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, used, elapsed)
			}
		})
	}
}
