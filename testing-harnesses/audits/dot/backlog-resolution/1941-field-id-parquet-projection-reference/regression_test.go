package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// In an encapsulated Arrow Schema FlatBuffer, a field name is an offset
// to a forward string. Reorder with the existing native vector helper,
// append aligned new strings and update only the name offsets and IPC length.
func arrowRename1941(v []byte, order []int, old, new []string) ([]byte, error) {
	v, ok := pqArrowSchema(v, order, len(old))
	if !ok {
		return nil, fmt.Errorf("arrow projection")
	}
	b, e := base64.StdEncoding.DecodeString(string(v))
	if e != nil {
		return nil, e
	}
	base := 4
	if len(b) >= 8 && binary.LittleEndian.Uint32(b) == 0xffffffff {
		base = 8
	}
	if len(b) < base+4 || int(binary.LittleEndian.Uint32(b[base-4:base])) != len(b)-base {
		return nil, fmt.Errorf("arrow message size")
	}
	end := len(b)
	u32 := func(at int) int {
		if at < base || at > end-4 {
			return -1
		}
		return int(binary.LittleEndian.Uint32(b[at:]))
	}
	deref := func(at int) int {
		n := u32(at)
		if n <= 0 || at < base || n >= end-at {
			return -1
		}
		return at + n
	}
	field := func(table, id int) int {
		if table < base || table > end-4 {
			return -1
		}
		vt := table - int(int32(binary.LittleEndian.Uint32(b[table:])))
		if vt < base || vt > end-4 {
			return -1
		}
		n := int(binary.LittleEndian.Uint16(b[vt:]))
		at := vt + 4 + 2*id
		if n < 4 || at > end-2 || at+2 > vt+n {
			return -1
		}
		off := int(binary.LittleEndian.Uint16(b[at:]))
		if off <= 0 || table+off > end-4 {
			return -1
		}
		return table + off
	}
	msg := deref(base)
	typ := field(msg, 1)
	if typ < 0 || b[typ] != 1 {
		return nil, fmt.Errorf("not Arrow schema")
	}
	vec := deref(field(deref(field(msg, 2)), 1))
	if vec < 0 || u32(vec) != len(new) {
		return nil, fmt.Errorf("arrow field count")
	}
	for i, n := range new {
		slot := field(deref(vec+4+4*i), 0)
		pos := deref(slot)
		l := u32(pos)
		if pos < 0 || l < 0 || pos+4 > end || l > end-pos-4 || string(b[pos+4:pos+4+l]) != old[order[i]] {
			return nil, fmt.Errorf("arrow historical name")
		}
		if n == old[order[i]] {
			continue
		}
		for len(b)%4 != 0 {
			b = append(b, 0)
		}
		at := len(b)
		b = binary.LittleEndian.AppendUint32(b, uint32(len(n)))
		b = append(b, n...)
		b = append(b, 0)
		binary.LittleEndian.PutUint32(b[slot:slot+4], uint32(at-slot))
	}
	for len(b)%8 != 0 {
		b = append(b, 0)
	}
	binary.LittleEndian.PutUint32(b[base-4:base], uint32(len(b)-base))
	return base64.StdEncoding.AppendEncode(nil, b), nil
}
func TestBacklogReferenceFieldIDProjection1941(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1941/data"
	out := filepath.Join(dir, "output")
	if e := os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	m, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var fixtures []struct {
		Name, SHA256 string
		Bytes        int
		Missing      bool
	}
	if e = json.Unmarshal(m, &fixtures); e != nil {
		t.Fatal(e)
	}
	ids := []int64{1, 2}
	desired := []string{"descriptive_text_for_today_β", "ordinal_today"}
	for _, f := range fixtures {
		t.Run(f.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(dir, f.Name+".parquet"))
			if e != nil || len(b) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
				t.Fatal("source identity")
			}
			rd := func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(b))-n {
					return nil, io.ErrUnexpectedEOF
				}
				return b[off : off+n], nil
			}
			meta, e := pqReadMeta(int64(len(b)), rd, 0)
			if e != nil {
				t.Fatal(e)
			}
			names := map[int64]string{}
			for _, x := range meta.schema[1:] {
				kids, _ := tcGet[int64](x, 5)
				id, ok := tcGet[int64](x, 9)
				name, _ := tcGet[[]byte](x, 4)
				if kids != 0 || !ok || names[id] != "" {
					t.Fatal("requires flat unique field IDs")
				}
				names[id] = string(name)
			}
			var selectNames []string
			for _, id := range ids {
				n, ok := names[id]
				if !ok {
					if !f.Missing {
						t.Fatal("missing field ID")
					}
					t.Logf("missing actual field ID=%d; same requested name with field99 does not satisfy; no silent default inference", id)
					return
				}
				selectNames = append(selectNames, n)
			}
			if f.Missing {
				t.Fatal("wrong ID accepted")
			}
			rs, _, e := pqProject(int64(len(b)), rd, selectNames, nil)
			if e != nil {
				t.Fatal(e)
			}
			footer := rs[len(rs)-1].Data
			if len(footer) < 8 || string(footer[len(footer)-4:]) != "PAR1" {
				t.Fatal("footer literal")
			}
			raw := footer[:len(footer)-8]
			r := &tcReader{b: raw}
			fm := r.fields(0)
			if r.err != nil {
				t.Fatal(r.err)
			}
			schema, ok := fm.list(2)
			if !ok || len(schema) != 3 {
				t.Fatal("selected flat schema")
			}
			var old []string
			order := make([]int, len(ids))
			for i, x := range schema[1:] {
				n, _ := tcGet[[]byte](x, 4)
				old = append(old, string(n))
				id, _ := tcGet[int64](x, 9)
				j := slices.Index(ids, id)
				if j < 0 {
					t.Fatal("field selection")
				}
				order[j] = i
			}
			next := []*tcFields{schema[0]}
			for j, i := range order {
				x := schema[i+1]
				x.set(4, tcBinary, []byte(desired[j]))
				next = append(next, x)
			}
			fm.set(2, tcListType, tcListOf(next))
			gs, ok := fm.list(4)
			if !ok {
				t.Fatal("groups")
			}
			for _, g := range gs {
				cols, ok := g.list(1)
				if !ok || len(cols) != 2 {
					t.Fatal("columns")
				}
				var nc []*tcFields
				for j, i := range order {
					c := cols[i]
					md, ok := tcGet[*tcFields](c, 3)
					if !ok {
						t.Fatal("column metadata")
					}
					path, ok := tcGet[*tcList](md, 3)
					if !ok || path.t != tcBinary || len(path.items) != 1 || !bytes.Equal(path.items[0].([]byte), []byte(old[i])) {
						t.Fatal("flat column path")
					}
					path.items[0] = []byte(desired[j])
					nc = append(nc, c)
				}
				g.set(1, tcListType, tcListOf(nc))
				if sorts, ok := g.list(4); ok {
					for _, x := range sorts {
						n, _ := tcGet[int64](x, 1)
						j := slices.Index(order, int(n))
						if j < 0 {
							t.Fatal("sorting index")
						}
						x.set(1, tcI32, int64(j))
					}
					g.set(4, tcListType, tcListOf(sorts))
				}
			}
			if v, ok := tcGet[*tcList](fm, 7); ok {
				if len(v.items) != 2 {
					t.Fatal("column orders")
				}
				items := []any{v.items[order[0]], v.items[order[1]]}
				v.items = items
			}
			kvs, ok := fm.list(5)
			if !ok {
				t.Fatal("missing embedded schema")
			}
			arrow := false
			for _, kv := range kvs {
				k, _ := tcGet[[]byte](kv, 1)
				v, ok := tcGet[[]byte](kv, 2)
				switch string(k) {
				case "ARROW:schema":
					if !ok {
						t.Fatal("schema")
					}
					z, e := arrowRename1941(v, order, old, desired)
					if e != nil {
						t.Fatal(e)
					}
					kv.set(2, tcBinary, z)
					arrow = true
				case "pandas", "geo":
					t.Fatal("reference refuses name-dependent metadata")
				}
			}
			if !arrow {
				t.Fatal("no Arrow schema")
			}
			foot := tcAppendFields(nil, fm)
			foot = append(binary.LittleEndian.AppendUint32(foot, uint32(len(foot))), "PAR1"...)
			rs[len(rs)-1].Data = foot
			var projected []byte
			var shared, literal int64
			for _, x := range rs {
				if x.Source == nil {
					projected = append(projected, x.Data...)
					literal += int64(len(x.Data))
					continue
				}
				if *x.Source != 0 || x.Length == nil {
					t.Fatal("source")
				}
				p, e := rd(x.Offset, *x.Length)
				if e != nil {
					t.Fatal(e)
				}
				projected = append(projected, p...)
				shared += *x.Length
			}
			if e = os.WriteFile(filepath.Join(out, f.Name+".parquet"), projected, 0600); e != nil {
				t.Fatal(e)
			}
			t.Logf("case=%s selected_ids=%v historical_names=%v native shared=%d literal=%d total=%d", f.Name, ids, old, shared, literal, len(projected))
		})
	}
}
