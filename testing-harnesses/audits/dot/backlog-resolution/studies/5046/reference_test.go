package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type pathMeter5046 struct {
	r io.ReaderAt
	n int64
}

func (m *pathMeter5046) ReadAt(p []byte, off int64) (int, error) {
	n, e := m.r.ReadAt(p, off)
	m.n += int64(n)
	return n, e
}

// Reference streaming RLE/packed visitor for required dictionary path columns.
// It retains exact row counts and run order without expanding each path.
func pathIndices5046(b []byte, n int, visit func(uint32, int64) error) error {
	if len(b) == 0 || b[0] > 32 || n < 0 || n > repPQMaxPageValues {
		return errPQDamaged
	}
	bw := int(b[0])
	b = b[1:]
	left := uint64(n)
	vb := (bw + 7) / 8
	for left > 0 {
		h, k := repPQreadUv(b)
		if k <= 0 || h > 1<<32-1 || h>>1 == 0 {
			return errPQDamaged
		}
		b = b[k:]
		if h&1 == 0 {
			count := h >> 1
			if count > left || len(b) < vb {
				return errPQDamaged
			}
			var v uint32
			for i := 0; i < vb; i++ {
				v |= uint32(b[i]) << uint(8*i)
			}
			b = b[vb:]
			if bw < 32 && v>>uint(bw) != 0 {
				return errPQDamaged
			}
			if e := visit(v, int64(count)); e != nil {
				return e
			}
			left -= count
		} else {
			groups := h >> 1
			if groups > (left+7)/8 || bw > 0 && groups > uint64(len(b)/bw) {
				return errPQDamaged
			}
			need := int(groups) * bw
			p := b[:need]
			b = b[need:]
			count := min(left, groups*8)
			if bw == 0 {
				if e := visit(0, int64(count)); e != nil {
					return e
				}
			} else {
				var prev uint32
				var run int64
				for i := 0; i < int(count); i++ {
					v := repPQunpack(p, i, bw)
					if run > 0 && v != prev {
						if e := visit(prev, run); e != nil {
							return e
						}
						run = 0
					}
					prev = v
					run++
				}
				if run > 0 {
					if e := visit(prev, run); e != nil {
						return e
					}
				}
			}
			left -= count
		}
	}
	if len(b) != 0 {
		return errPQDamaged
	}
	return nil
}
func plainPaths5046(b []byte, n int, limit int64, visit func([]byte) error) error {
	if n < 0 || n > repPQMaxPageValues {
		return errPQDamaged
	}
	for range n {
		if len(b) < 4 {
			return errPQDamaged
		}
		l := int64(binary.LittleEndian.Uint32(b))
		b = b[4:]
		if l > limit || l > int64(len(b)) {
			return errPQDamaged
		}
		if e := visit(b[:l]); e != nil {
			return e
		}
		b = b[l:]
	}
	if len(b) != 0 {
		return errPQDamaged
	}
	return nil
}
func visitPositionPaths5046(r io.ReaderAt, size int64, visit func(string, int64) error) error {
	lim := repStructuredParquetLimits()
	f, e := repPQOpen(r, size, lim)
	if e != nil {
		return e
	}
	col := -1
	for i, c := range f.Columns {
		if len(c.Path) == 1 && c.Path[0] == "file_path" {
			if col >= 0 || c.Phys != repPQTByteArr || c.MaxDef != 0 || c.MaxRep != 0 {
				return errPQDamaged
			}
			col = i
		}
	}
	if col < 0 {
		return errPQDamaged
	}
	var prev string
	var count, rows int64
	finish := func() error {
		if count > 0 {
			return visit(prev, count)
		}
		return nil
	}
	push := func(v []byte, n int64) error {
		if count == 0 || string(v) != prev {
			if count > 0 && bytes.Compare(v, []byte(prev)) < 0 {
				return fmt.Errorf("unordered paths")
			}
			if e := finish(); e != nil {
				return e
			}
			prev = string(v)
			count = 0
		}
		count += n
		rows += n
		return nil
	}
	for g := range f.RowGroups {
		group := &f.RowGroups[g]
		chunk := &group.Chunks[col]
		start := rows
		var dict [][]byte
		e = f.Pages(r, chunk, func(p *repPQPage, _ []byte) error {
			if p.Type == repPQPageIndex {
				return nil
			}
			payload, e := repPQReadPayload(r, p)
			if e != nil {
				return e
			}
			if p.HasCRC && crc32.ChecksumIEEE(payload) != uint32(p.CRC) {
				return errPQDamaged
			}
			n := int(p.NumValues)
			if n < 0 || n > repPQMaxPageValues {
				return errPQDamaged
			}
			var b []byte
			switch p.Type {
			case repPQPageDict, repPQPageData:
				b, e = pqPlain(int64(chunk.Codec), payload, int(p.Uncomp), nil)
			case repPQPageDataV2:
				if p.RepLen != 0 || p.DefLen != 0 {
					return errPQDamaged
				}
				if p.IsComp {
					b, e = pqPlain(int64(chunk.Codec), payload, int(p.Uncomp), nil)
				} else {
					b = payload
					if len(b) != int(p.Uncomp) {
						return errPQDamaged
					}
				}
			default:
				return errPQDamaged
			}
			if e != nil {
				return e
			}
			if p.Type == repPQPageDict {
				if dict != nil || (p.Enc != repPQEncPlain && p.Enc != repPQEncPlainDict) {
					return errPQDamaged
				}
				dict = make([][]byte, 0, n)
				return plainPaths5046(b, n, int64(lim.MaxValue), func(x []byte) error { dict = append(dict, bytes.Clone(x)); return nil })
			}
			switch {
			case p.Enc == repPQEncPlain:
				return plainPaths5046(b, n, int64(lim.MaxValue), func(x []byte) error { return push(x, 1) })
			case repPQdictEnc(p.Enc):
				if dict == nil {
					return errPQDamaged
				}
				var decoded int64
				return pathIndices5046(b, n, func(ix uint32, k int64) error {
					if int(ix) >= len(dict) {
						return errPQDamaged
					}
					v := dict[ix]
					charge := int64(len(v)+4) * k
					if charge > lim.MaxPage-decoded {
						return errPQDamaged
					}
					decoded += charge
					return push(v, k)
				})
			default:
				return pqRefuse("path encoding %d is not handled by the bounded reference", p.Enc)
			}
		})
		if e != nil {
			return e
		}
		if rows-start != group.NumRows {
			return errPQDamaged
		}
	}
	if rows != f.NumRows {
		return errPQDamaged
	}
	return finish()
}
func TestPositionPathRuns5046(t *testing.T) {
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
	for _, profile := range []string{"plain", "zstd"} {
		f, e := os.Open(filepath.Join(root, profile+".parquet"))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		for _, mode := range []string{"run-stream", "incumbent-path-set"} {
			if profile == "plain" && mode == "incumbent-path-set" {
				continue
			}
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			start := time.Now()
			meter := &pathMeter5046{r: f}
			got := map[string]int64{}
			h := sha256.New()
			if mode == "run-stream" {
				e = visitPositionPaths5046(meter, st.Size(), func(k string, n int64) error {
					if _, ok := got[k]; ok {
						return fmt.Errorf("duplicate run")
					}
					got[k] = n
					h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(k))))
					h.Write([]byte(k))
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(n)))
					return nil
				})
			} else {
				raw, e1 := io.ReadAll(io.NewSectionReader(meter, 0, st.Size()))
				if e1 != nil {
					t.Fatal(e1)
				}
				var prev string
				first := true
				_, e = pqMapText(raw, "file_path", func(x string) (string, error) { return x, nil }, func(x string) error {
					if !first && x < prev {
						return fmt.Errorf("unordered")
					}
					if first || x != prev {
						got[x] = 1
						prev = x
						first = false
					}
					return nil
				})
			}
			if e != nil {
				t.Fatal(profile, mode, e)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&m1)
			if len(got) != len(want) {
				t.Fatal(profile, mode, len(got))
			}
			var n int64
			for k, v := range want {
				n += v
				if mode == "run-stream" && got[k] != v || mode != "run-stream" && got[k] != 1 {
					t.Fatal(k, v, got[k])
				}
			}
			if mode == "run-stream" && hex.EncodeToString(h.Sum(nil)) != expected {
				t.Fatal("typed run digest")
			}
			t.Logf("profile=%s mode=%s source_bytes=%d metered_bytes=%d source_rows=%d exact_distinct_paths=%d exact_run_counts=%v alloc=%d wall_ms=%.3f", profile, mode, st.Size(), meter.n, n, len(got), mode == "run-stream", m1.TotalAlloc-m0.TotalAlloc, float64(elapsed.Microseconds())/1000)
		}
		f.Close()
	}
}
