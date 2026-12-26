package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"iter"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var stopDeltaLeaf1964 = errors.New("delta leaf stopped")

type deltaRead1964 struct {
	r            io.ReaderAt
	bytes, calls int64
}

func (r *deltaRead1964) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(b, off)
	r.bytes += int64(n)
	r.calls++
	return n, e
}
func deltaPages1964(f *repPQFile, r io.ReaderAt, c *repPQChunk) iter.Seq2[repPQpageContent, error] {
	return func(yield func(repPQpageContent, error) bool) {
		col := f.Columns[c.Col]
		spec := repPQcolSpec{Phys: col.Phys, TypeLen: col.TypeLen, MaxDef: col.MaxDef, MaxRep: col.MaxRep}
		var dict *repPQdict
		pages := 0
		err := f.Pages(r, c, func(p *repPQPage, _ []byte) error {
			payload, e := repPQReadPayload(r, p)
			if e != nil {
				return e
			}
			if p.HasCRC && crc32.ChecksumIEEE(payload) != uint32(p.CRC) {
				return fmt.Errorf("page checksum")
			}
			if p.Type == repPQPageIndex {
				return nil
			}
			lv, body := []byte(nil), payload
			switch p.Type {
			case repPQPageDict:
				if pages != 0 || dict != nil || p.Enc != repPQEncPlain && p.Enc != repPQEncPlainDict {
					return fmt.Errorf("dictionary ordering/encoding")
				}
				raw, e := pqPlain(int64(c.Codec), payload, int(p.Uncomp), nil)
				if e != nil {
					return e
				}
				rec, n, e := repPQdecodePlain(spec, raw, int(p.NumValues), f.lim)
				if e != nil || n != len(raw) {
					return fmt.Errorf("dictionary body: %v", e)
				}
				dict = repPQnewDict(rec)
				pages++
				return nil
			case repPQPageDataV2:
				n := int64(p.DefLen) + int64(p.RepLen)
				if p.RepLen != 0 || p.DefLen < 0 || n > int64(len(payload)) || n > int64(p.Uncomp) || (spec.MaxDef == 0) != (p.DefLen == 0) {
					return fmt.Errorf("v2 levels")
				}
				lv, body = payload[:n], payload[n:]
				if p.IsComp {
					body, e = pqPlain(int64(c.Codec), body, int(int64(p.Uncomp)-n), nil)
					if e != nil {
						return e
					}
				}
				if int64(len(body))+n != int64(p.Uncomp) {
					return fmt.Errorf("v2 body size")
				}
			case repPQPageData:
				if spec.MaxDef > 0 && p.DefEnc != repPQEncRLE {
					return fmt.Errorf("v1 levels")
				}
				plain, e := pqPlain(int64(c.Codec), payload, int(p.Uncomp), nil)
				if e != nil {
					return e
				}
				lv, body, e = repPQsplitV1(spec, plain)
				if e != nil {
					return e
				}
			default:
				return fmt.Errorf("unsupported page type %d", p.Type)
			}
			if !repPQencodingSupported(spec, p.Enc) {
				return fmt.Errorf("selected leaf encoding unsupported")
			}
			pc, _, e := repPQdecodePage(p, spec, dict, lv, body, f.lim)
			if e != nil {
				return e
			}
			if p.Type == repPQPageDataV2 && pc.n-pc.present != int(p.NumNulls) {
				return fmt.Errorf("null count")
			}
			pages++
			if !yield(pc, nil) {
				return stopDeltaLeaf1964
			}
			return nil
		})
		if err != nil && !errors.Is(err, stopDeltaLeaf1964) {
			yield(repPQpageContent{}, err)
		}
	}
}

type deltaLeaf1964 struct {
	next     func() (repPQpageContent, error, bool)
	stop     func()
	page     repPQpageContent
	row, val int
	spec     repPQcolSpec
}

func (l *deltaLeaf1964) one() (v any, more bool, err error) {
	for l.row >= l.page.n {
		if l.val != l.page.present {
			return nil, false, fmt.Errorf("unused present values")
		}
		p, e, ok := l.next()
		if e != nil || !ok {
			return nil, ok, e
		}
		l.page = p
		l.row, l.val = 0, 0
	}
	slot := l.row
	l.row++
	if l.spec.MaxDef > 0 && !l.spec.present(l.page.defs[slot]) {
		return nil, true, nil
	}
	if l.val >= l.page.vals.n {
		return nil, false, fmt.Errorf("missing logical value")
	}
	b := l.page.vals.at(l.val)
	l.val++
	switch l.spec.Phys {
	case repPQTByteArr:
		if len(b) < 4 || int64(binary.LittleEndian.Uint32(b)) != int64(len(b)-4) {
			return nil, false, fmt.Errorf("canonical text")
		}
		return string(b[4:]), true, nil
	case repPQTInt32:
		if len(b) != 4 {
			return nil, false, fmt.Errorf("int32 width")
		}
		return json.Number(strconv.FormatInt(int64(int32(binary.LittleEndian.Uint32(b))), 10)), true, nil
	case repPQTInt64:
		if len(b) != 8 {
			return nil, false, fmt.Errorf("int64 width")
		}
		return json.Number(strconv.FormatInt(int64(binary.LittleEndian.Uint64(b)), 10)), true, nil
	default:
		return nil, false, fmt.Errorf("unsupported selected leaf type")
	}
}
func deltaWalk1964(r io.ReaderAt, size int64, fields []string, emit func(map[string]any) error) (rows int64, err error) {
	f, e := repPQOpen(r, size, repStructuredParquetLimits())
	if e != nil {
		return 0, e
	}
	selected := make([]int, len(fields))
	for i, s := range fields {
		ids := []int{}
		for j, c := range f.Columns {
			if slices.Equal(c.Path, strings.Split(s, ".")) {
				ids = append(ids, j)
			}
		}
		if len(ids) != 1 || f.Columns[ids[0]].MaxRep != 0 {
			return rows, fmt.Errorf("selected leaf %q missing, repeated or ambiguous", s)
		}
		selected[i] = ids[0]
	}
	for _, rg := range f.RowGroups {
		e := func() error {
			cursors := make([]deltaLeaf1964, len(fields))
			for i, j := range selected {
				c := &rg.Chunks[j]
				col := f.Columns[j]
				if c.Col != j || c.NumValues != rg.NumRows {
					return fmt.Errorf("row group leaf geometry")
				}
				next, stop := iter.Pull2(deltaPages1964(f, r, c))
				cursors[i] = deltaLeaf1964{next: next, stop: stop, spec: repPQcolSpec{Phys: col.Phys, TypeLen: col.TypeLen, MaxDef: col.MaxDef}}
				defer stop()
			}
			for row := int64(0); row < rg.NumRows; row++ {
				v := make(map[string]any, len(fields))
				for i := range cursors {
					x, more, e := cursors[i].one()
					if e != nil || !more {
						return fmt.Errorf("selected leaf %s row %d: %v", fields[i], row, e)
					}
					v[fields[i]] = x
				}
				if e := emit(v); e != nil {
					return e
				}
				rows++
			}
			for i := range cursors {
				if _, more, e := cursors[i].one(); more || e != nil {
					return fmt.Errorf("extra selected leaf rows %s: %v", fields[i], e)
				}
			}
			return nil
		}()
		if e != nil {
			return rows, e
		}
	}
	if rows != f.NumRows {
		return rows, fmt.Errorf("footer row count")
	}
	return rows, nil
}
func TestBacklogReferenceDeltaCheckpoint1964(t *testing.T) {
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1964/data/expected.json")
	if e != nil {
		t.Fatal(e)
	}
	var cases []struct {
		Name, File, SHA256  string
		Bytes, Rows, Groups int
		Columns             []string
		Values              []map[string]any
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if e = dec.Decode(&cases); e != nil {
		t.Fatal(e)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			b, e := os.ReadFile(c.File)
			if e != nil || len(b) != c.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != c.SHA256 {
				t.Fatal("physical source identity")
			}
			r := &deltaRead1964{r: bytes.NewReader(b)}
			i := 0
			rows, e := deltaWalk1964(r, int64(len(b)), c.Columns, func(got map[string]any) error {
				if i >= len(c.Values) {
					return fmt.Errorf("extra row")
				}
				want := c.Values[i]
				i++
				a, _ := json.Marshal(got)
				z, _ := json.Marshal(want)
				if !bytes.Equal(a, z) {
					return fmt.Errorf("row %d: got %s want %s", i, a, z)
				}
				return nil
			})
			if e != nil || rows != int64(c.Rows) || i != len(c.Values) {
				t.Fatal("native exact selected leaves", rows, i, e)
			}
			if _, e := deltaWalk1964(bytes.NewReader(b), int64(len(b)), []string{"does.not.exist"}, func(map[string]any) error { return nil }); e == nil {
				t.Fatal("unknown leaf")
			}
			t.Logf("rows=%d groups=%d physical_bytes=%d selected_reader_bytes=%d selected_calls=%d selected_columns=%d exact", rows, c.Groups, len(b), r.bytes, r.calls, len(c.Columns))
		})
	}
}
