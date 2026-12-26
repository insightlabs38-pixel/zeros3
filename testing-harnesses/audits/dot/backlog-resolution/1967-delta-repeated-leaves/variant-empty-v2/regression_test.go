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
	"strings"
	"testing"
)

var stopDeltaLeaf1967 = errors.New("delta leaf stopped")

type deltaRead1967 struct {
	r            io.ReaderAt
	bytes, calls int64
}

func (r *deltaRead1967) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(b, off)
	r.bytes += int64(n)
	r.calls++
	return n, e
}
func deltaPages1967(f *repPQFile, r io.ReaderAt, c *repPQChunk) iter.Seq2[repPQpageContent, error] {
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
				if p.RepLen < 0 || p.DefLen < 0 || n > int64(len(payload)) || n > int64(p.Uncomp) || p.NumValues > 0 && ((spec.MaxRep == 0) != (p.RepLen == 0) || (spec.MaxDef == 0) != (p.DefLen == 0)) || p.NumValues == 0 && (n != 0 || p.NumRows != 0 || p.NumNulls != 0) {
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
				return stopDeltaLeaf1967
			}
			return nil
		})
		if err != nil && !errors.Is(err, stopDeltaLeaf1967) {
			yield(repPQpageContent{}, err)
		}
	}
}

func repeatedList1967(f *repPQFile, r io.ReaderAt, c *repPQChunk, n int64, listDef int) (out []any, e error) {
	col := f.Columns[c.Col]
	if col.MaxRep != 1 || col.MaxDef < listDef+1 || col.MaxDef > listDef+2 || col.Phys != repPQTByteArr {
		return nil, fmt.Errorf("unsupported list geometry")
	}
	next, stop := iter.Pull2(deltaPages1967(f, r, c))
	defer stop()
	row := int64(-1)
	var current []any
	finish := func() {
		if current == nil {
			out = append(out, nil)
		} else {
			out = append(out, current)
		}
	}
	for {
		pc, err, ok := next()
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		vi := 0
		for j := 0; j < pc.n; j++ {
			sym := int(pc.defs[j])
			rep, def := sym/(col.MaxDef+1), sym%(col.MaxDef+1)
			if rep == 0 {
				if row >= 0 {
					finish()
				}
				row++
				if row >= n {
					return nil, fmt.Errorf("extra root rows")
				}
				current = nil
				if def >= listDef {
					current = []any{}
				}
			} else if row < 0 || current == nil {
				return nil, fmt.Errorf("continuation without nonnull list")
			}
			if def <= listDef {
				if rep != 0 {
					return nil, fmt.Errorf("empty list continuation")
				}
				continue
			}
			if current == nil {
				return nil, fmt.Errorf("value under absent list")
			}
			if def == col.MaxDef {
				if vi >= pc.vals.n {
					return nil, fmt.Errorf("missing list element")
				}
				b := pc.vals.at(vi)
				vi++
				if len(b) < 4 || int64(binary.LittleEndian.Uint32(b)) != int64(len(b)-4) {
					return nil, fmt.Errorf("canonical list element")
				}
				current = append(current, string(b[4:]))
			} else {
				if col.MaxDef != listDef+2 || def != listDef+1 {
					return nil, fmt.Errorf("invalid null element geometry")
				}
				current = append(current, nil)
			}
		}
		if vi != pc.present {
			return nil, fmt.Errorf("page present list values mismatch")
		}
	}
	if row >= 0 {
		finish()
	}
	if int64(len(out)) != n {
		return nil, fmt.Errorf("root rows %d wanted %d", len(out), n)
	}
	return out, nil
}
func TestBacklogReferenceDeltaRepeated1967(t *testing.T) {
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1967/data/expected.json")
	if e != nil {
		t.Fatal(e)
	}
	var cases []struct {
		Name, File, SHA256  string
		Bytes, Rows, Groups int
		Leaves              []struct {
			Path    string
			ListDef int `json:"list_def"`
			MaxDef  int `json:"max_def"`
			MaxRep  int `json:"max_rep"`
			Values  []any
		}
	}
	if e = json.Unmarshal(raw, &cases); e != nil {
		t.Fatal(e)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			b, e := os.ReadFile(c.File)
			if e != nil || len(b) != c.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != c.SHA256 {
				t.Fatal("source identity")
			}
			r := &deltaRead1967{r: bytes.NewReader(b)}
			f, e := repPQOpen(r, int64(len(b)), repStructuredParquetLimits())
			if e != nil {
				t.Fatal(e)
			}
			for _, l := range c.Leaves {
				idx := -1
				for i, col := range f.Columns {
					if strings.Join(col.Path, ".") == l.Path {
						if idx >= 0 {
							t.Fatal("ambiguous leaf")
						}
						idx = i
					}
				}
				if idx < 0 || f.Columns[idx].MaxDef != l.MaxDef || f.Columns[idx].MaxRep != l.MaxRep {
					t.Fatal("actual schema", l.Path, f.Columns)
				}
				var got []any
				for _, rg := range f.RowGroups {
					q, e := repeatedList1967(f, r, &rg.Chunks[idx], rg.NumRows, l.ListDef)
					if e != nil {
						t.Fatal(l.Path, e)
					}
					got = append(got, q...)
				}
				a, _ := json.Marshal(got)
				z, _ := json.Marshal(l.Values)
				if !bytes.Equal(a, z) {
					t.Fatalf("actual ordered list differs %s", l.Path)
				}
			}
			t.Logf("physical=%s rows=%d groups=%d leaves=%d selected_bytes=%d exact lists", c.Name, c.Rows, c.Groups, len(c.Leaves), r.bytes)
		})
	}
}
