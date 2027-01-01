package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

type meter5051 struct {
	r io.ReaderAt
	n int64
}

func (m *meter5051) ReadAt(b []byte, off int64) (int, error) {
	n, e := m.r.ReadAt(b, off)
	m.n += int64(n)
	return n, e
}
func TestPositionRunSelection5051(t *testing.T) {
	root := os.Getenv("ZS_PARQUET5035")
	b, e := os.ReadFile(filepath.Join(root, "paths.json"))
	if e != nil {
		t.Fatal(e)
	}
	var want map[string]int64
	if e = json.Unmarshal(b, &want); e != nil {
		t.Fatal(e)
	}
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	selectKeys := map[string]bool{keys[0]: true, keys[len(keys)/2]: true, keys[len(keys)-1]: true}
	for _, profile := range []string{"zstd", "plain"} {
		f, e := os.Open(filepath.Join(root, profile+".parquet"))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		for _, mode := range []string{"selected", "none"} {
			var ref []tablePosition
			var prior []string
			for i, fn := range []func(io.ReaderAt, int64, func(string) bool) ([]tablePosition, error){tableReadPositionsStock5051, tableReadPositions} {
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				m := &meter5051{r: f}
				var calls []string
				v, e := fn(m, st.Size(), func(s string) bool { calls = append(calls, s); return mode == "selected" && selectKeys[s] })
				elapsed := time.Since(start)
				runtime.ReadMemStats(&m1)
				if e != nil {
					t.Fatal(profile, mode, i, e)
				}
				if i == 0 {
					ref, prior = v, calls
				} else if !slices.Equal(ref, v) || !slices.Equal(prior, calls) {
					t.Fatal("changed output or callback order")
				}
				counts := map[string]int64{}
				for _, row := range v {
					if !selectKeys[row.path] || row.pos != counts[row.path] {
						t.Fatal("physical position", row)
					}
					counts[row.path]++
				}
				if mode == "selected" {
					for k := range selectKeys {
						if counts[k] != want[k] {
							t.Fatal(k, counts[k], want[k])
						}
					}
				} else if len(v) != 0 {
					t.Fatal("nonempty none")
				}
				t.Logf("profile=%s mode=%s arm=%d bytes=%d rows=%d callbacks=%d alloc=%d wall_ms=%.3f", profile, mode, i, m.n, len(v), len(calls), m1.TotalAlloc-m0.TotalAlloc, float64(elapsed.Microseconds())/1000)
			}
		}
		f.Close()
	}
}
func TestPositionRunsNative5051(t *testing.T) {
	// Native writer exact producer path: several repeated names, one large run,
	// then alternating sparse positions. Verify exact actual output and callback.
	input := make([]tablePosition, 0, 8192)
	for i := 0; i < 8192; i++ {
		input = append(input, tablePosition{fmt.Sprintf("data-%d", i/1024), int64(i % 1024)})
	}
	b := tableWritePositions(slices.Clone(input))
	a, e := tableReadPositions(bytes.NewReader(b), int64(len(b)), nil)
	if e != nil || !slices.Equal(a, input) {
		t.Fatal("native control", len(a), e)
	}
	f, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repStructuredParquetLimits())
	if e != nil {
		t.Fatal(e)
	}
	r, e := tablePathRuns(bytes.NewReader(b), f, &f.RowGroups[0].Chunks[0])
	if e != nil || len(r) != 8 {
		t.Fatal("run control", r, e)
	}
}
