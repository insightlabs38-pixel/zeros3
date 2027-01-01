package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type fieldWire5120 struct {
	ID               uint32 `json:"id"`
	Name, Type       string
	Precision, Scale uint8
}

func TestTypedParquetNative5120(t *testing.T) {
	rootDir := os.Getenv("ZS_ROOT5120")
	outDir := os.Getenv("ZS_OUT5120")
	for _, d := range []struct{ label, path string }{
		{"sqlite", "fixtures/sqlite5003/base.jsonl.gz"}, {"pypi", "fixtures/pypi4979/events.jsonl.gz"},
	} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		must := func(e error) {
			t.Helper()
			if e != nil {
				t.Fatal(e)
			}
		}
		schema := &TypedSchema{Number: 1, Next: 12, Key: []uint32{1}, Fields: []TypedField{
			{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1},
			{ID: 2, Name: "source_key", Type: TypedType{Kind: TypedText}, Since: 1},
			{ID: 3, Name: "payload", Type: TypedType{Kind: TypedText}, Since: 1},
			{ID: 4, Name: "length", Type: TypedType{Kind: TypedInt32}, Since: 1},
			{ID: 5, Name: "sha256", Type: TypedType{Kind: TypedBinary}, Since: 1},
			{ID: 6, Name: "even", Type: TypedType{Kind: TypedBool}, Since: 1},
			{ID: 7, Name: "ratio", Type: TypedType{Kind: TypedFloat64}, Since: 1},
			{ID: 8, Name: "note", Type: TypedType{Kind: TypedText}, Since: 1, Nullable: true, Optional: true},
			{ID: 9, Name: "decimal", Type: TypedType{Kind: TypedDecimal, Precision: 18, Scale: 4}, Since: 1},
			{ID: 10, Name: "stamp", Type: TypedType{Kind: TypedTimestamp}, Since: 1},
			{ID: 11, Name: "uint_edge", Type: TypedType{Kind: TypedUint64}, Since: 1, Optional: true},
		}}
		head, e := s.TypedCreate(schema, "actual source rows for column reference")
		must(e)
		f, e := os.Open(filepath.Join(rootDir, d.path))
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(gz)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		b := TypedBatch{Expect: head.Gen}
		count := 0
		flush := func() {
			if len(b.Ops) == 0 {
				return
			}
			r, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = r.Root
			b = TypedBatch{Expect: head.Gen}
		}
		for sc.Scan() {
			raw := bytesClone5120(sc.Bytes())
			var src struct {
				Key   string
				Value *string
			}
			must(json.Unmarshal(raw, &src))
			payload := string(raw)
			if src.Value != nil {
				payload = *src.Value
			}
			n := len(payload)
			h := sha256.Sum256([]byte(payload))
			v := float64(n) / 7
			switch count {
			case 0:
				v = math.Copysign(0, -1)
			case 1:
				v = math.NaN()
			case 2:
				v = math.Inf(1)
			case 3:
				v = math.Inf(-1)
			}
			row := TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(count))}, Set: []TypedCell{
				{ID: 2, TypedValue: TypedBytes(src.Key)}, {ID: 3, TypedValue: TypedBytes(payload)}, {ID: 4, TypedValue: TypedInt(int64(n))}, {ID: 5, TypedValue: TypedBytes(h[:])}, {ID: 6, TypedValue: TypedBoolean(n%2 == 0)}, {ID: 7, TypedValue: TypedFloat(v)}, {ID: 9, TypedValue: TypedInt(int64(n) * 17)}, {ID: 10, TypedValue: TypedTime(time.Unix(1700000000+int64(count), int64(count%1000)*1000))},
			}}
			if count%3 == 1 {
				row.Set = append(row.Set, TypedCell{ID: 8, TypedValue: TypedValue{State: TypedNull}})
			} else if count%3 == 2 {
				row.Set = append(row.Set, TypedCell{ID: 8, TypedValue: TypedBytes(src.Key)})
			}
			if count%2 == 0 {
				row.Set = append(row.Set, TypedCell{ID: 11, TypedValue: TypedUint(math.MaxUint64 - uint64(count))})
			}
			b.Ops = append(b.Ops, row)
			count++
			if len(b.Ops) >= 2048 {
				flush()
			}
		}
		must(sc.Err())
		must(gz.Close())
		must(f.Close())
		flush()
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		sel, e := rd.pick(nil, false)
		must(e)
		// One actual full typed generation. Native JSON row encoding vs bounded
		// column buffers with explicit per-field state and Parquet-compatible layout.
		for rep := 0; rep < 1; rep++ {
			for j := 0; j < 4; j++ {
				arm := (j + rep) % 4
				ext := "jsonl"
				if arm > 0 {
					ext = []string{"", "none.parquet", "snappy.parquet", "zstd.parquet"}[arm]
				}
				path := filepath.Join(outDir, d.label+"."+ext)
				dst, e := os.Create(path)
				must(e)
				w := bufio.NewWriterSize(dst, 64<<10)
				var outBytes int64
				write := func(x []byte) error {
					n, e := w.Write(x)
					outBytes += int64(n)
					if e == nil && n != len(x) {
						e = io.ErrShortWrite
					}
					return e
				}
				runtime.GC()
				var ma, mb runtime.MemStats
				runtime.ReadMemStats(&ma)
				start := time.Now()
				q := TypedScan{Limit: count, MaxBytes: 1 << 30}
				var stats TypedScanned
				if arm == 0 {
					stats, e = rd.Scan(q, func(r *TypedRow) error { return write(append(sel.rowJSON(nil, r), '\n')) })
				} else {
					stats, e = rd.WriteParquet(w, q, 2048, 16<<20, []string{"", "none", "snappy", "zstd"}[arm])
				}
				must(e)
				if stats.Rows != count || stats.Next != "" {
					t.Fatal("scan coverage", count, stats)
				}
				must(w.Flush())
				info, e := dst.Stat()
				must(e)
				outBytes = info.Size()
				must(dst.Close())
				elapsed := time.Since(start)
				runtime.ReadMemStats(&mb)
				if arm > 0 {
					f, e := os.Open(path)
					must(e)
					p, e := repPQOpen(f, outBytes, repStructuredParquetLimits())
					must(e)
					var nativeRows int64
					for _, g := range p.RowGroups {
						nativeRows += g.NumRows
						for j := range g.Chunks {
							flat, e := pqDecodeFlat(f, p, &g.Chunks[j])
							must(e)
							if int64(flat.rows) != g.NumRows {
								t.Fatal("native rowgroup mismatch")
							}
						}
					}
					if nativeRows != int64(count) {
						t.Fatal("native coverage", nativeRows)
					}
					must(f.Close())
				}
				t.Logf("source=%s repeat=%d arm=%s rows=%d output=%d total_alloc=%d elapsed_ms=%.3f native_row_bytes=%d large_values=%d large_bytes=%d exact_scan=true", d.label, rep, ext, count, outBytes, mb.TotalAlloc-ma.TotalAlloc, float64(elapsed.Microseconds())/1000, stats.RowBytes, stats.Large, stats.LargeBytes)
			}
		}
		must(rd.Close())
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v)
		}
		must(s.Close())
	}
}
func bytesClone5120(b []byte) []byte { return append([]byte(nil), b...) }

var _ = fmt.Sprintf

type shortParquet5120 struct{}

func (shortParquet5120) Write(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	return len(b) - 1, nil
}
func TestTypedParquetControls5120(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	schema := &TypedSchema{Number: 1, Next: 3, Key: []uint32{1}, Fields: []TypedField{
		{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint32}, Since: 1},
		{ID: 2, Name: "__zs_state_1", Type: TypedType{Kind: TypedText}, Since: 1, Optional: true, Nullable: true},
	}}
	base, e := s.TypedCreate(schema, "Parquet state name collision")
	must(e)
	ops := []TypedOp{{Op: "put", Key: []TypedValue{TypedUint(0)}}, {Op: "put", Key: []TypedValue{TypedUint(1)}, Set: []TypedCell{{ID: 2, TypedValue: TypedValue{State: TypedNull}}}}}
	rr, e := s.TypedCommit(base.ID, &TypedBatch{Expect: base.Gen, Ops: ops})
	must(e)
	rd, e := s.TypedOpen(base.ID, rr.Root.Gen)
	must(e)
	defer rd.Close()
	out := os.Getenv("ZS_OUT5120")
	f, e := os.Create(filepath.Join(out, "control.parquet"))
	must(e)
	q := TypedScan{Fields: []string{"__zs_state_1", "id"}, Limit: 2}
	st, e := rd.WriteParquet(f, q, 1, 0, "zstd")
	must(e)
	must(f.Close())
	if st.Rows != 2 || st.Next != "" {
		t.Fatal(st)
	}
	f, e = os.Create(filepath.Join(out, "empty.parquet"))
	must(e)
	st, e = rd.WriteParquet(f, TypedScan{Fields: []string{}, Limit: 2}, 2, 0, "none")
	must(e)
	must(f.Close())
	if st.Rows != 2 {
		t.Fatal(st)
	}
	var b bytes.Buffer
	if _, e = rd.WriteParquet(&b, TypedScan{Sizes: true}, 0, 0, "none"); e == nil || b.Len() != 0 {
		t.Fatal("sizes preflight", e, b.Len())
	}
	if _, e = rd.WriteParquet(&b, TypedScan{After: "bad"}, 0, 0, "none"); e == nil || b.Len() != 0 {
		t.Fatal("bad token preflight", e, b.Len())
	}
	if _, e = rd.WriteParquet(shortParquet5120{}, TypedScan{}, 0, 0, "none"); !errors.Is(e, io.ErrShortWrite) {
		t.Fatal("short write", e)
	}
	q.Limit = 1
	st, e = rd.WriteParquet(&b, q, 0, 0, "snappy")
	must(e)
	native, e := rd.Scan(q, func(*TypedRow) error { return nil })
	must(e)
	if st != native || st.Next == "" {
		t.Fatal("Parquet page token", st, native)
	}
	q.After = st.Next
	b.Reset()
	st, e = rd.WriteParquet(&b, q, 0, 0, "snappy")
	must(e)
	if st.Rows != 1 || st.Next != "" {
		t.Fatal("second page", st)
	}
	high := uint32(math.MaxInt32) + 1
	x, e := s.TypedCreate(&TypedSchema{Number: 1, Next: high + 1, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: high, Name: "high", Type: TypedType{Kind: TypedBinary}, Since: 1, Optional: true}}}, "high ID metadata")
	must(e)
	z, e := s.TypedCommit(x.ID, &TypedBatch{Expect: x.Gen, Ops: []TypedOp{{Op: "put", Key: []TypedValue{TypedUint(0)}, Set: []TypedCell{{ID: high, TypedValue: TypedBytes([]byte{0, 255})}}}}})
	must(e)
	h, e := s.TypedOpen(x.ID, z.Root.Gen)
	must(e)
	defer h.Close()
	f, e = os.Create(filepath.Join(out, "high.parquet"))
	must(e)
	_, e = h.WriteParquet(f, TypedScan{}, 0, 0, "none")
	must(e)
	must(f.Close())
	b.Reset()
	if _, e = h.WriteParquet(&b, TypedScan{}, 0, 0, "invalid"); e == nil || b.Len() != 0 {
		t.Fatal("invalid codec preflight")
	}

}

// A raw Snappy page may contain many encoder fragments. Exercise exact
// 64 KiB boundaries, odd tails and repeated long-distance content.
func TestTypedParquetSnappyFragments5120(t *testing.T) {
	for _, n := range []int{0, 1, 17, 65535, 65536, 65537, 131071, 131072, 131073, 1048583} {
		src := make([]byte, n)
		for i := range src {
			src[i] = byte((i*1327 + (i>>13)*17) % 251)
		}
		if n > 131072 {
			copy(src[65536:], src[:min(n-65536, 65536)])
		}
		data := pqEncodeSnappyFragments(src)
		b, e := pqUnsnappy(data, len(src), nil)
		if e != nil || !bytes.Equal(src, b) {
			t.Fatalf("fragment length %d: %v", n, e)
		}
	}
}
