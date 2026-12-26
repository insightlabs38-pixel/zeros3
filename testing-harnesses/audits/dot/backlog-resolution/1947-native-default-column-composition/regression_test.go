package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func footer1947(b []byte) (*tcFields, int, error) {
	if len(b) < 12 || string(b[:4]) != "PAR1" || string(b[len(b)-4:]) != "PAR1" {
		return nil, 0, fmt.Errorf("parquet magic")
	}
	n := int(binary.LittleEndian.Uint32(b[len(b)-8:]))
	at := len(b) - 8 - n
	if at < 4 {
		return nil, 0, fmt.Errorf("footer size")
	}
	r := &tcReader{b: b[at : len(b)-8]}
	m := r.fields(0)
	if r.err != nil || len(r.b) != 0 {
		return nil, 0, fmt.Errorf("footer decode %v", r.err)
	}
	return m, at, nil
}
func shift1947(f *tcFields, id int16, delta int64) {
	if n, ok := tcGet[int64](f, id); ok && n > 0 {
		f.set(id, tcI64, n+delta)
	}
}
func joinConstant1947(a, b []byte) ([]byte, error) {
	ma, za, e := footer1947(a)
	if e != nil {
		return nil, e
	}
	mb, zb, e := footer1947(b)
	if e != nil {
		return nil, e
	}
	sa, ok := ma.list(2)
	if !ok || len(sa) != 2 {
		return nil, fmt.Errorf("source flat schema")
	}
	sb, ok := mb.list(2)
	if !ok || len(sb) != 2 {
		return nil, fmt.Errorf("default flat schema")
	}
	sa[0].set(5, tcI32, int64(2))
	sa[1].set(4, tcBinary, []byte("ordinal_today"))
	ma.set(2, tcListType, tcListOf([]*tcFields{sa[0], sb[1], sa[1]}))
	ra, ok := ma.list(4)
	if !ok {
		return nil, fmt.Errorf("source row groups")
	}
	rb, ok := mb.list(4)
	if !ok || len(ra) != len(rb) {
		return nil, fmt.Errorf("row group count")
	}
	delta := int64(za - 4)
	for i, ga := range ra {
		gb := rb[i]
		na, _ := tcGet[int64](ga, 3)
		nb, _ := tcGet[int64](gb, 3)
		if na != nb {
			return nil, fmt.Errorf("row groups not aligned")
		}
		ca, ok := ga.list(1)
		if !ok || len(ca) != 1 {
			return nil, fmt.Errorf("source column")
		}
		cb, ok := gb.list(1)
		if !ok || len(cb) != 1 {
			return nil, fmt.Errorf("default column")
		}
		da, ok := tcGet[*tcFields](ca[0], 3)
		if !ok {
			return nil, fmt.Errorf("source metadata")
		}
		db, ok := tcGet[*tcFields](cb[0], 3)
		if !ok {
			return nil, fmt.Errorf("default metadata")
		}
		p, ok := tcGet[*tcList](da, 3)
		if !ok || p.t != tcBinary || len(p.items) != 1 {
			return nil, fmt.Errorf("source path")
		}
		p.items[0] = []byte("ordinal_today")
		// Constant producer deliberately has no side indexes; existing source
		// indexes remain physically at unchanged offsets and need no rewrite.
		if cb[0].index(4) >= 0 || cb[0].index(6) >= 0 || db.index(14) >= 0 {
			return nil, fmt.Errorf("unexpected default side index")
		}
		shift1947(cb[0], 2, delta)
		for _, id := range []int16{9, 10, 11} {
			shift1947(db, id, delta)
		}
		ga.set(1, tcListType, tcListOf([]*tcFields{cb[0], ca[0]}))
		for _, id := range []int16{2, 6} {
			a, ok := tcGet[int64](ga, id)
			b, ok2 := tcGet[int64](gb, id)
			if ok && ok2 {
				ga.set(id, tcI64, a+b)
			} else if id == 6 {
				ga.drop(6)
			} else {
				return nil, fmt.Errorf("missing size")
			}
		}
		ga.drop(5) // optional first file offset for interleaved physical group parts
		if sort, ok := ga.list(4); ok {
			for _, f := range sort {
				n, _ := tcGet[int64](f, 1)
				if n != 0 {
					return nil, fmt.Errorf("unexpected sort")
				}
				f.set(1, tcI32, int64(1))
			}
			ga.set(4, tcListType, tcListOf(sort))
		}
	}
	coa, ok := tcGet[*tcList](ma, 7)
	cob, ok2 := tcGet[*tcList](mb, 7)
	if ok && ok2 && len(coa.items) == 1 && len(cob.items) == 1 {
		coa.items = []any{cob.items[0], coa.items[0]}
	} else {
		ma.drop(7)
	}
	// This reference is deliberately limited to plain standard primitives
	// whose Arrow field IDs/types are already carried by the Parquet schema.
	// Do not silently keep a one-field embedded Arrow schema on a two-field file.
	if kv, ok := ma.list(5); ok {
		var kept []*tcFields
		for _, x := range kv {
			k, _ := tcGet[[]byte](x, 1)
			switch string(k) {
			case "ARROW:schema":
				continue
			default:
				return nil, fmt.Errorf("name-dependent or unknown source metadata %s", k)
			}
		}
		if len(kept) > 0 {
			ma.set(5, tcListType, tcListOf(kept))
		} else {
			ma.drop(5)
		}
	}
	out := append(bytes.Clone(a[:za]), b[4:zb]...)
	foot := tcAppendFields(nil, ma)
	out = append(out, foot...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(foot)))
	out = append(out, "PAR1"...)
	return out, nil
}
func TestBacklogReferenceDefaultProjection1947(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1947/data"
	out := filepath.Join(dir, "output")
	if e := os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "source.parquet"))
	if e != nil {
		t.Fatal(e)
	}
	r, e := os.ReadFile(filepath.Join(dir, "source.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rec struct {
		SHA256 string
		Bytes  int
	}
	if e = json.Unmarshal(r, &rec); e != nil || len(b) != rec.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != rec.SHA256 {
		t.Fatal("source")
	}
	rd := func(off, n int64) ([]byte, error) {
		if off < 0 || n < 0 || off > int64(len(b))-n {
			return nil, io.ErrUnexpectedEOF
		}
		return b[off : off+n], nil
	}
	m, e := pqReadMeta(int64(len(b)), rd, 0)
	if e != nil {
		t.Fatal(e)
	}
	var col string
	for _, s := range m.schema[1:] {
		id, _ := tcGet[int64](s, 9)
		if id == 2 {
			n, _ := tcGet[[]byte](s, 4)
			col = string(n)
		}
	}
	if col == "" || col == "default_current" {
		t.Fatal("field ID mapping")
	}
	ranges, _, e := pqProject(int64(len(b)), rd, []string{col}, nil)
	if e != nil {
		t.Fatal(e)
	}
	var a []byte
	var reused int64
	for _, r := range ranges {
		if r.Source == nil {
			a = append(a, r.Data...)
			continue
		}
		if *r.Source != 0 || r.Length == nil {
			t.Fatal("projection range")
		}
		v, e := rd(r.Offset, *r.Length)
		if e != nil {
			t.Fatal(e)
		}
		a = append(a, v...)
		reused += int64(len(v))
	}
	for _, n := range []string{"required-text", "optional-text", "optional-null-text", "required-int", "optional-null-int"} {
		d, e := os.ReadFile(filepath.Join("/tmp/zs-resume/studies/1946/data", n+".parquet"))
		if e != nil {
			t.Fatal(e)
		}
		v, e := joinConstant1947(a, d)
		if e != nil {
			t.Fatal(n, e)
		}
		if e = os.WriteFile(filepath.Join(out, n+".parquet"), v, 0600); e != nil {
			t.Fatal(e)
		}
		// Native parser independently validates the combined physical directory.
		meta, e := pqReadMeta(int64(len(v)), func(off, n int64) ([]byte, error) {
			if off < 0 || n < 0 || off > int64(len(v))-n {
				return nil, io.ErrUnexpectedEOF
			}
			return v[off : off+n], nil
		}, 0)
		if e != nil {
			t.Fatal(e)
		}
		if e = meta.check(); e != nil {
			t.Fatal(e)
		}
		t.Logf("default=%s combined=%d projected_source_bytes=%d exact_source_range_bytes=%d generated_default_file=%d", n, len(v), len(a), reused, len(d))
	}
}
