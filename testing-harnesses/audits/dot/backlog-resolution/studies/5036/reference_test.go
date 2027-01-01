package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type pathMeter5036 struct {
	r io.ReaderAt
	n int64
}

func (m *pathMeter5036) ReadAt(p []byte, off int64) (int, error) {
	n, e := m.r.ReadAt(p, off)
	m.n += int64(n)
	return n, e
}

// This reference deliberately visits every required path value and verifies row-group counts.
// It neither trusts path statistics nor decodes unrelated position bytes.
func visitPositionPaths5036(r io.ReaderAt, size int64, visit func(string, int64) error) error {
	f, e := repPQOpen(r, size, repStructuredParquetLimits())
	if e != nil {
		return e
	}
	col := -1
	for i, c := range f.Columns {
		if len(c.Path) == 1 && c.Path[0] == "file_path" {
			if col >= 0 || c.Phys != repPQTByteArr || c.MaxDef != 0 || c.MaxRep != 0 {
				return fmt.Errorf("invalid required file_path column")
			}
			col = i
		}
	}
	if col < 0 {
		return errors.New("missing required file_path column")
	}
	var prev string
	var count, rows int64
	finish := func() error {
		if count > 0 {
			return visit(prev, count)
		}
		return nil
	}
	for g := range f.RowGroups {
		group := &f.RowGroups[g]
		if col >= len(group.Chunks) {
			return errPQDamaged
		}
		a, e := pqDecodeFlat(r, f, &group.Chunks[col])
		if e != nil {
			return e
		}
		if a.defs != nil || int64(a.rows) != group.NumRows || a.vals.n != a.rows {
			return errPQDamaged
		}
		for i := range a.rows {
			v := a.vals.at(i)
			if len(v) < 4 {
				return errPQDamaged
			}
			b := v[4:]
			if count == 0 || string(b) != prev {
				if count > 0 && string(b) < prev {
					return errors.New("paths not ordered")
				}
				if e = finish(); e != nil {
					return e
				}
				prev = string(b)
				count = 0
			}
			count++
			rows++
		}
	}
	if rows != f.NumRows {
		return errPQDamaged
	}
	return finish()
}
func TestPositionPathStream5036(t *testing.T) {
	root := os.Getenv("ZS_PARQUET5035")
	b, e := os.ReadFile(filepath.Join(root, "paths.json"))
	if e != nil {
		t.Fatal(e)
	}
	var want map[string]int64
	if e = json.Unmarshal(b, &want); e != nil {
		t.Fatal(e)
	}
	expected := "73c643f854407ffe5e2019644c713ddc4bc119d074ff6699a8ad01ae2a68c5ae"
	for _, p := range []string{"plain", "zstd"} {
		filename := filepath.Join(root, p+".parquet")
		f, e := os.Open(filename)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		for _, mode := range []string{"stream", "whole"} {
			if p == "plain" && mode == "whole" {
				continue
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			meter := &pathMeter5036{r: f}
			got := map[string]int64{}
			h := sha256.New()
			visit := func(k string, n int64) error {
				if _, ok := got[k]; ok {
					return fmt.Errorf("duplicate run %s", k)
				}
				got[k] = n
				h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(k))))
				h.Write([]byte(k))
				h.Write(binary.LittleEndian.AppendUint64(nil, uint64(n)))
				return nil
			}
			if mode == "stream" {
				e = visitPositionPaths5036(meter, st.Size(), visit)
			} else {
				raw, e1 := io.ReadAll(io.NewSectionReader(meter, 0, st.Size()))
				if e1 != nil {
					t.Fatal(e1)
				}
				var prev string
				var n int64
				_, e = pqMapText(raw, "file_path", func(x string) (string, error) { return x, nil }, func(x string) error {
					if n > 0 && x < prev {
						return errors.New("unordered")
					}
					if n > 0 && x != prev {
						if e := visit(prev, n); e != nil {
							return e
						}
						n = 0
					}
					prev = x
					n++
					return nil
				})
				if e == nil && n > 0 {
					e = visit(prev, n)
				}
			}
			if e != nil {
				t.Fatal(p, mode, e)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			if len(got) != len(want) || hex.EncodeToString(h.Sum(nil)) != expected {
				t.Fatal(p, mode, "digest", len(got), hex.EncodeToString(h.Sum(nil)))
			}
			var n int64
			for k, v := range want {
				if got[k] != v {
					t.Fatal(k, v, got[k])
				}
				n += v
			}
			t.Logf("profile=%s mode=%s source_bytes=%d metered_bytes=%d rows=%d paths=%d alloc=%d wall_ms=%.3f exact=true", p, mode, st.Size(), meter.n, n, len(got), after.TotalAlloc-before.TotalAlloc, float64(elapsed.Microseconds())/1000)
		}
		f.Close()
	}
}
