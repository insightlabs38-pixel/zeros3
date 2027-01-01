package main

// DF242: row-level deletes of Iceberg tables (position and equality delete files) in tables, plans, selections and the catalog.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// df242Digest hashes a decoded column as testdata/df242/expect.json has it (computed by pyarrow): N for null, V and the value's bytes.
func df242Digest(c *pqFlat) string {
	h := sha256.New()
	at := 0
	for row := range c.rows {
		v := c.value(row, &at)
		if v == nil {
			h.Write([]byte("N"))
			continue
		}
		h.Write([]byte("V"))
		if c.spec.Phys == repPQTByteArr {
			v = v[4:]
		}
		h.Write(v)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// TestDF242Columns: columns of files that other writers made (Apache parquet-testing: delta encodings, byte stream split, pages of
// version 2) decode to what pyarrow reads; a column chunk written again without some rows decodes to the rows that were kept.
func TestDF242Columns(t *testing.T) {
	var want map[string]map[string][][2]any
	mustOK(t, json.Unmarshal(must2(os.ReadFile("testdata/df242/expect.json")), &want))
	n := 0
	for name, cols := range want {
		b := must2(os.ReadFile(filepath.Join("testdata/df242", name)))
		r := bytes.NewReader(b)
		f := must2(repPQOpen(r, int64(len(b)), repStructuredParquetLimits()))
		for i, c := range f.Columns {
			exp := cols[strings.Join(c.Path, ".")]
			if exp == nil {
				continue
			}
			for g := range f.RowGroups {
				x, err := pqDecodeFlat(r, f, &f.RowGroups[g].Chunks[i])
				if err != nil {
					t.Fatalf("%s %s %d: %v", name, c.Name, g, err)
				}
				if x.rows != int(exp[g][0].(float64)) || df242Digest(x) != exp[g][1].(string) {
					t.Fatalf("%s %s %d: %d rows, other values", name, c.Name, g, x.rows)
				}
				// Written again with every third row left out, as a row group that has deletes is shown.
				keep := func(row int) bool { return row%3 != 1 }
				md, _ := tcGet[*tcFields](f.metaChunk(g, i), 3)
				chunk, nmd, err := pqFlatChunk(x, keep, md)
				mustOK(t, err)
				y := df242Reread(t, f, i, chunk, nmd)
				if y == nil {
					continue
				}
				at, bt := 0, 0
				for row, k := 0, 0; row < x.rows; row++ {
					v := x.value(row, &at)
					if !keep(row) {
						continue
					}
					if w := y.value(k, &bt); !bytes.Equal(v, w) || (v == nil) != (w == nil) {
						t.Fatalf("%s %s: row %d", name, c.Name, row)
					}
					k++
				}
				n++
			}
		}
	}
	if n < 60 {
		t.Fatalf("%d column chunks", n)
	}
}

// metaChunk is a column chunk's thrift form, out of the footer.
func (f *repPQFile) metaChunk(g, i int) *tcFields {
	r := &tcReader{b: f.Raw}
	meta := r.fields(0)
	groups, _ := meta.list(4)
	cols, _ := groups[g].list(1)
	return cols[i]
}

// df242Reread decodes a written column chunk as the only one of a file of its own.
func df242Reread(t *testing.T, f *repPQFile, i int, chunk []byte, md *tcFields) *pqFlat {
	t.Helper()
	c := f.Columns[i]
	el := &tcFields{}
	el.set(1, tcI32, int64(c.Phys))
	if c.TypeLen > 0 {
		el.set(2, tcI32, int64(c.TypeLen))
	}
	el.set(3, tcI32, map[bool]int64{true: 0, false: 1}[c.MaxDef == 0])
	el.set(4, tcBinary, []byte(c.Path[len(c.Path)-1]))
	root := &tcFields{}
	root.set(4, tcBinary, []byte("schema"))
	root.set(5, tcI32, int64(1))
	if c.MaxDef > 1 { // a leaf below optional groups: one optional column is enough here
		return nil
	}
	b := append([]byte("PAR1"), chunk...)
	md.set(9, tcI64, int64(4))
	n, _ := tcGet[int64](md, 5)
	cc := &tcFields{}
	cc.set(2, tcI64, int64(4))
	cc.set(3, tcStruct, md)
	g := &tcFields{}
	g.set(1, tcListType, &tcList{t: tcStruct, items: []any{cc}})
	g.set(2, tcI64, int64(len(chunk)))
	g.set(3, tcI64, n)
	meta := &tcFields{}
	meta.set(1, tcI32, int64(1))
	meta.set(2, tcListType, &tcList{t: tcStruct, items: []any{root, el}})
	meta.set(3, tcI64, n)
	meta.set(4, tcListType, &tcList{t: tcStruct, items: []any{g}})
	foot := tcAppendFields(nil, meta)
	b = append(append(append(b, foot...), binary.LittleEndian.AppendUint32(nil, uint32(len(foot)))...), "PAR1"...)
	r := bytes.NewReader(b)
	x := must2(repPQOpen(r, int64(len(b)), repStructuredParquetLimits()))
	y, err := pqDecodeFlat(r, x, &x.RowGroups[0].Chunks[0])
	mustOK(t, err)
	return y
}

func TestDF242Positions(t *testing.T) {
	rng := rand.New(rand.NewPCG(242, 1))
	var l []tablePosition
	for range 5000 {
		l = append(l, tablePosition{fmt.Sprintf("s3://b/data/%d.parquet", rng.IntN(7)), rng.Int64N(1 << 40)})
	}
	l = append(l, l[:100]...) // repeats are one row
	b := tableWritePositions(slices.Clone(l))
	got := must2(tableReadPositions(bytes.NewReader(b), int64(len(b)), nil))
	want := slices.Clone(l)
	slices.SortFunc(want, func(a, b tablePosition) int {
		return cmp.Or(strings.Compare(a.path, b.path), cmp.Compare(a.pos, b.pos))
	})
	want = slices.Compact(want)
	if !slices.Equal(got, want) {
		t.Fatalf("%d of %d", len(got), len(want))
	}
	one := must2(tableReadPositions(bytes.NewReader(b), int64(len(b)), func(p string) bool { return p == "s3://b/data/3.parquet" }))
	if len(one) == 0 || slices.ContainsFunc(one, func(p tablePosition) bool { return p.path != "s3://b/data/3.parquet" }) {
		t.Fatal(len(one))
	}
	info := must2(pqRead(int64(len(b)), func(off, n int64) ([]byte, error) { return b[off : off+n], nil }))
	if fp := tableDelColumn(info, tableDelPath, ""); fp == nil || !fp.required || fp.typ.kind != "string" || info.rows != int64(len(want)) {
		t.Fatalf("%+v", info)
	}
	if b := tableWritePositions(nil); len(must2(tableReadPositions(bytes.NewReader(b), int64(len(b)), nil))) != 0 {
		t.Fatal("empty")
	}
}

// df242Rows is a data file of the selection tests: id, cat, v; v is null in every row that nullEvery divides.
type df242Rows struct {
	start, n  int64
	groups    int
	cat       string
	nullEvery int64
}

func (d df242Rows) v(id int64) (int32, bool) {
	return int32(id % 97), d.nullEvery == 0 || id%d.nullEvery != 0
}

// bytes writes the file: real pages, as pqFlatChunk writes them, and field numbers 1 to 3.
func (d df242Rows) bytes() []byte {
	el := func(name string, phys, conv, id int64, required bool) *tcFields {
		f := &tcFields{}
		f.set(1, tcI32, phys)
		f.set(3, tcI32, map[bool]int64{true: 0, false: 1}[required])
		f.set(4, tcBinary, []byte(name))
		if conv >= 0 {
			f.set(6, tcI32, conv)
		}
		f.set(9, tcI32, id)
		return f
	}
	root := &tcFields{}
	root.set(4, tcBinary, []byte("schema"))
	root.set(5, tcI32, int64(3))
	schema := []any{root, el("id", repPQTInt64, -1, 1, true), el("cat", repPQTByteArr, 0, 2, false), el("v", repPQTInt32, -1, 3, false)}
	out := []byte("PAR1")
	var groups []any
	per := (d.n + int64(d.groups) - 1) / int64(d.groups)
	for lo := d.start; lo < d.start+d.n; lo += per {
		hi := min(d.start+d.n, lo+per)
		cols := []*pqFlat{{spec: repPQcolSpec{Phys: repPQTInt64}}, {spec: repPQcolSpec{Phys: repPQTByteArr, MaxDef: 1}}, {spec: repPQcolSpec{Phys: repPQTInt32, MaxDef: 1}}}
		for _, c := range cols {
			c.vals = repPQnewRecs(c.spec)
		}
		for id := lo; id < hi; id++ {
			cols[0].vals.add(binary.LittleEndian.AppendUint64(nil, uint64(id)))
			cols[1].defs = append(cols[1].defs, 1)
			cols[1].vals.add(append(binary.LittleEndian.AppendUint32(nil, uint32(len(d.cat))), d.cat...))
			v, ok := d.v(id)
			cols[2].defs = append(cols[2].defs, uint8(b2i(ok)))
			if ok {
				cols[2].vals.add(binary.LittleEndian.AppendUint32(nil, uint32(v)))
			}
			for _, c := range cols {
				c.rows = int(id - lo + 1)
			}
		}
		var chunks []any
		start := int64(len(out))
		for k, c := range cols {
			md := &tcFields{}
			md.set(1, tcI32, int64(c.spec.Phys))
			md.set(3, tcListType, &tcList{t: tcBinary, items: []any{[]byte([]string{"id", "cat", "v"}[k])}})
			b, nmd, _ := pqFlatChunk(c, func(int) bool { return true }, md)
			nmd.set(9, tcI64, int64(len(out)))
			st := &tcFields{}
			switch k {
			case 0:
				st.set(5, tcBinary, binary.LittleEndian.AppendUint64(nil, uint64(hi-1)))
				st.set(6, tcBinary, binary.LittleEndian.AppendUint64(nil, uint64(lo)))
			case 1:
				st.set(3, tcI64, int64(0))
				st.set(5, tcBinary, []byte(d.cat))
				st.set(6, tcBinary, []byte(d.cat))
			}
			nmd.set(12, tcStruct, st)
			cc := &tcFields{}
			cc.set(2, tcI64, int64(len(out)))
			cc.set(3, tcStruct, nmd)
			chunks = append(chunks, cc)
			out = append(out, b...)
		}
		g := &tcFields{}
		g.set(1, tcListType, &tcList{t: tcStruct, items: chunks})
		g.set(2, tcI64, int64(len(out))-start)
		g.set(3, tcI64, hi-lo)
		groups = append(groups, g)
	}
	order := &tcFields{}
	order.set(1, tcStruct, &tcFields{})
	meta := &tcFields{}
	meta.set(1, tcI32, int64(1))
	meta.set(2, tcListType, &tcList{t: tcStruct, items: schema})
	meta.set(3, tcI64, d.n)
	meta.set(4, tcListType, &tcList{t: tcStruct, items: groups})
	meta.set(7, tcListType, &tcList{t: tcStruct, items: []any{order, order, order}})
	foot := tcAppendFields(nil, meta)
	return append(append(append(out, foot...), binary.LittleEndian.AppendUint32(nil, uint32(len(foot)))...), "PAR1"...)
}

// df242Equality writes an equality delete file of one column (of field id), with these values (nil: null).
func df242Equality(name string, phys int64, id int64, vals [][]byte) []byte {
	c := &pqFlat{spec: repPQcolSpec{Phys: int(phys), MaxDef: 1}}
	c.vals = repPQnewRecs(c.spec)
	for _, v := range vals {
		c.defs = append(c.defs, uint8(b2i(v != nil)))
		if v != nil {
			if phys == repPQTByteArr {
				v = append(binary.LittleEndian.AppendUint32(nil, uint32(len(v))), v...)
			}
			c.vals.add(v)
		}
		c.rows++
	}
	md := &tcFields{}
	md.set(1, tcI32, phys)
	md.set(3, tcListType, &tcList{t: tcBinary, items: []any{[]byte(name)}})
	b, nmd, _ := pqFlatChunk(c, func(int) bool { return true }, md)
	nmd.set(9, tcI64, int64(4))
	cc := &tcFields{}
	cc.set(2, tcI64, int64(4))
	cc.set(3, tcStruct, nmd)
	el := &tcFields{}
	el.set(1, tcI32, phys)
	el.set(3, tcI32, int64(1))
	el.set(4, tcBinary, []byte(name))
	if phys == repPQTByteArr {
		el.set(6, tcI32, int64(0))
	}
	el.set(9, tcI32, id)
	root := &tcFields{}
	root.set(4, tcBinary, []byte("schema"))
	root.set(5, tcI32, int64(1))
	g := &tcFields{}
	g.set(1, tcListType, &tcList{t: tcStruct, items: []any{cc}})
	g.set(2, tcI64, int64(len(b)))
	g.set(3, tcI64, int64(len(vals)))
	meta := &tcFields{}
	meta.set(1, tcI32, int64(1))
	meta.set(2, tcListType, &tcList{t: tcStruct, items: []any{root, el}})
	meta.set(3, tcI64, int64(len(vals)))
	meta.set(4, tcListType, &tcList{t: tcStruct, items: []any{g}})
	foot := tcAppendFields(nil, meta)
	out := append([]byte("PAR1"), b...)
	return append(append(append(out, foot...), binary.LittleEndian.AppendUint32(nil, uint32(len(foot)))...), "PAR1"...)
}

func df242Long(v int64) []byte { return binary.LittleEndian.AppendUint64(nil, uint64(v)) }

// df242Table is a table of files of df242Rows, partitioned by cat, with a file in each of the cats a, b and c.
func df242Table(t *testing.T, s *Store, files ...df242Rows) (string, map[string]df242Rows) {
	t.Helper()
	mustOK(t, s.CreateBucket("in"))
	var adds []TableAdd
	for i, f := range files {
		adds = append(adds, df212Put(t, s, "in", fmt.Sprintf("f%d.parquet", i), f.bytes()))
	}
	r := df212Do(t, s, TableChange{Create: true, Add: adds, Partition: &[]TablePartition{{Column: "cat", Transform: "identity"}}})
	scan := must2(s.TableScan(r.Table, TableScanOptions{}))
	by := map[string]df242Rows{}
	for _, f := range scan.Files {
		for _, d := range files {
			if f.Partition["cat"] != nil && *f.Partition["cat"] == d.cat && f.Records == d.n {
				by[f.entry.path] = d
			}
		}
	}
	if len(by) != len(files) {
		t.Fatalf("%d of %d files found", len(by), len(files))
	}
	return r.Table, by
}

// df242Live are the rows of a state as a reader that applies the deletes of the plan has them, by id.
func df242Live(t *testing.T, s *Store, id string, opt TableScanOptions, by map[string]df242Rows) map[int64]bool {
	t.Helper()
	scan := must2(s.TableScan(id, opt))
	v := must2(s.tableOpen(id, opt.Generation))
	defer v.close()
	out := map[int64]bool{}
	for _, f := range scan.Files {
		d := by[f.entry.path]
		gone := map[int64]bool{}
		for _, x := range f.Deletes {
			b := must2(v.read(x.Path))
			if x.Content == "position" {
				for _, p := range must2(tableReadPositions(bytes.NewReader(b), int64(len(b)), func(p string) bool { return p == f.entry.path })) {
					gone[p.pos] = true
				}
				continue
			}
			r := bytes.NewReader(b)
			pf := must2(repPQOpen(r, int64(len(b)), repStructuredParquetLimits()))
			c := must2(pqDecodeFlat(r, pf, &pf.RowGroups[0].Chunks[0]))
			at := 0
			for row := range c.rows {
				val := c.value(row, &at)
				for k := range d.n {
					idv := d.start + k
					switch x.Equality[0] {
					case 1:
						if val != nil && int64(binary.LittleEndian.Uint64(val)) == idv {
							gone[k] = true
						}
					case 3:
						w, ok := d.v(idv)
						if val == nil && !ok || val != nil && ok && int32(binary.LittleEndian.Uint32(val)) == w {
							gone[k] = true
						}
					}
				}
			}
		}
		for k := range d.n {
			if !gone[k] {
				out[d.start+k] = true
			}
		}
	}
	return out
}

// TestDF242Deletes: delete files that a native change adds, proven, planned by Iceberg's rules, and kept through removals, expiry and forks.
func TestDF242Deletes(t *testing.T) {
	s := df163Open(t, t.TempDir())
	ctx := context.Background()
	a, b, c := df242Rows{0, 1000, 3, "a", 0}, df242Rows{1000, 1000, 3, "b", 7}, df242Rows{2000, 500, 2, "c", 0}
	id, by := df242Table(t, s, a, b, c)
	addr := map[string]string{}
	for p, d := range by {
		addr[d.cat] = p
	}
	put := func(key string, b []byte) ComposeSource {
		df212Put(t, s, "in", key, b)
		return ComposeSource{Bucket: "in", Key: key}
	}
	pos := func(key string, l ...tablePosition) TableAddDelete {
		return TableAddDelete{From: put(key, tableWritePositions(l))}
	}
	try := func(x TableChange) error { _, err := s.TableChange(ctx, x); return err }
	// Refused: a file of no table, files of two partitions, a file of the branch that the same change removes, deletes not in order.
	if err := try(TableChange{Table: id, AddDeletes: []TableAddDelete{pos("p0", tablePosition{"s3://other/x.parquet", 1})}}); !isConflict(err) {
		t.Fatal(err)
	}
	if err := try(TableChange{Table: id, AddDeletes: []TableAddDelete{pos("p1", tablePosition{addr["a"], 1}, tablePosition{addr["b"], 1})}}); err == nil || !strings.Contains(err.Error(), "more than one partition") {
		t.Fatal(err)
	}
	rel, _ := strings.CutPrefix(addr["c"], tableLocation(id)+"/")
	if err := try(TableChange{Table: id, Remove: []string{rel}, AddDeletes: []TableAddDelete{pos("p2", tablePosition{addr["c"], 1})}}); !isConflict(err) || !strings.Contains(err.Error(), "which the change removes") {
		t.Fatal(err)
	}
	// Positions of a, two files of them; values of b (v, nulls among them), and of all (id, an unpartitioned specification is global).
	r := df212Do(t, s, TableChange{Table: id, AddDeletes: []TableAddDelete{
		pos("p3", tablePosition{addr["a"], 0}, tablePosition{addr["a"], 5}, tablePosition{addr["a"], 999}),
		pos("p4", tablePosition{addr["a"], 400}, tablePosition{addr["a"], 401}, tablePosition{addr["a"], 401}),
		{From: put("e1", df242Equality("v", repPQTInt32, 3, [][]byte{binary.LittleEndian.AppendUint32(nil, 5), nil})), Equality: []string{"v"}, Partition: map[string]*string{"cat": ptr("b")}},
	}})
	if r.DeletesAdded != 3 || r.Snapshot == 0 {
		t.Fatalf("%+v", r)
	}
	scan := must2(s.TableScan(id, TableScanOptions{}))
	for _, f := range scan.Files {
		want := map[string]int{"a": 2, "b": 1, "c": 0}[*f.Partition["cat"]]
		if len(f.Deletes) != want {
			t.Fatalf("%s has %d deletes, want %d", f.Path, len(f.Deletes), want)
		}
	}
	live := df242Live(t, s, id, TableScanOptions{}, by)
	for k := range int64(2500) {
		w, ok := b.v(k)
		gone := k == 0 || k == 5 || k == 999 || k == 400 || k == 401 || k >= 1000 && k < 2000 && (!ok || w == 5)
		if live[k] == gone {
			t.Fatalf("row %d: live %v", k, live[k])
		}
	}
	v := must2(s.tableOpen(id, 0))
	if spec := v.meta.spec(v.meta.DefaultSpec); len(spec.Fields) != 1 {
		t.Fatal(spec)
	}
	sum := v.meta.snapshot(r.Snapshot).Summary
	v.close()
	if sum["total-delete-files"] != "3" || sum["total-position-deletes"] != "5" || sum["total-equality-deletes"] != "2" || sum["added-delete-files"] != "3" {
		t.Fatalf("%v", sum)
	}
	// A data file that comes later is older than none of them: positions name files, values apply to older ones only.
	d := df242Rows{3000, 100, 1, "b", 0}
	r2 := df212Do(t, s, TableChange{Table: id, Add: []TableAdd{df212Put(t, s, "in", "f9.parquet", d.bytes())}})
	for _, f := range must2(s.TableScan(id, TableScanOptions{})).Files {
		if f.Seq == r2.Seq && len(f.Deletes) != 0 {
			t.Fatalf("the new file has deletes: %+v", f.Deletes)
		}
		if f.Seq != r2.Seq {
			by[f.entry.path] = by[f.entry.path]
		} else {
			by[f.entry.path] = d
		}
	}
	// The state before stays as it was.
	if old := df242Live(t, s, id, TableScanOptions{Snapshot: r.Snapshot}, by); len(old) != len(live) {
		t.Fatalf("%d rows, want %d", len(old), len(live))
	}
	ck := must2(s.TableCheck(id, 0, true))
	if len(ck.Problems)+len(ck.Unused) > 0 || ck.Footers < 7 {
		t.Fatalf("%+v", ck)
	}
	// Removing a goes with its deletes of one file each: p4 names a only. p3 too.
	rel, _ = strings.CutPrefix(addr["a"], tableLocation(id)+"/")
	r3 := df212Do(t, s, TableChange{Table: id, Remove: []string{rel}})
	if r3.Removed != 1 || r3.DeletesRemoved != 2 {
		t.Fatalf("%+v", r3)
	}
	if n := must2(s.TableScan(id, TableScanOptions{})).Plan.DeleteFiles; n != 1 {
		t.Fatalf("%d deletes", n)
	}
	// A fork names the data files at its own address, in its position deletes too.
	f := must2(s.TableFork(ctx, id, r2.Generation))
	fby := map[string]df242Rows{}
	for p, d := range by {
		fby[strings.Replace(p, tableLocation(id), tableLocation(f.Table), 1)] = d
	}
	then := df242Live(t, s, id, TableScanOptions{Generation: r2.Generation}, by)
	if got := df242Live(t, s, f.Table, TableScanOptions{}, fby); len(got) != len(then) || len(then) != len(live)+100 || !got[1] || got[5] {
		t.Fatalf("the fork has %d rows, want %d", len(got), len(then))
	}
	fv := must2(s.tableOpen(f.Table, 0))
	for _, x := range must2(s.TableScan(f.Table, TableScanOptions{})).Files {
		for _, del := range x.Deletes {
			if b := must2(fv.read(del.Path)); bytes.Contains(b, []byte(id)) {
				t.Fatalf("%s names the first table", del.Path)
			}
		}
	}
	fv.close()
	if ck := must2(s.TableCheck(f.Table, 0, true)); len(ck.Problems)+len(ck.Unused) > 0 {
		t.Fatalf("%+v", ck)
	}
	// Expiry takes the delete files that only expired snapshots name.
	r4 := df212Do(t, s, TableChange{Table: id, Expire: &TableExpire{}})
	if r4.FilesDeleted < 3 {
		t.Fatalf("%+v", r4)
	}
	if ck := must2(s.TableCheck(id, 0, true)); len(ck.Problems)+len(ck.Unused) > 0 {
		t.Fatalf("%+v", ck)
	}
}

// TestDF242Rules: which delete files a scan plans for a data file, by sequence number, partition, referenced file and the bounds of file_path.
func TestDF242Rules(t *testing.T) {
	pa, pb := [][]byte{[]byte("a")}, [][]byte{[]byte("b")}
	data := func(path string, seq int64, part [][]byte) *tableFile {
		return &tableFile{path: path, seq: seq, part: part}
	}
	pos := func(name string, seq int64, part [][]byte, ref string, paths ...string) *tableFile {
		f := &tableFile{path: name, content: 1, seq: seq, part: part, ref: ref}
		if len(paths) > 0 {
			f.lower, f.upper = []iceBound{{tableDelPath, []byte(paths[0])}}, []iceBound{{tableDelPath, []byte(paths[len(paths)-1])}}
		}
		return f
	}
	eq := func(name string, seq int64, part [][]byte) *tableFile {
		return &tableFile{path: name, content: 2, seq: seq, part: part, eq: []int{1}}
	}
	ix := &tableDeleteIndex{pos: map[string][]*tableFile{}, eq: map[string][]*tableFile{}}
	for _, f := range []*tableFile{
		pos("ref", 5, pa, "d/a2"),                  // names d/a2 only; no bounds, as some writers leave them out
		pos("wide", 5, pa, "", "d/a1", "d/a3"),     // d/a1 to d/a3
		pos("bounded", 5, pa, "", "d/a4", "d/a4x"), // d/a4 to d/a4x
		pos("other", 5, pb, "", "d/a1", "d/a9"),    // of another partition
	} {
		k := tableDeleteKey(0, f.part)
		ix.pos[k] = append(ix.pos[k], f)
	}
	ix.eq[tableDeleteKey(0, pa)] = []*tableFile{eq("eq5", 5, pa)}
	ix.global = []*tableFile{eq("all7", 7, nil)}
	for _, c := range []struct {
		d    *tableFile
		want string
	}{
		{data("d/a1", 4, pa), "wide eq5 all7"},
		{data("d/a2", 5, pa), "ref wide all7"}, // the same sequence number: positions, not values
		{data("d/a2", 6, pa), "all7"},          // a later file: neither
		{data("d/a3", 7, pa), ""},
		{data("d/a4", 1, pa), "bounded eq5 all7"},
		{data("d/a4x5", 1, pa), "bounded eq5 all7"}, // a cut upper bound holds what begins with it
		{data("d/a5", 1, pa), "eq5 all7"},
		{data("d/a0", 1, pa), "eq5 all7"},
		{data("d/a2", 1, pb), "other all7"},
	} {
		var got []string
		for _, g := range ix.apply(0, c.d) {
			got = append(got, g.path)
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s at %d in %s: %q, want %q", c.d.path, c.d.seq, c.d.part[0], got, c.want)
		}
	}
}

func isConflict(err error) bool { return errors.Is(err, errTableConflict) }

// TestDF242Selection: a selection of a table shows its rows without those that its deletes delete, and no others less.
func TestDF242Selection(t *testing.T) {
	s := df163Open(t, t.TempDir())
	a, b := df242Rows{0, 3000, 4, "a", 0}, df242Rows{3000, 3000, 3, "b", 11}
	id, by := df242Table(t, s, a, b)
	var at [2]string
	for p, d := range by {
		at[b2i(d.cat == "b")] = p
	}
	var l []tablePosition
	for k := int64(0); k < 3000; k++ {
		if k%5 == 0 || k >= 1500 && k < 2250 { // the second row group whole, of the third the first half
			l = append(l, tablePosition{at[0], k})
		}
	}
	df212Put(t, s, "in", "p", tableWritePositions(l))
	df212Put(t, s, "in", "e", df242Equality("v", repPQTInt32, 3, [][]byte{binary.LittleEndian.AppendUint32(nil, 40), nil}))
	df212Do(t, s, TableChange{Table: id, AddDeletes: []TableAddDelete{{From: ComposeSource{Bucket: "in", Key: "p"}},
		{From: ComposeSource{Bucket: "in", Key: "e"}, Equality: []string{"v"}, Partition: map[string]*string{"cat": ptr("b")}}}})
	live := df242Live(t, s, id, TableScanOptions{}, by)
	for _, where := range []string{"", "v < 50", "id >= 1400 AND id < 2400", "v IS NULL", "id = 4000"} {
		view := must2(s.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), TTL: 60, Members: []ViewMember{{Name: "t", Kind: "tree", ID: id}}, Select: map[string]TableSelect{"t": {Where: where, Columns: []string{"id", "v"}}}}, nil))
		got := map[int64]bool{}
		sel := view.Members[0].Selected
		for _, f := range df242ViewFiles(t, s, view) {
			r := bytes.NewReader(f)
			pf := must2(repPQOpen(r, int64(len(f)), repStructuredParquetLimits()))
			total := int64(0)
			for g := range pf.RowGroups {
				c := must2(pqDecodeFlat(r, pf, &pf.RowGroups[g].Chunks[0]))
				// Every column has the rows that the row group says, and the file those of its row groups.
				for i := range pf.RowGroups[g].Chunks {
					if x := must2(pqDecodeFlat(r, pf, &pf.RowGroups[g].Chunks[i])); int64(x.rows) != pf.RowGroups[g].NumRows {
						t.Fatalf("%q: row group %d says %d rows, column %d has %d", where, g, pf.RowGroups[g].NumRows, i, x.rows)
					}
				}
				total += pf.RowGroups[g].NumRows
				k := 0
				for row := range c.rows {
					got[int64(binary.LittleEndian.Uint64(c.value(row, &k)))] = true
				}
			}
			if total != pf.NumRows {
				t.Fatalf("%q: the file says %d rows, its row groups %d", where, pf.NumRows, total)
			}
		}
		for k := range int64(6000) {
			d := a
			if k >= 3000 {
				d = b
			}
			w, ok := d.v(k)
			match := where == "" || where == "v < 50" && ok && w < 50 || where == "id >= 1400 AND id < 2400" && k >= 1400 && k < 2400 || where == "v IS NULL" && !ok || where == "id = 4000" && k == 4000
			if match && live[k] && !got[k] || got[k] && !live[k] {
				t.Fatalf("%q: row %d: live %v, shown %v (%+v)", where, k, live[k], got[k], sel)
			}
		}
		if where == "" && (sel.DeletedGroups != 1 || sel.Rewritten == 0) {
			t.Fatalf("%+v", sel)
		}
		mustOK(t, s.ViewEnd(view.View, nil))
	}
}

// df242ViewFiles reads every Parquet file that a view shows, as an S3 client does.
func df242ViewFiles(t *testing.T, s *Store, v *ViewResult) (out [][]byte) {
	t.Helper()
	c := s.viewClient()
	_, list, err := c.signAndDo(context.Background(), "GET", "/"+v.Bucket+"?list-type=2", nil, nil)
	mustOK(t, err)
	for _, m := range regexp.MustCompile(`<Key>([^<]*)</Key>`).FindAllSubmatch(list, -1) {
		if !bytes.HasSuffix(m[1], []byte(".parquet")) {
			continue
		}
		resp, b, err := c.signAndDo(context.Background(), "GET", "/"+v.Bucket+"/"+string(m[1]), nil, nil)
		mustOK(t, err)
		if resp.StatusCode != 200 {
			t.Fatalf("%s: %d", m[1], resp.StatusCode)
		}
		out = append(out, b)
	}
	if len(out) == 0 {
		t.Fatalf("no files: %s", list)
	}
	return out
}

// TestDF242Catalog: a writer of the catalog adds position deletes (one of them of a file that an earlier snapshot of the same commit brought),
// is refused a partition that its deletes' data files do not have, and expires snapshots once each; what it expired stays for one change.
func TestDF242Catalog(t *testing.T) {
	rng := rand.New(rand.NewPCG(242, 2))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("wh"))
	type M = map[string]any
	call := func(method, path string, body any, want int) M {
		t.Helper()
		var b []byte
		if body != nil {
			b = must2(json.Marshal(body))
		}
		resp, data, err := cfg.signAndDo(context.Background(), method, zeros3IcebergPrefix+path, b, nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d %s, want %d", method, path, resp.StatusCode, data, want)
		}
		out := M{}
		json.Unmarshal(data, &out)
		return out
	}
	names := [4]string{"id", "at", "city", "v"}
	schema := M{"type": "struct", "schema-id": 0, "fields": []M{{"id": 1, "name": "id", "required": true, "type": "long"}, {"id": 2, "name": "at", "required": false, "type": "timestamptz"},
		{"id": 3, "name": "city", "required": false, "type": "string"}, {"id": 4, "name": "v", "required": false, "type": "int"}}}
	create := M{"name": "u", "schema": schema, "stage-create": true, "partition-spec": M{"spec-id": 0, "fields": []M{{"source-id": 2, "field-id": 1000, "name": "d", "transform": "day"}}}}
	staged := call("POST", "wh/namespaces/n/tables", create, 200)["metadata"].(M)
	id, stage := staged["table-uuid"].(string), staged["location"].(string)
	var sch iceSchema
	mustOK(t, json.Unmarshal(must2(json.Marshal(schema)), &sch))
	spec := &iceSpec{Fields: []icePart{{2, 1000, "d", "day"}}}
	types := []*iceType{iceDate}
	put := func(name string, b []byte) string {
		df212Put(t, s, "wh", strings.TrimPrefix(stage, "s3://wh/")+"/"+name, b)
		return stage + "/" + name
	}
	n := 0
	file := func(day int64) tableFile {
		n++
		d := df212Data{rows: int64(10 * n), day: df212Day0 + day, lo: int64(n), hi: int64(n), city: "Ulm", names: names, ids: true}
		b := d.bytes(rng)
		return tableFile{status: tableAdded, path: put(fmt.Sprintf("data/%d.parquet", n), b), format: "PARQUET", part: [][]byte{df212Int(df212Day0 + day)}, rows: d.rows, size: int64(len(b)), sort: -1}
	}
	posFile := func(day int64, l ...tablePosition) tableFile {
		n++
		b := tableWritePositions(l)
		return tableFile{status: tableAdded, content: 1, path: put(fmt.Sprintf("data/del-%d.parquet", n), b), format: "PARQUET", part: [][]byte{df212Int(df212Day0 + day)}, rows: int64(len(l)), size: int64(len(b)), sort: -1}
	}
	manifest := func(snap, seq int64, files ...tableFile) tableManifest {
		m := tableManifest{spec: 0, snap: snap, seq: seq, minSeq: seq, content: map[bool]int{true: 1}[len(files) > 0 && files[0].content != 0]}
		for i := range files {
			files[i].snap, files[i].seq, files[i].fsq = snap, seq, seq
		}
		m.count(files, types)
		b := tableEncodeLeaf(files, &sch, spec, types)
		n++
		m.path, m.length = put(fmt.Sprintf("metadata/m%d.avro", n), b), int64(len(b))
		return m
	}
	snapshot := func(snap, parent, seq int64, op string, l ...tableManifest) M {
		x := M{"snapshot-id": snap, "sequence-number": seq, "timestamp-ms": time.Now().UnixMilli(), "summary": M{"operation": op}, "schema-id": 0,
			"manifest-list": put(fmt.Sprintf("metadata/snap-%d.avro", snap), tableEncodeList(l, snap, parent, seq))}
		if parent != 0 {
			x["parent-snapshot-id"] = parent
		}
		return M{"action": "add-snapshot", "snapshot": x}
	}
	ref := func(snap int64) M {
		return M{"action": "set-snapshot-ref", "ref-name": "main", "type": "branch", "snapshot-id": snap}
	}
	a, b := file(0), file(1)
	call("POST", "wh/namespaces/n/tables/u", M{"requirements": []M{{"type": "assert-create"}}, "updates": []M{{"action": "assign-uuid", "uuid": id}, {"action": "upgrade-format-version", "format-version": 2},
		{"action": "add-schema", "schema": schema}, {"action": "set-current-schema", "schema-id": -1}, {"action": "add-spec", "spec": create["partition-spec"]}, {"action": "set-default-spec", "spec-id": -1},
		{"action": "set-location", "location": stage}, snapshot(11, 0, 1, "append", manifest(11, 1, a, b)), ref(11)}}, 200)
	v := must2(s.tableOpen(id, 0))
	rows := must2(v.manifests(v.meta.snapshot(11)))
	kept := slices.Clone(must2(v.leaf(&rows[0])).files) // the leaf is shared
	v.close()
	for i := range kept {
		kept[i].status = tableKept
	}
	inA := slices.IndexFunc(kept, func(f tableFile) bool { return iceInt(f.part[0]) == df212Day0 })
	// Snapshot 12 brings c; 13 deletes positions of a (in the table) and of c (still under the writer's name).
	c := file(0)
	p1 := posFile(0, tablePosition{kept[inA].path, 1}, tablePosition{c.path, 2}, tablePosition{c.path, 3})
	lie := posFile(1, tablePosition{kept[inA].path, 4})
	c2 := c
	c2.status = tableKept
	base := manifest(12, 2, append(slices.Clone(kept), c)...)
	commit := func(dels tableFile, code int) M {
		return call("POST", "wh/namespaces/n/tables/u", M{"requirements": []M{{"type": "assert-ref-snapshot-id", "ref": "main", "snapshot-id": 11}},
			"updates": []M{snapshot(12, 11, 2, "append", base), snapshot(13, 12, 3, "delete", manifest(13, 2, append(slices.Clone(kept), c2)...), manifest(13, 3, dels)), ref(13)}}, code)
	}
	commit(lie, 400) // its partition is another
	dv := posFile(0, tablePosition{kept[inA].path, 1})
	dv.format = "PUFFIN"
	if m := commit(dv, 400); !strings.Contains(fmt.Sprint(m), "deletion vector") { // of format version 3
		t.Fatal(m)
	}
	commit(p1, 200)
	scan := must2(s.TableScan(id, TableScanOptions{}))
	got := map[string]int{}
	for _, f := range scan.Files {
		got[f.Path] = len(f.Deletes)
		for _, d := range f.Deletes {
			if b := must2(s.tableReadFile(id, d.Path)); bytes.Contains(b, []byte(stage)) {
				t.Fatalf("%s names the writer's files", d.Path)
			}
		}
	}
	if scan.Plan.DeleteFiles != 2 || len(got) != 3 {
		t.Fatalf("%+v %v", scan.Plan, got)
	}
	ck := must2(s.TableCheck(id, 0, true))
	if len(ck.Problems)+len(ck.Unused) > 0 {
		t.Fatalf("%+v", ck)
	}
	// Expiry by the writer, once for each snapshot: both go, their lists and manifests stay until the next change.
	call("POST", "wh/namespaces/n/tables/u", M{"requirements": []M{}, "updates": []M{{"action": "remove-snapshots", "snapshot-ids": []int64{11}}, {"action": "remove-snapshots", "snapshot-ids": []int64{12}}}}, 200)
	v = must2(s.tableOpen(id, 0))
	left, later := len(v.meta.Snapshots), v.meta.Properties[tableExpired]
	v.close()
	if left != 1 || later == "" {
		t.Fatalf("%d snapshots, %q", left, later)
	}
	if ck := must2(s.TableCheck(id, 0, true)); len(ck.Problems)+len(ck.Unused) > 0 {
		t.Fatalf("%+v", ck)
	}
	d := file(2)
	call("POST", "wh/namespaces/n/tables/u", M{"requirements": []M{{"type": "assert-ref-snapshot-id", "ref": "main", "snapshot-id": 13}},
		"updates": []M{snapshot(14, 13, 4, "append", manifest(14, 4, d)), ref(14)}}, 200)
	v = must2(s.tableOpen(id, 0))
	later = v.meta.Properties[tableExpired]
	v.close()
	if ck := must2(s.TableCheck(id, 0, true)); later != "" || len(ck.Problems)+len(ck.Unused) > 0 {
		t.Fatalf("%q %+v", later, ck)
	}
	// A table in a namespace of two levels is none: so Spark finds a table's metadata tables.
	call("GET", "wh/namespaces/n%1Fu/tables/files", nil, 404)
}

// tableReadFile reads a file of a table's newest generation.
func (s *Store) tableReadFile(id, rel string) ([]byte, error) {
	v, err := s.tableOpen(id, 0)
	if err != nil {
		return nil, err
	}
	defer v.close()
	return v.read(rel)
}

// TestDF242Signing: Iceberg's Java signer sends the body's digest in base64, and encodes a path twice.
func TestDF242Signing(t *testing.T) {
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("wh"))
	send := func(method, path, body string, b64, twice bool, sent string) int {
		req := must2(http.NewRequest(method, cfg.Endpoint+path, strings.NewReader(sent)))
		now := time.Now().UTC()
		date, day := now.Format("20060102T150405Z"), now.Format("20060102")
		sum := sha256.Sum256([]byte(body))
		head := hex.EncodeToString(sum[:])
		if b64 {
			head = base64.StdEncoding.EncodeToString(sum[:])
		}
		req.Header.Set("X-Amz-Date", date)
		req.Header.Set("X-Amz-Content-Sha256", head)
		uri := req.URL.EscapedPath()
		if twice {
			uri = strings.ReplaceAll(uri, "%", "%25")
		}
		mac := func(k []byte, x string) []byte { h := hmac.New(sha256.New, k); h.Write([]byte(x)); return h.Sum(nil) }
		canonical := fmt.Sprintf("%s\n%s\n\nhost:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n\nhost;x-amz-content-sha256;x-amz-date\n%x", method, uri, req.URL.Host, head, date, sum)
		scope := day + "/" + cfg.Region + "/s3/aws4_request"
		csum := sha256.Sum256([]byte(canonical))
		k := mac(mac(mac(mac([]byte("AWS4"+cfg.Creds.SecretAccessKey), day), cfg.Region), "s3"), "aws4_request")
		req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=%x", cfg.Creds.AccessKeyID, scope, mac(k, fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%x", date, scope, csum))))
		resp := must2(http.DefaultClient.Do(req))
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return resp.StatusCode
	}
	ns := zeros3IcebergPrefix + "wh/namespaces"
	for _, c := range []struct {
		method, path, body, sent string
		b64, twice               bool
		code                     int
	}{
		{"POST", ns, `{"namespace":["q"]}`, `{"namespace":["q"]}`, true, false, 200},
		{"POST", ns, `{"namespace":["q"]}`, `{"namespace":["r"]}`, true, false, 403},
		{"GET", ns + "/q%1Fr/tables/x", "", "", false, true, 404},
		{"GET", ns + "/q%1Fr/tables/x", "", "", false, false, 404},
		{"PUT", "/wh/k", "x", "x", true, false, 403}, // not below the catalog: S3 has hex
	} {
		if got := send(c.method, c.path, c.body, c.b64, c.twice, c.sent); got != c.code {
			t.Errorf("%+v: %d", c, got)
		}
	}
}

// FuzzDF242Flat gives arbitrary bytes to the readers of deletes: as a Parquet file whose columns are decoded row by row and written
// again, and as a position delete file. Each refuses or reads; what it reads it writes again as the same rows, and nothing panics.
func FuzzDF242Flat(f *testing.F) {
	for _, name := range []string{"datapage_v2.snappy.parquet", "delta_binary_packed.parquet", "delta_byte_array.parquet"} {
		if b, err := os.ReadFile(filepath.Join("testdata/df242", name)); err == nil && len(b) < 1<<16 {
			f.Add(b)
		}
	}
	f.Add(tableWritePositions([]tablePosition{{"s3://b/data/a.parquet", 3}, {"s3://b/data/a.parquet", 9}, {"s3://b/data/c.parquet", 0}}))
	f.Add(tableWritePositions(nil))
	f.Fuzz(func(t *testing.T, b []byte) {
		r := bytes.NewReader(b)
		if p, err := tableReadPositions(r, int64(len(b)), nil); err == nil {
			again := tableWritePositions(slices.Clone(p))
			q, err := tableReadPositions(bytes.NewReader(again), int64(len(again)), nil)
			want := slices.Clone(p)
			slices.SortFunc(want, func(a, b tablePosition) int {
				return cmp.Or(strings.Compare(a.path, b.path), cmp.Compare(a.pos, b.pos))
			})
			if err != nil || !slices.Equal(q, slices.Compact(want)) {
				t.Fatalf("positions written again: %v", err)
			}
		}
		pf, err := repPQOpen(r, int64(len(b)), repStructuredParquetLimits())
		if err != nil {
			return
		}
		for g := range pf.RowGroups {
			for i := range pf.RowGroups[g].Chunks {
				x, err := pqDecodeFlat(r, pf, &pf.RowGroups[g].Chunks[i])
				if err != nil {
					continue
				}
				at := 0
				for row := range x.rows {
					x.value(row, &at)
				}
				md, _ := tcGet[*tcFields](pf.metaChunk(g, i), 3)
				if md == nil {
					continue
				}
				if _, _, err := pqFlatChunk(x, func(row int) bool { return row%2 == 0 }, md); err != nil {
					continue
				}
			}
		}
	})
}
