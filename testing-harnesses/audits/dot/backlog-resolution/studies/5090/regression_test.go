package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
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

type fieldWire5090 struct {
	ID               uint32 `json:"id"`
	Name, Type       string
	Precision, Scale uint8
}
type colWire5090 struct {
	state, valid, offsets, data []byte
	kind                        TypedKind
	n                           int
}

func bit5090(b []byte, i int, v bool) []byte {
	if len(b) <= i/8 {
		b = append(b, 0)
	}
	if v {
		b[i/8] |= 1 << uint(i%8)
	}
	return b
}
func (c *colWire5090) add(v TypedValue) {
	i := c.n
	c.n++
	c.state = append(c.state, byte(v.State))
	present := v.State == TypedPresent
	c.valid = bit5090(c.valid, i, present)
	if !present {
		v = TypedValue{}
	}
	switch c.kind {
	case TypedBool:
		c.data = bit5090(c.data, i, v.Num.lo == 1)
	case TypedInt32, TypedUint32:
		c.data = binary.LittleEndian.AppendUint32(c.data, uint32(v.Num.lo))
	case TypedInt64, TypedUint64, TypedTimestamp:
		c.data = binary.LittleEndian.AppendUint64(c.data, v.Num.lo)
	case TypedFloat32:
		c.data = binary.LittleEndian.AppendUint32(c.data, math.Float32bits(float32(v.F)))
	case TypedFloat64:
		c.data = binary.LittleEndian.AppendUint64(c.data, math.Float64bits(v.F))
	case TypedDecimal:
		c.data = binary.LittleEndian.AppendUint64(c.data, v.Num.lo)
		c.data = binary.LittleEndian.AppendUint64(c.data, uint64(v.Num.hi))
	case TypedText, TypedBinary:
		if i == 0 {
			c.offsets = binary.LittleEndian.AppendUint32(c.offsets, 0)
		}
		c.data = append(c.data, v.B...)
		c.offsets = binary.LittleEndian.AppendUint32(c.offsets, uint32(len(c.data)))
	}
}
func TestTypedScanColumnNative5090(t *testing.T) {
	rootDir := os.Getenv("ZS_ROOT5090")
	outDir := os.Getenv("ZS_OUT5090")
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
			raw := bytesClone5090(sc.Bytes())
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
		var fields []fieldWire5090
		for _, f := range rd.Schema().Fields {
			fields = append(fields, fieldWire5090{f.ID, f.Name, f.Type.String(), f.Type.Precision, f.Type.Scale})
		}
		// One actual full typed generation. Native JSON row encoding vs bounded
		// column buffers with explicit per-field state and Arrow-compatible layout.
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 2; j++ {
				arm := (j + rep) % 2
				ext := "jsonl"
				if arm == 1 {
					ext = "column"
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
				u32 := func(n int) error { return write(binary.LittleEndian.AppendUint32(nil, uint32(n))) }
				runtime.GC()
				var ma, mb runtime.MemStats
				runtime.ReadMemStats(&ma)
				start := time.Now()
				if arm == 1 {
					meta, _ := json.Marshal(fields)
					must(u32(len(meta)))
					must(write(meta))
				}
				var stats TypedScanned
				q := TypedScan{Limit: count, MaxBytes: 1 << 30}
				if arm == 0 {
					stats, e = rd.Scan(q, func(r *TypedRow) error { return write(append(sel.rowJSON(nil, r), '\n')) })
				} else {
					stats, e = rd.ScanColumns(q, 1024, 16<<20, func(batch *TypedColumnBatch) error {
						if e := u32(batch.Rows); e != nil {
							return e
						}
						var total int64
						for i, c := range batch.Columns {
							if c.ID != fields[i].ID || c.Name != fields[i].Name || c.Type.String() != fields[i].Type {
								t.Fatal("field identity")
							}
							for _, buf := range [][]byte{c.State, c.Validity, c.Offsets, c.Data} {
								total += int64(len(buf))
								if e := u32(len(buf)); e != nil {
									return e
								}
								if e := write(buf); e != nil {
									return e
								}
							}
						}
						if total != batch.ByteSize {
							t.Fatal("batch byte accounting", total, batch.ByteSize)
						}
						return nil
					})
				}
				must(e)
				if stats.Rows != count || stats.Next != "" {
					t.Fatal("scan coverage", count, stats)
				}
				if arm == 1 {
					must(u32(0))
				}
				must(w.Flush())
				must(dst.Close())
				elapsed := time.Since(start)
				runtime.ReadMemStats(&mb)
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
func bytesClone5090(b []byte) []byte { return append([]byte(nil), b...) }

var _ = fmt.Sprintf

func TestTypedScanColumnControls5090(t *testing.T) {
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
	schema := &TypedSchema{Number: 1, Next: 5, Key: []uint32{1}, Fields: []TypedField{
		{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint32}, Since: 1},
		{ID: 2, Name: "value", Type: TypedType{Kind: TypedText}, Since: 1, Optional: true, Nullable: true},
		{ID: 3, Name: "f", Type: TypedType{Kind: TypedFloat32}, Since: 1},
		{ID: 4, Name: "flag", Type: TypedType{Kind: TypedBool}, Since: 1},
	}}
	r, e := s.TypedCreate(schema, "typed columns controls")
	must(e)
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5090"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	gz, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(gz)
	var raw []byte
	for i := 0; i < 100 && sc.Scan(); i++ {
		raw = append(raw, sc.Bytes()...)
		raw = append(raw, '\n')
	}
	must(sc.Err())
	must(gz.Close())
	must(f.Close())
	if len(raw) < 4096 {
		t.Fatal("genuine large value missing")
	}
	var ops []TypedOp
	for i := 0; i < 7; i++ {
		v := TypedFloat(float64(float32(i) / 3))
		if i == 0 {
			v = TypedFloat(math.Copysign(0, -1))
		}
		if i == 1 {
			v = TypedFloat(math.NaN())
		}
		cells := []TypedCell{{ID: 3, TypedValue: v}, {ID: 4, TypedValue: TypedBoolean(i%2 != 0)}}
		if i == 1 {
			cells = append(cells, TypedCell{ID: 2, TypedValue: TypedValue{State: TypedNull}})
		} else if i == 2 {
			cells = append(cells, TypedCell{ID: 2, TypedValue: TypedBytes(raw)})
		} else if i > 2 {
			cells = append(cells, TypedCell{ID: 2, TypedValue: TypedBytes("abc")})
		}
		ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(i))}, Set: cells})
	}
	w, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
	must(e)
	rd, e := s.TypedOpen(r.ID, w.Root.Gen)
	must(e)
	defer rd.Close()
	q := TypedScan{Fields: []string{"flag", "value", "id", "f"}, Reverse: true, Limit: 3}
	var actualRows int
	var wantCols []colWire5090
	for _, n := range q.Fields {
		f, ok := rd.Schema().Field(n)
		if !ok {
			t.Fatal(n)
		}
		wantCols = append(wantCols, colWire5090{kind: f.Type.Kind})
	}
	stock, e := rd.Scan(q, func(r *TypedRow) error {
		for i, v := range r.Values {
			wantCols[i].add(v)
		}
		return nil
	})
	must(e)
	got, e := rd.ScanColumns(q, 3, 1<<20, func(b *TypedColumnBatch) error {
		actualRows += b.Rows
		if b.Rows != 3 || len(b.Columns) != len(wantCols) {
			t.Fatal("rows/columns")
		}
		for i, x := range b.Columns {
			y := wantCols[i]
			if !bytes.Equal(x.State, y.state) || !bytes.Equal(x.Validity, y.valid) || !bytes.Equal(x.Offsets, y.offsets) || !bytes.Equal(x.Data, y.data) {
				t.Fatal("reverse projection buffers", i)
			}
		}
		return nil
	})
	must(e)
	if got != stock || actualRows != 3 || got.Next == "" {
		t.Fatal("continuation", got, stock)
	}
	q.After = got.Next
	q.Limit = 7
	var sizes []int
	var largeSeen bool
	got, e = rd.ScanColumns(q, 2, 64, func(b *TypedColumnBatch) error {
		sizes = append(sizes, b.Rows)
		if b.ByteSize > 64 && b.Rows != 1 {
			t.Fatal("batch size target")
		}
		for _, c := range b.Columns {
			if c.Name == "value" && len(c.Data) == len(raw) {
				largeSeen = bytes.Equal(c.Data, raw)
			}
		}
		return nil
	})
	must(e)
	if got.Rows != 4 || got.Next != "" || !largeSeen || got.Large != 1 {
		t.Fatal("continuation large data", got, sizes, largeSeen)
	}
	q = TypedScan{Fields: []string{}, Limit: 7}
	total := 0
	got, e = rd.ScanColumns(q, 2, 1, func(b *TypedColumnBatch) error {
		if len(b.Columns) != 0 || b.ByteSize != 0 {
			t.Fatal("empty projection")
		}
		total += b.Rows
		return nil
	})
	must(e)
	if total != 7 || got.Rows != 7 {
		t.Fatal("empty projection count")
	}
	stop := errors.New("callback stop")
	if _, e = rd.ScanColumns(TypedScan{}, 1, 0, func(*TypedColumnBatch) error { return stop }); !errors.Is(e, stop) {
		t.Fatal("callback error", e)
	}
	if _, e = rd.ScanColumns(TypedScan{Sizes: true}, 1, 0, func(*TypedColumnBatch) error { return nil }); e == nil {
		t.Fatal("sizes accepted")
	}
	if _, e = rd.ScanColumns(TypedScan{}, -1, 0, func(*TypedColumnBatch) error { return nil }); e == nil {
		t.Fatal("negative targets accepted")
	}
}
