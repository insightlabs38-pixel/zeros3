package main

// DF212: tables (section 16zz2). The model below knows of each snapshot which files it has, with their rows and partitions, and nothing of
// manifests. Data files are Parquet footers made here, with statistics as the test wants them: the engine never reads pages.

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df212Col is a column of a Parquet file with one row group: a physical type, and annotation as the logical type's union.
type df212Col struct {
	name    string
	phys    int64
	logical *tcFields
	conv    int64 // -1: none
	id      int   // 0: none
	need    bool
	nulls   int64
	lo, hi  []byte
	width   int64
	p, s    int64
}

func df212Long(v int64) []byte { return binary.LittleEndian.AppendUint64(nil, uint64(v)) }
func df212Int(v int64) []byte  { return binary.LittleEndian.AppendUint32(nil, uint32(int32(v))) }

func df212Is(id int16, f ...tcField) *tcFields {
	inner := tcFields(f)
	return &tcFields{{id, tcStruct, &inner}}
}

var df212UTC = func(utc bool, unit int16) *tcFields {
	return df212Is(8, tcField{1, map[bool]byte{true: tcTrue, false: tcFalse}[utc], utc}, tcField{2, tcStruct, &tcFields{{unit, tcStruct, &tcFields{}}}})
}

func (c *df212Col) element() *tcFields {
	f := &tcFields{{1, tcI32, c.phys}}
	if c.width > 0 {
		f.set(2, tcI32, c.width)
	}
	f.set(3, tcI32, map[bool]int64{true: 0, false: 1}[c.need])
	f.set(4, tcBinary, []byte(c.name))
	if c.conv > 0 {
		f.set(6, tcI32, c.conv)
	}
	if c.p > 0 {
		f.set(7, tcI32, c.s)
		f.set(8, tcI32, c.p)
	}
	if c.id != 0 {
		f.set(9, tcI32, int64(c.id))
	}
	if c.logical != nil {
		f.set(10, tcStruct, c.logical)
	}
	return f
}

// df212Parquet makes a file of leaf columns; tree, if given, is the whole schema below the root instead, with top fields.
func df212Parquet(rng *rand.Rand, rows int64, cols []df212Col, tree []*tcFields, top int) []byte {
	b := append([]byte("PAR1"), df150Bytes(rng, 600+rng.IntN(3000))...)
	if tree == nil {
		top = len(cols)
		for i := range cols {
			tree = append(tree, cols[i].element())
		}
	}
	root := &tcFields{{4, tcBinary, []byte("schema")}, {5, tcI32, int64(top)}}
	var chunks, orders []*tcFields
	for i := range cols {
		c := &cols[i]
		md := &tcFields{{1, tcI32, c.phys}, {5, tcI64, rows}, {6, tcI64, int64(100)}, {7, tcI64, int64(10 + i)}, {9, tcI64, int64(4 + 10*i)}}
		st := &tcFields{}
		if c.nulls >= 0 {
			st.set(3, tcI64, c.nulls)
		}
		if c.lo != nil {
			st.set(5, tcBinary, c.hi)
			st.set(6, tcBinary, c.lo)
		}
		md.set(12, tcStruct, st)
		chunks = append(chunks, &tcFields{{2, tcI64, int64(4)}, {3, tcStruct, md}})
		orders = append(orders, &tcFields{{1, tcStruct, &tcFields{}}})
	}
	meta := &tcFields{{1, tcI32, int64(2)}, {2, tcListType, tcListOf(append([]*tcFields{root}, tree...))}, {3, tcI64, rows},
		{4, tcListType, tcListOf([]*tcFields{{{1, tcListType, tcListOf(chunks)}, {2, tcI64, int64(100)}, {3, tcI64, rows}}})}, {7, tcListType, tcListOf(orders)}}
	foot := tcAppendFields(nil, meta)
	return append(append(append(b, foot...), binary.LittleEndian.AppendUint32(nil, uint32(len(foot)))...), "PAR1"...)
}

const df212Day0 = 19700 // 2023-12-09

// df212Data is a file of the model's table: id, a day, a city, or null, and a value.
type df212Data struct {
	rows, day, lo, hi int64
	city              string // "": null
	names             [4]string
	ids               bool
}

func (d *df212Data) bytes(rng *rand.Rand) []byte {
	city := df212Col{name: d.names[2], phys: 6, logical: df212Is(1), nulls: 0, lo: []byte(d.city), hi: []byte(d.city)}
	if d.city == "" {
		city.nulls, city.lo, city.hi = d.rows, nil, nil
	}
	day := d.day * iceDay
	cols := []df212Col{{name: d.names[0], phys: 2, need: true, lo: df212Long(d.lo), hi: df212Long(d.hi)},
		{name: d.names[1], phys: 2, logical: df212UTC(true, 2), lo: df212Long(day + 5), hi: df212Long(day + iceDay - 1)}, city,
		{name: d.names[3], phys: 1, nulls: 1, lo: df212Int(d.lo % 1000), hi: df212Int(d.lo%1000 + 5)}}
	if d.ids {
		for i := range cols {
			cols[i].id = i + 1
		}
	}
	return df212Parquet(rng, d.rows, cols, nil, 0)
}

type df212Snap struct {
	parent int64
	files  map[string]*df212Data
	schema int
}

// df212Model is a table as its documentation has it.
type df212Model struct {
	snaps map[int64]*df212Snap
	refs  map[string]int64
	tags  map[string]bool
}

func (m *df212Model) clone() *df212Model {
	return &df212Model{maps.Clone(m.snaps), maps.Clone(m.refs), maps.Clone(m.tags)}
}

func (m *df212Model) line(ref string) (out []int64) {
	for id := m.refs[ref]; id != 0; id = m.snaps[id].parent {
		if m.snaps[id] == nil {
			break
		}
		out = append(out, id)
	}
	return out
}

func df212Files(t *testing.T, s *Store, id string, opt TableScanOptions) (map[string]TableDataFile, *TableScan) {
	t.Helper()
	x, err := s.TableScan(id, opt)
	mustOK(t, err)
	out := map[string]TableDataFile{}
	for _, f := range x.Files {
		if _, twice := out[f.Path]; twice {
			t.Fatalf("%s twice", f.Path)
		}
		out[f.Path] = f
	}
	return out, x
}

// same compares every state of the table with the model's, the check's opinion included.
func (m *df212Model) same(t *testing.T, s *Store, id, what string) {
	t.Helper()
	v, err := s.tableOpen(id, 0)
	mustOK(t, err)
	meta := v.meta
	v.close()
	if len(meta.Snapshots) != len(m.snaps) || len(meta.Refs) != len(m.refs) {
		t.Fatalf("%s: %d snapshots and %d references, want %d and %d", what, len(meta.Snapshots), len(meta.Refs), len(m.snaps), len(m.refs))
	}
	for name, want := range m.refs {
		if meta.Refs[name].ID != want || (meta.Refs[name].Type == "tag") != m.tags[name] {
			t.Fatalf("%s: %s is %+v, want %d", what, name, meta.Refs[name], want)
		}
	}
	for n, sn := range m.snaps {
		got, _ := df212Files(t, s, id, TableScanOptions{Snapshot: n})
		if len(got) != len(sn.files) {
			t.Fatalf("%s: snapshot %d has %d files, want %d", what, n, len(got), len(sn.files))
		}
		for p, d := range sn.files {
			if g, ok := got[p]; !ok || g.Records != d.rows {
				t.Fatalf("%s: snapshot %d, %s: %+v, want %+v", what, n, p, g, d)
			}
		}
	}
	c, err := s.TableCheck(id, 0, true)
	mustOK(t, err)
	if len(c.Problems)+len(c.Unused) > 0 {
		t.Fatalf("%s: %+v", what, c)
	}
}

func df212Bounds(t *testing.T, leaf int64) {
	old, block := tableLeafBytes, tableBlock
	t.Cleanup(func() { tableLeafBytes, tableBlock = old, block })
	tableLeafBytes, tableBlock = leaf, 700
}

func df212Put(t *testing.T, s *Store, bucket, key string, b []byte) TableAdd {
	t.Helper()
	_, err := s.PutObject(bucket, key, b, "", nil)
	mustOK(t, err)
	return TableAdd{From: ComposeSource{Bucket: bucket, Key: key}}
}

func df212Do(t *testing.T, s *Store, x TableChange) TableCommit {
	t.Helper()
	r, err := s.TableChange(context.Background(), x)
	mustOK(t, err)
	return r
}

func df212Term(col, op string, vals ...string) TableTerm {
	t := TableTerm{Column: col, Op: op}
	for _, v := range vals {
		b, _ := json.Marshal(v)
		if op == "in" {
			t.Values = append(t.Values, b)
		} else {
			t.Value = b
		}
	}
	return t
}

// TestDF212Model: random histories of changes against the model, with manifests so small that they divide and join all the time.
func TestDF212Model(t *testing.T) {
	for seed := range 6 {
		t.Run(fmt.Sprint(seed), func(t *testing.T) { df212History(t, uint64(seed), 60) })
	}
}

func df212History(t *testing.T, seed uint64, steps int) {
	rng := rand.New(rand.NewPCG(212, seed))
	df212Bounds(t, []int64{900, 2500, 6000}[seed%3])
	dir := t.TempDir()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	names := [4]string{"id", "at", "city", "v"}
	ids := seed%2 == 0
	n := 0
	file := func() (TableAdd, *df212Data) {
		n++
		d := &df212Data{rows: 2 + rng.Int64N(90), day: df212Day0 + rng.Int64N(12), lo: rng.Int64N(5000), city: []string{"", "Ulm", "Łódź", "Bern", "x/y =?"}[rng.IntN(5)], names: names, ids: ids}
		d.hi = d.lo + rng.Int64N(300)
		return df212Put(t, s, "b", fmt.Sprintf("in/%d.parquet", n), d.bytes(rng)), d
	}
	specs := [][]TablePartition{{{Column: "at", Transform: "day"}}, {}, {{Column: "at", Transform: "month"}, {Column: "city", Transform: "identity"}}, {{Column: "city", Transform: "bucket[3]"}},
		{{Column: "city", Transform: "truncate[1]"}, {Column: "at", Transform: "year"}}}
	a, d := file()
	r := df212Do(t, s, TableChange{Create: true, Add: []TableAdd{a}, Partition: &specs[seed%uint64(len(specs))]})
	id := r.Table
	path := func(want *df212Data, files map[string]TableDataFile, old map[string]*df212Data) map[string]*df212Data {
		t.Helper()
		out := maps.Clone(old)
		for p := range files {
			if old[p] == nil {
				out[p] = want
			}
		}
		return out
	}
	files, _ := df212Files(t, s, id, TableScanOptions{})
	m := &df212Model{map[int64]*df212Snap{r.Snapshot: {files: path(d, files, map[string]*df212Data{})}}, map[string]int64{"main": r.Snapshot}, map[string]bool{}}
	paths := func(f map[string]*df212Data) []string { return slices.Sorted(maps.Keys(f)) }
	seen := map[string]int{}
	for step := range steps {
		what := fmt.Sprintf("seed %d step %d", seed, step)
		branches := []string{}
		for name := range m.refs {
			if !m.tags[name] {
				branches = append(branches, name)
			}
		}
		slices.Sort(branches)
		ref := branches[rng.IntN(len(branches))]
		cur := m.snaps[m.refs[ref]]
		x := TableChange{Table: id, Ref: ref}
		next := maps.Clone(cur.files)
		snap := func() {
			r := df212Do(t, s, x)
			if r.Status != "committed" || r.Snapshot == 0 || m.snaps[r.Snapshot] != nil {
				t.Fatalf("%s: %+v", what, r)
			}
			got, _ := df212Files(t, s, id, TableScanOptions{Snapshot: r.Snapshot})
			var fresh []string
			for p := range got {
				if next[p] == nil {
					fresh = append(fresh, p)
				}
			}
			if len(fresh) != len(x.Add) || r.Added != len(x.Add) || r.Removed != len(cur.files)-len(next) {
				t.Fatalf("%s: %+v, %d files are new, want %d", what, r, len(fresh), len(x.Add))
			}
			for _, p := range fresh { // which is which follows from the name of its source
				var k int
				i := strings.LastIndexByte(p, '/')
				if _, err := fmt.Sscanf(p[i+1:], "%d-", &k); err != nil {
					t.Fatal(p, err)
				}
				next[p] = df212Known[df212Key{t, k}]
			}
			df212Said(t, s, id, r.Snapshot, cur.files, next, what)
			m.snaps[r.Snapshot] = &df212Snap{parent: m.refs[ref], files: next}
			m.refs[ref] = r.Snapshot
			// a change writes what it touches: a leaf may divide or join, and nothing else is written again
			if most := 3*(r.Added+r.Removed) + 2; r.Manifests > most {
				t.Fatalf("%s: %d manifests written for %d files", what, r.Manifests, r.Added+r.Removed)
			}
			seen["reused"] += r.Reused
		}
		add := func(k int) {
			for range k {
				a, d := file()
				df212Known[df212Key{t, n}] = d
				x.Add = append(x.Add, a)
			}
		}
		switch op := rng.IntN(16); {
		case op < 6:
			add(1 + rng.IntN(4))
			snap()
		case op < 7:
			add(30)
			snap()
		case op < 9 && len(next) > 3: // some go by name, and perhaps others come
			for _, p := range paths(next) {
				if rng.IntN(4) == 0 && len(next) > 1 {
					x.Remove = append(x.Remove, p)
					delete(next, p)
				}
			}
			if add(rng.IntN(3)); len(x.Remove)+len(x.Add) == 0 {
				continue
			}
			snap()
			seen["remove"]++
		case op < 10: // a day goes, whatever the partitions are
			day := df212Day0 + rng.Int64N(12)
			from, to := time.Unix(day*86400, 0).UTC().Format(time.RFC3339), time.Unix((day+1)*86400, 0).UTC().Format(time.RFC3339)
			x.RemoveWhere = []TableTerm{df212Term(names[1], ">=", from), df212Term(names[1], "<", to)}
			for p, d := range cur.files {
				if d.day == day {
					delete(next, p)
				}
			}
			if len(next) == len(cur.files) {
				if r := df212Do(t, s, x); r.Status != "unchanged" {
					t.Fatalf("%s: %+v", what, r)
				}
				continue
			}
			snap()
			seen["where"]++
		case op < 11 && len(cur.files) > 0 && len(m.refs) < 6:
			name := fmt.Sprintf("r%d", step)
			tag := rng.IntN(2) == 0
			df212Do(t, s, TableChange{Table: id, Refs: []TableRefChange{{Name: name, From: ref, Type: map[bool]string{true: "tag", false: "branch"}[tag]}}})
			m.refs[name] = m.refs[ref]
			if tag {
				m.tags[name] = true
			}
		case op < 12: // back, or a reference goes
			if line := m.line(ref); len(line) > 1 && rng.IntN(2) == 0 {
				to := line[rng.IntN(len(line))]
				df212Do(t, s, TableChange{Table: id, Refs: []TableRefChange{{Name: ref, Snapshot: to, IfSnapshot: &line[0]}}})
				m.refs[ref] = to
			} else if names := slices.DeleteFunc(slices.Sorted(maps.Keys(m.refs)), func(x string) bool { return x == "main" }); len(names) > 0 {
				name := names[rng.IntN(len(names))]
				df212Do(t, s, TableChange{Table: id, Refs: []TableRefChange{{Name: name, Remove: true}}})
				delete(m.refs, name)
				delete(m.tags, name)
			}
		case op < 13:
			df212Do(t, s, TableChange{Table: id, Partition: &specs[rng.IntN(len(specs))]})
			seen["spec"]++
		case op < 14:
			keep := 1 + rng.IntN(3)
			stay := map[int64]bool{}
			for name, at := range m.refs {
				stay[at] = true
				if !m.tags[name] {
					for i, n := range m.line(name) {
						if i < keep {
							stay[n] = true
						}
					}
				}
			}
			r := df212Do(t, s, TableChange{Table: id, Expire: &TableExpire{Keep: keep}, Keep: 1 + rng.IntN(2)})
			gone := len(m.snaps)
			maps.DeleteFunc(m.snaps, func(n int64, _ *df212Snap) bool { return !stay[n] })
			if gone -= len(m.snaps); gone != r.Expired {
				t.Fatalf("%s: %+v, want %d snapshots less", what, r, gone)
			}
			seen["expired"] += gone
			seen["deleted"] += r.FilesDeleted
		case op < 15: // the same files, in a table of its own
			f, err := s.TableFork(context.Background(), id, 0)
			mustOK(t, err)
			v := must2(s.tableOpen(id, 0))
			all := map[string]bool{}
			for _, sn := range v.meta.Snapshots {
				for _, r := range must2(v.manifests(sn)) {
					all[r.path] = true
				}
			}
			if v.close(); f.Manifests != len(all) {
				t.Fatalf("%s: a fork writes %d manifests of %d", what, f.Manifests, len(all))
			}
			if m.same(t, s, f.Table, what+", fork"); rng.IntN(2) == 0 {
				id = f.Table // and goes on there
			}
			seen["fork"]++
		default:
			if rng.IntN(2) == 0 {
				old := names[3]
				names[3] = fmt.Sprintf("v%d", step)
				df212Do(t, s, TableChange{Table: id, Evolve: []TableEvolve{{Op: "rename", Path: old, To: names[3]}, {Op: "add", Path: fmt.Sprintf("extra%d", step), Type: &iceType{kind: "string"}}}})
			} else {
				mustOK(t, s.Close())
				s = df163Open(t, dir)
			}
		}
		if step%5 == 4 || step == steps-1 {
			m.same(t, s, id, what)
		}
		df212Where(t, s, id, m, names, rng, what)
	}
	if rep := must2(s.Verify(true)); !rep.OK() {
		t.Fatalf("%+v", rep.Issues)
	}
	t.Log(seen)
}

// df212Said: the entries of a snapshot's own manifests say which files it added and which it removed, for readers of changes; and no manifest is
// much longer than its bound.
func df212Said(t *testing.T, s *Store, id string, snap int64, before, after map[string]*df212Data, what string) {
	t.Helper()
	v := must2(s.tableOpen(id, 0))
	defer v.close()
	added, removed := map[string]bool{}, map[string]bool{}
	rows := must2(v.manifests(v.meta.snapshot(snap)))
	mustOK(t, v.leaves(tablePointers(rows, nil), func(m *tableManifest, l *tableLeaf) error {
		types := must2(v.meta.partTypes(v.meta.spec(m.spec)))
		size := int64(0)
		for i := range l.files {
			f := &l.files[i]
			p := must2(v.rel(f.path))
			if f.status != tableDeleted {
				size += int64(len(f.append(nil, types)))
			}
			if f.status == tableAdded && f.snap == snap {
				added[p] = true
			} else if f.status == tableDeleted && f.snap == snap {
				removed[p] = true
			}
		}
		if size > 2*tableLeafBytes && m.live() > 2 {
			t.Fatalf("%s: a manifest of %d files with %d bytes", what, m.live(), size)
		}
		return nil
	}))
	for p := range after {
		if added[p] != (before[p] == nil) {
			t.Fatalf("%s: %s is said to be new: %v", what, p, added[p])
		}
	}
	for p := range before {
		if removed[p] != (after[p] == nil) {
			t.Fatalf("%s: %s is said to be gone: %v", what, p, removed[p])
		}
	}
}

type df212Key struct {
	t *testing.T
	n int
}

var df212Known = map[df212Key]*df212Data{}

// df212Where: of a random condition, no file is left out that may have a row for it, by the ranges that the test gave the file; and those are
// all that come, for these conditions decide by them.
func df212Where(t *testing.T, s *Store, id string, m *df212Model, names [4]string, rng *rand.Rand, what string) {
	t.Helper()
	snap := m.refs["main"]
	day := df212Day0 + rng.Int64N(13) - 1
	v := rng.Int64N(5300)
	city := []string{"Ulm", "Łódź", "Bern", "x/y =?", "none"}[rng.IntN(5)]
	at := time.Unix(day*86400, 0).UTC().Format(time.RFC3339)
	for _, c := range []struct {
		term TableTerm
		may  func(d *df212Data) bool
	}{
		{df212Term(names[0], "=", fmt.Sprint(v)), func(d *df212Data) bool { return d.lo <= v && v <= d.hi }},
		{df212Term(names[0], "<", fmt.Sprint(v)), func(d *df212Data) bool { return d.lo < v }},
		{df212Term(names[0], ">=", fmt.Sprint(v)), func(d *df212Data) bool { return d.hi >= v }},
		{df212Term(names[1], ">", at), func(d *df212Data) bool { return d.day >= day }},
		{df212Term(names[1], "<=", at), func(d *df212Data) bool { return d.day < day }},
		{df212Term(names[2], "=", city), func(d *df212Data) bool { return d.city == city }},
		{df212Term(names[2], "in", city, "Ulm"), func(d *df212Data) bool { return d.city == city || d.city == "Ulm" }},
		{TableTerm{Column: names[2], Op: "is_null"}, func(d *df212Data) bool { return d.city == "" }},
		{TableTerm{Column: names[2], Op: "not_null"}, func(d *df212Data) bool { return d.city != "" }},
	} {
		got, x := df212Files(t, s, id, TableScanOptions{Snapshot: snap, Where: []TableTerm{c.term}})
		n := 0
		for p, d := range m.snaps[snap].files {
			if _, ok := got[p]; ok != c.may(d) {
				t.Fatalf("%s: %+v: %s (%+v) is there: %v", what, c.term, p, d, ok)
			} else if ok {
				n++
			}
		}
		if n != len(got) || x.Plan.Files != len(m.snaps[snap].files) {
			t.Fatalf("%s: %+v: %+v", what, c.term, x.Plan)
		}
	}
}

// TestDF212Values: hashes, transforms, texts and bounds as the specification has them.
func TestDF212Values(t *testing.T) {
	typ := func(x string) *iceType { return must2(iceParseType(x)) }
	for _, c := range []struct { // appendix B of the specification
		typ, val string
		hash     int32
	}{{"int", "34", 2017239379}, {"long", "34", 2017239379}, {"decimal(9, 2)", "14.20", -500754589}, {"date", "2017-11-16", -653330422}, {"time", "22:31:08", -662762989},
		{"timestamp", "2017-11-16T22:31:08", -2047944441}, {"timestamptz", "2017-11-16T14:31:08-08:00", -2047944441}, {"string", "iceberg", 1210000089},
		{"uuid", "f79c3e09-677c-4bbd-a479-3f349cb785e7", 1488055340}, {"fixed[4]", "00010203", -188683207}, {"binary", "00010203", -188683207}} {
		b, err := typ(c.typ).parse(c.val)
		mustOK(t, err)
		if h := int32(iceHash(typ(c.typ), b)); h != c.hash {
			t.Errorf("%s %s: %d, want %d", c.typ, c.val, h, c.hash)
		}
	}
	for _, c := range [][4]string{{"int", "truncate[10]", "-1", "-10"}, {"int", "truncate[10]", "1", "0"}, {"decimal(9, 2)", "truncate[50]", "10.65", "10.50"}, {"string", "truncate[3]", "Łódźka", "Łód"},
		{"decimal(9, 2)", "truncate[50]", "-0.01", "-0.50"}, {"date", "month", "2024-02-29", "2024-02"}, {"date", "year", "1969-12-31", "1969"}, {"timestamp", "month", "1969-12-31T23:59:59.999999", "1969-12"},
		{"timestamptz", "day", "1969-12-31T23:59:59Z", "1969-12-31"}, {"timestamp", "hour", "1969-12-31T23:00:00", "1969-12-31-23"}, {"timestamp", "hour", "2024-02-29T05:59:59", "2024-02-29-05"}} {
		p, ty := icePart{Transform: c[1]}, typ(c[0])
		res, err := p.result(ty)
		mustOK(t, err)
		v := p.apply(ty, must2(ty.parse(c[2])))
		if got := p.text(res, v); got != c[3] {
			t.Errorf("%v: %s", c, got)
		}
		if back, err := p.read(res, c[3]); err != nil || res.compare(back, v) != 0 {
			t.Errorf("%v: read back %x, %v, want %x", c, back, err, v)
		}
	}
	rng := rand.New(rand.NewPCG(212, 1))
	for range 3000 { // order, text and shortening agree with each other
		ty := typ([]string{"int", "long", "decimal(12, 3)", "date", "time", "timestamp", "timestamptz", "double", "string", "binary", "boolean"}[rng.IntN(11)])
		some := func() []byte {
			v := rng.Int64N(2000) - 1000
			switch ty.kind {
			case "decimal":
				return iceUnbig(iceBig(iceUnbig(iceBig(df212BE(v * 7919)))))
			case "double":
				return binary.LittleEndian.AppendUint64(nil, math.Float64bits(float64(v)/8))
			case "string", "binary":
				var b strings.Builder
				for range rng.IntN(24) {
					b.WriteRune([]rune("aźÿ\U0010ffff\ud7ff")[rng.IntN(5)])
				}
				if ty.kind == "binary" {
					return bytes.Repeat([]byte{255}, rng.IntN(20))
				}
				return []byte(b.String())
			case "boolean":
				return []byte{byte(v & 1)}
			case "time":
				return ty.putInt(v + 1000)
			}
			return ty.putInt(v * 86399)
		}
		a, b := some(), some()
		if !ty.sized(a) {
			t.Fatalf("%s: %x", ty, a)
		}
		if ty.kind == "string" && !strings.Contains(ty.format(a), "\x00") || ty.kind != "string" && ty.kind != "date" {
			if back, err := ty.parse(ty.format(a)); err != nil || ty.compare(a, back) != 0 {
				t.Fatalf("%s %x: %s is read as %x, %v", ty, a, ty.format(a), back, err)
			}
		}
		if ty.compare(a, b) != -ty.compare(b, a) {
			t.Fatalf("%s: %x %x", ty, a, b)
		}
		lo, hi := ty.short(a, false), ty.short(a, true)
		if ty.compare(lo, a) > 0 || hi != nil && ty.compare(hi, a) < 0 {
			t.Fatalf("%s: %x is not in [%x, %x]", ty, a, lo, hi)
		}
		if tr := (icePart{Transform: []string{"truncate[7]", "bucket[5]", "month", "identity"}[rng.IntN(4)]}); tr.monotone() {
			if _, err := tr.result(ty); err == nil && ty.compare(a, b) <= 0 {
				res, _ := tr.result(ty)
				if res.compare(tr.apply(ty, a), tr.apply(ty, b)) > 0 {
					t.Fatalf("%s %s is not monotone: %x %x", tr.Transform, ty, a, b)
				}
			}
		}
	}
	for _, x := range [][2]string{{"int", "2147483648"}, {"decimal(3, 1)", "100.0"}, {"decimal(3, 1)", "1.05"}, {"date", "2024-02-30"}, {"timestamptz", "2024-01-01T00:00:00"}, {"double", "NaN"}, {"uuid", "x"}, {"boolean", "yes"}} {
		if b, err := typ(x[0]).parse(x[1]); err == nil {
			t.Errorf("%v is taken: %x", x, b)
		}
	}
}

func df212BE(v int64) []byte { return binary.BigEndian.AppendUint64(nil, uint64(v)) }

// TestDF212Parquet: types of columns, what no table has, and field numbers.
func TestDF212Parquet(t *testing.T) {
	rng := rand.New(rand.NewPCG(212, 2))
	read := func(b []byte) (*pqInfo, error) {
		return pqRead(int64(len(b)), func(off, n int64) ([]byte, error) { return b[off : off+n], nil })
	}
	for _, c := range []struct {
		col  df212Col
		want string // "" none
		lo   string
	}{
		{df212Col{phys: 0, lo: []byte{0}, hi: []byte{1}}, "boolean", "false"},
		{df212Col{phys: 1, lo: df212Int(-5), hi: df212Int(9)}, "int", "-5"},
		{df212Col{phys: 1, conv: 13, lo: df212Int(-5), hi: df212Int(9)}, "", ""},
		{df212Col{phys: 1, conv: 16, lo: df212Int(-5), hi: df212Int(9)}, "int", "-5"},
		{df212Col{phys: 1, conv: 6, lo: df212Int(0), hi: df212Int(9)}, "date", "1970-01-01"},
		{df212Col{phys: 2, conv: 9, lo: df212Long(-1), hi: df212Long(9)}, "timestamptz", "1969-12-31T23:59:59.999Z"},
		{df212Col{phys: 2, conv: 10, lo: df212Long(-1), hi: df212Long(9)}, "timestamptz", "1969-12-31T23:59:59.999999Z"},
		{df212Col{phys: 2, logical: df212UTC(false, 2), lo: df212Long(1), hi: df212Long(9)}, "timestamp", "1970-01-01T00:00:00.000001"},
		{df212Col{phys: 2, logical: df212UTC(false, 3)}, "", ""},
		{df212Col{phys: 3}, "", ""},
		{df212Col{phys: 1, conv: 5, p: 5, s: 2, lo: df212Int(-150), hi: df212Int(9)}, "decimal(5, 2)", "-1.50"},
		{df212Col{phys: 7, width: 5, logical: df212Is(5, tcField{1, tcI32, int64(2)}, tcField{2, tcI32, int64(9)}), lo: []byte{255, 255, 255, 255, 0}, hi: []byte{0, 0, 0, 1, 0}}, "decimal(9, 2)", "-2.56"},
		{df212Col{phys: 7, width: 16, logical: df212Is(14), lo: make([]byte, 16), hi: make([]byte, 16)}, "uuid", "00000000-0000-0000-0000-000000000000"},
		{df212Col{phys: 7, width: 3, lo: []byte("abc"), hi: []byte("abd")}, "fixed[3]", "616263"},
		{df212Col{phys: 6, lo: []byte("a"), hi: []byte("b")}, "binary", "61"},
		{df212Col{phys: 6, conv: 19}, "", ""}, {df212Col{phys: 6, conv: 4}, "", ""},
		{df212Col{phys: 5, lo: df212F(math.NaN()), hi: df212F(1)}, "double", ""},
		{df212Col{phys: 5, lo: df212F(2), hi: df212F(1)}, "double", ""},
		{df212Col{phys: 5, lo: df212F(0), hi: df212F(0)}, "double", "-0"},
	} {
		c.col.name = "c"
		p, err := read(df212Parquet(rng, 7, []df212Col{c.col}, nil, 0))
		mustOK(t, err)
		got := ""
		if x := p.columns[0]; x.typ != nil {
			got = x.iceTypeOf(func(*icePQColumn) int { return 1 }).String()
		} else if x.why == "" {
			t.Errorf("%+v: no reason", c.col)
		}
		if got != c.want {
			t.Errorf("%+v is %q, want %q", c.col, got, c.want)
		}
		if got == "" {
			continue
		}
		s := &iceSchema{fields: []iceField{{id: 1, name: "c", typ: must2(iceParseType(got))}}}
		m := &tableMetadata{Schemas: []*iceSchema{s}, Properties: map[string]string{}}
		mt, news, err := m.match(p, s)
		if err != nil || len(news) > 0 {
			t.Fatal(err, news)
		}
		var f tableFile
		mt.fill(&f)
		lo := ""
		if b := iceBoundOf(f.lower, 1); b != nil {
			lo = s.fields[0].typ.format(b)
		}
		if lo != c.lo || f.rows != 7 {
			t.Errorf("%+v: lower bound %q, want %q", c.col, lo, c.lo)
		}
	}
	// Nested types: a struct, a list and a map of three levels, and forms that no one knows.
	el := func(name string, rep, kids, conv int64, id int) *tcFields {
		f := &tcFields{{3, tcI32, rep}, {4, tcBinary, []byte(name)}}
		if kids > 0 {
			f.set(5, tcI32, kids)
		} else {
			f.set(1, tcI32, int64(2))
		}
		if conv >= 0 {
			f.set(6, tcI32, conv)
		}
		if id > 0 {
			f.set(9, tcI32, int64(id))
		}
		return f
	}
	leaf := func(n int) []df212Col { return make([]df212Col, n) }
	cols := leaf(9)
	for i := range cols {
		cols[i] = df212Col{phys: 2, lo: df212Long(1), hi: df212Long(2)}
	}
	p, err := read(df212Parquet(rng, 7, cols, []*tcFields{
		el("s", 1, 2, -1, 1), el("a", 1, 0, -1, 2), el("b", 2, 0, -1, 3), // b is repeated: not usable, a is
		el("l", 1, 1, 3, 4), el("list", 2, 1, -1, 0), el("item", 1, 0, -1, 5),
		el("m", 1, 1, 1, 6), el("key_value", 2, 2, 2, 0), el("key", 0, 0, -1, 7), el("value", 1, 0, -1, 8),
		el("old", 1, 1, 3, 9), el("array", 2, 1, -1, 0), el("x", 1, 0, -1, 10),
		el("bag", 1, 1, 3, 11), el("array", 2, 0, -1, 0),
		el("r", 2, 0, -1, 12), el("plain", 0, 0, -1, 13)}, 7))
	mustOK(t, err)
	var got []string
	s := &iceSchema{}
	for _, c := range p.columns {
		if c.typ == nil {
			got = append(got, c.name+"-")
			continue
		}
		f := iceField{id: c.id, name: c.name, required: c.required, typ: c.iceTypeOf(func(k *icePQColumn) int { return max(k.id, 0) })}
		s.fields = append(s.fields, f)
	}
	iceWalk(s.fields, "", func(p string, f *iceField, _ *iceType) bool {
		got = append(got, fmt.Sprint(p, ":", f.id, ":", f.typ))
		return true
	})
	if want := "old- bag- r- s:1:struct s.a:2:long l:4:list l.element:5:long m:6:map m.key:7:long m.value:8:long plain:13:long"; strings.Join(got, " ") != want {
		t.Fatalf("%v", got)
	}
	m := &tableMetadata{Schemas: []*iceSchema{s}, Properties: map[string]string{}}
	mt, news, err := m.match(p, s)
	if err != nil || len(news) > 0 || !mt.byID || len(mt.opaque) != 4 {
		t.Fatalf("%v %v %+v", err, news, mt)
	}
	var f tableFile
	mt.fill(&f)
	if iceBoundOf(f.lower, 2) == nil || iceBoundOf(f.lower, 5) != nil || iceBoundOf(f.lower, 13) == nil {
		t.Fatalf("bounds of what rows have many of: %+v", f.lower)
	}
	js := must2(json.Marshal(s))
	var back iceSchema
	mustOK(t, json.Unmarshal(js, &back))
	if !back.equalTo(s) {
		t.Fatalf("%s", js)
	}
	// Damage is an error, never a panic or a wrong count.
	b := df212Parquet(rng, 7, cols[:2], nil, 0)
	for i := len(b) - 200; i < len(b); i++ {
		c := slices.Clone(b)
		c[i] ^= byte(1 + rng.IntN(255))
		if p, err := read(c); err == nil && p.rows != 7 && p.rows < 0 {
			t.Fatal(i)
		}
	}
	if _, err := read([]byte("PAR1 no PAR1")); !errors.Is(err, errTable) {
		t.Fatal(err)
	}
}

func df212F(v float64) []byte { return binary.LittleEndian.AppendUint64(nil, math.Float64bits(v)) }

// TestDF212Foreign: a table that pyiceberg wrote, taken over with its history, is what pyiceberg says it is; a list and manifests of another
// writer, compressed, with inherited numbers.
func TestDF212Foreign(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("wh"))
	z := must2(gzip.NewReader(bytes.NewReader(must2(os.ReadFile("testdata/df212/pyiceberg.tar.gz")))))
	var want struct {
		Base, Metadata string
		States         []struct {
			Snapshot, Rows int64
			Files          [][3]any
		}
	}
	src := map[string][]byte{}
	for r := tar.NewReader(z); ; {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		mustOK(t, err)
		b := must2(io.ReadAll(r))
		if h.Name == "want.json" {
			mustOK(t, json.Unmarshal(b, &want))
			continue
		}
		df212Put(t, s, "wh", h.Name, b)
		src[h.Name[strings.LastIndexByte(h.Name, '/')+1:]] = b
	}
	in := TableChange{Create: true, Import: &TableImport{Metadata: want.Metadata}}
	if _, err := s.TableChange(context.Background(), in); !errors.Is(err, errTable) {
		t.Fatalf("an address outside of the store: %v", err)
	}
	in.Import.Moved = map[string]string{want.Base: "s3://wh/wh", "file://": "s3://elsewhere"}
	r := df212Do(t, s, in)
	v := must2(s.tableOpen(r.Table, 0))
	meta := v.meta
	v.close()
	all := 0
	for _, st := range want.States {
		got, x := df212Files(t, s, r.Table, TableScanOptions{Snapshot: st.Snapshot})
		for p, f := range got { // pyiceberg leaves out what an entry inherits from its manifest
			if n := meta.snapshot(f.Snapshot); n == nil || f.Seq != n.Seq || f.Seq == 0 {
				t.Fatalf("%s: added by %d as %d", p, f.Snapshot, f.Seq)
			}
		}
		if len(got) != len(st.Files) || x.Plan.Records != st.Rows {
			t.Fatalf("%d: %d files and %d rows, want %d and %d", st.Snapshot, len(got), x.Plan.Records, len(st.Files), st.Rows)
		}
		for _, f := range st.Files {
			ok := false
			for p, g := range got {
				ok = ok || strings.HasSuffix(p, "/"+f[0].(string)) && float64(g.Records) == f[1].(float64) && float64(g.Size) == f[2].(float64)
			}
			if !ok {
				t.Fatalf("%d: no %v", st.Snapshot, f)
			}
			all++
		}
	}
	rd := must2(s.FileTreeOpenReader(r.Table, 0))
	n := 0
	mustOK(t, rd.Walk("", func(i FileTreeInfo) error {
		if i.Type == 0 && strings.HasPrefix(i.Path, "data/") {
			f := must2(rd.Open(i.Path))
			b := make([]byte, i.Size)
			f.ReadAt(b, 0)
			if n++; !bytes.Equal(b, src[i.Path[strings.LastIndexByte(i.Path, '/')+1:]]) {
				t.Errorf("%s has other bytes", i.Path)
			}
		}
		return nil
	}))
	rd.Close()
	if n == 0 || all == 0 {
		t.Fatal("nothing was compared")
	}
	c := must2(s.TableCheck(r.Table, 0, true))
	if len(c.Problems)+len(c.Unused) > 0 {
		t.Fatalf("%+v", c)
	}
	// It goes on as a table of the store: its partitions are found again, and a tag still reads the older names.
	if _, x := df212Files(t, s, r.Table, TableScanOptions{Ref: "old"}); x.Schema.byPath("city") == nil || x.Schema.byPath("town") != nil {
		t.Fatal("the tag does not have its own schema")
	}
	f, x := df212Files(t, s, r.Table, TableScanOptions{Where: []TableTerm{df212Term("at", ">=", "2024-01-20T00:00:00Z")}})
	if len(f) == 0 || x.Plan.ManifestsRead >= x.Plan.Manifests {
		t.Fatalf("%+v", x.Plan)
	}
	if r := df212Do(t, s, TableChange{Table: r.Table, RemoveWhere: []TableTerm{df212Term("at", "<", "2024-01-02T00:00:00Z")}}); r.Removed == 0 {
		t.Fatalf("%+v", r)
	}
	for name := range src { // a file that is another one now
		if strings.HasSuffix(name, ".parquet") {
			key := ""
			for _, o := range must2(s.ListObjectsV2("wh", "", "", "", 1000)).contents {
				if strings.HasSuffix(o.key, name) {
					key = o.key
				}
			}
			df212Put(t, s, "wh", key, append(slices.Clone(src[name]), 0))
			if _, err := s.TableChange(context.Background(), in); !errors.Is(err, errTable) || !strings.Contains(err.Error(), "and the table says") {
				t.Fatal(err)
			}
			df212Put(t, s, "wh", key, src[name])
			break
		}
	}
	e := df212Do(t, s, TableChange{Create: true, Import: &TableImport{Metadata: want.Metadata, History: "current", Moved: in.Import.Moved}})
	if v := must2(s.tableOpen(e.Table, 0)); len(v.meta.Snapshots) != 1 || v.meta.SnapshotLog[0].ID != e.Snapshot {
		t.Fatalf("%+v", v.meta)
	} else {
		v.close()
	}
}

// TestDF212Conflicts: changes that agree all take effect; of those that contradict each other one does; and a change of the tree itself in between
// is seen. Run with the race detector, too.
func TestDF212Conflicts(t *testing.T) {
	df212Bounds(t, 3000)
	rng := rand.New(rand.NewPCG(212, 3))
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	names := [4]string{"id", "at", "city", "v"}
	put := func(i int) TableAdd {
		d := df212Data{rows: int64(i + 2), day: df212Day0 + int64(i%7), lo: int64(i), hi: int64(i), city: "Ulm", names: names}
		return df212Put(t, s, "b", fmt.Sprintf("%d.parquet", i), d.bytes(rng))
	}
	const writers, each = 8, 6
	adds := make([]TableAdd, writers*each+1)
	for i := range adds {
		adds[i] = put(i)
	}
	id := df212Do(t, s, TableChange{Create: true, Add: adds[len(adds)-1:], Partition: &[]TablePartition{{Column: "at", Transform: "day"}}}).Table
	first := slices.Collect(maps.Keys(first(df212Files(t, s, id, TableScanOptions{}))))[0]
	var wg sync.WaitGroup
	var won, lost atomic.Int64
	for w := range writers {
		wg.Go(func() {
			for i := range each {
				x := TableChange{Table: id, Add: adds[w*each+i : w*each+i+1], OpID: fmt.Sprint(w, i)}
				for range 2 { // the second one is a repetition
					if _, err := s.TableChange(context.Background(), x); err != nil {
						t.Error(err)
					}
				}
			}
			switch _, err := s.TableChange(context.Background(), TableChange{Table: id, Remove: []string{first}}); {
			case err == nil:
				won.Add(1)
			case errors.Is(err, errTableConflict):
				lost.Add(1)
			default:
				t.Error(err)
			}
		})
	}
	stop := make(chan struct{})
	var side sync.WaitGroup
	side.Go(func() {
		text := "x"
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			case <-time.After(3 * time.Millisecond):
			}
			if _, err := s.FileTreeApply(id, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
				return fn(1, &FileTreeOp{Op: "put", Path: fmt.Sprintf("note%d", i%3), Text: &text})
			}); err != nil && !errors.Is(err, errVolumeBusy) {
				t.Error(err)
			}
			if _, err := s.TableScan(id, TableScanOptions{}); err != nil {
				t.Error(err)
			}
		}
	})
	wg.Wait()
	close(stop)
	side.Wait()
	got, _ := df212Files(t, s, id, TableScanOptions{})
	if len(got) != writers*each || won.Load() != 1 || lost.Load() != writers-1 {
		t.Fatalf("%d files, %d removed it, %d did not", len(got), won.Load(), lost.Load())
	}
	c := must2(s.TableCheck(id, 0, true))
	if len(c.Problems) > 0 || len(c.Unused) > 3 {
		t.Fatalf("%+v", c)
	}
	// Transactions wait for their turn as well.
	for i := range 12 {
		a := put(2000 + i)
		wg.Go(func() {
			var err error
			if x := (TableChange{Add: []TableAdd{a}}); i%3 == 0 {
				x.Table = id
				_, err = s.TableChange(context.Background(), x)
			} else {
				_, err = s.Transact(context.Background(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: id, Table: &x}}})
			}
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if got, _ := df212Files(t, s, id, TableScanOptions{}); len(got) != writers*each+12 {
		t.Fatalf("%d files", len(got))
	}
	// Expectations.
	v := must2(s.tableOpen(id, 0))
	cur, gen := *v.meta.Current, v.rd.root.Gen
	v.close()
	old, one := int64(1), 1
	more := put(1000)
	for _, c := range []*TableIf{{Snapshot: &old}, {Generation: gen - 1}, {Schema: &one}, {Spec: &one}} {
		if _, err := s.TableChange(context.Background(), TableChange{Table: id, If: c, Add: []TableAdd{more}}); !errors.Is(err, errTableConflict) {
			t.Fatalf("%+v: %v", c, err)
		}
	}
	df212Do(t, s, TableChange{Table: id, If: &TableIf{Snapshot: &cur, Generation: gen}, Add: []TableAdd{more}})
	// Nobody changes the tree itself between plan and commit.
	n := 0
	withTestHook(t, func(p string) {
		if p == hookTablePlanned {
			if w, err := s.FileTreeOpen(id, 0); !errors.Is(err, errVolumeBusy) {
				t.Error(w, err)
			}
			n++
		}
	})
	df212Do(t, s, TableChange{Table: id, Add: []TableAdd{put(1001)}})
	testHook = nil
	if n != 1 {
		t.Fatalf("planned %d times", n)
	}
	if len(s.tables.turns) != 0 {
		t.Fatal("turns are left")
	}
}

func first[A, B any](a A, _ B) A { return a }

// TestDF212Crash: copies of the store at every step of a change, opened again, have the state before or after, whole; and the same change completes there, once.
func TestDF212Crash(t *testing.T) {
	df212Bounds(t, 3000)
	rng := rand.New(rand.NewPCG(212, 4))
	dir := t.TempDir()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	names := [4]string{"id", "at", "city", "v"}
	var adds []TableAdd
	for i := range 24 {
		d := df212Data{rows: int64(i + 2), day: df212Day0 + int64(i%7), lo: int64(i), hi: int64(i), city: "Ulm", names: names}
		adds = append(adds, df212Put(t, s, "b", fmt.Sprintf("%d.parquet", i), d.bytes(rng)))
	}
	id := df212Do(t, s, TableChange{Create: true, Add: adds[:12], Partition: &[]TablePartition{{Column: "at", Transform: "day"}}}).Table
	state := func(s *Store) string {
		f, x := df212Files(t, s, id, TableScanOptions{})
		return fmt.Sprint(x.Snapshot != 0, slices.Sorted(maps.Keys(f)))
	}
	before := state(s)
	for _, x := range []TableChange{
		{Table: id, OpID: "a", Add: adds[12:], RemoveWhere: []TableTerm{df212Term("id", "<", "6")}, Evolve: []TableEvolve{{Op: "add", Path: "n", Type: &iceType{kind: "long"}}}},
		{Table: id, OpID: "b", RemoveAll: true, Expire: &TableExpire{Keep: 1}, Keep: 1},
	} {
		var copies []string
		withTestHook(t, func(p string) { copies = append(copies, df191Copy(t, dir)) })
		df212Do(t, s, x)
		testHook = nil
		after := state(s)
		seen := map[bool]int{}
		for _, c := range copies {
			s := OpenStoreT(t, c)
			got := state(s)
			if got != before && got != after {
				t.Fatalf("neither before nor after: %s", got)
			}
			seen[got == after]++
			if c := must2(s.TableCheck(id, 0, true)); len(c.Problems)+len(c.Unused) > 0 {
				t.Fatalf("%+v", c)
			}
			if r := df212Do(t, s, x); (r.Status == "repeated") != (got == after) || state(s) != after {
				t.Fatalf("again: %+v", r)
			}
			if rep := must2(s.Verify(true)); !rep.OK() {
				t.Fatalf("%+v", rep.Issues)
			}
		}
		if seen[false] == 0 || seen[true] == 0 {
			t.Fatalf("cuts %v", seen)
		}
		before = after
	}
}

// TestDF212Transaction: two tables and an object change together or not at all.
func TestDF212Transaction(t *testing.T) {
	rng := rand.New(rand.NewPCG(212, 5))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	names := [4]string{"id", "at", "city", "v"}
	var adds []TableAdd
	for i := range 6 {
		d := df212Data{rows: int64(i + 2), day: df212Day0, lo: int64(i), hi: int64(i), names: names}
		adds = append(adds, df212Put(t, s, "b", fmt.Sprintf("%d.parquet", i), d.bytes(rng)))
	}
	a := df212Do(t, s, TableChange{Create: true, Add: adds[:1]}).Table
	b := df212Do(t, s, TableChange{Create: true, Add: adds[:1]}).Table
	count := func(id string) int { return len(first(df212Files(t, s, id, TableScanOptions{}))) }
	send := func(q TransactionRequest) (TransactionResult, error) {
		var res TransactionResult
		body := must2(json.Marshal(q))
		resp, data, err := cfg.signAndDo(context.Background(), http.MethodPost, zeros3TransactionPath, body, nil)
		mustOK(t, err)
		if err := volReplyError("transaction", resp, data); err != nil {
			return res, err
		}
		return res, json.Unmarshal(data, &res)
	}
	c := newUUIDv7()
	q := TransactionRequest{Version: 2, Do: []TransactionChange{df204Obj("now", "x")}, Roots: []TransactionRoot{{Tree: b, Table: &TableChange{Add: adds[1:3]}},
		{Tree: a, Table: &TableChange{Remove: []string{"data/none.parquet"}}}, {Tree: c, Create: true, Table: &TableChange{Add: adds[3:4]}}}}
	if _, err := send(q); err == nil || !strings.Contains(err.Error(), "TableConflict") {
		t.Fatal(err)
	}
	if count(a)+count(b) != 2 || s.HeadBucket("b") != nil {
		t.Fatal("a part of a refused transaction")
	}
	if _, err := s.lookupObject("b", "now"); !errors.Is(err, errNoSuchKey) {
		t.Fatal(err)
	}
	q.Roots[1].Table = &TableChange{RemoveAll: true, Add: adds[4:6]}
	res, err := send(q)
	mustOK(t, err)
	if len(res.Tables) != 3 || len(res.Roots) != 3 || count(a) != 2 || count(b) != 3 || count(c) != 1 {
		t.Fatalf("%+v", res)
	}
	for _, x := range res.Tables {
		if must2(s.FileTreeRootAt(x.Table, 0)).Gen != x.Generation || x.Generation == 0 {
			t.Fatalf("%+v", x)
		}
	}
	must2(s.lookupObject("b", "now"))
	// One that has nothing to do is a condition; an expectation that is over refuses all.
	q = TransactionRequest{Version: 2, Do: []TransactionChange{df204Obj("now", "y")}, Roots: []TransactionRoot{{Tree: a, Expect: 1, Table: &TableChange{}}}}
	if _, err := send(q); err == nil {
		t.Fatal("an old generation")
	}
	q.Roots[0].Expect = 0
	if res, err := send(q); err != nil || len(res.Tables) != 1 || res.Tables[0].Status != "unchanged" {
		t.Fatal(err, res)
	}
	for _, r := range []TransactionRoot{{Tree: a, Table: &TableChange{OpID: "x"}}, {Tree: a, Table: &TableChange{}, Do: []FileTreeOp{{Op: "mkdir", Path: "x"}}}, {Volume: a, Table: &TableChange{}}, {Tree: a, Table: &TableChange{Table: b}}} {
		if _, err := send(TransactionRequest{Version: 2, Roots: []TransactionRoot{r}}); err == nil {
			t.Fatalf("%+v is taken", r)
		}
	}
	if len(s.tables.turns) != 0 {
		t.Fatal("turns are left")
	}
}

// TestDF212Refused: what the documentation says is refused, is, and nothing changes.
func TestDF212Refused(t *testing.T) {
	rng := rand.New(rand.NewPCG(212, 6))
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	names := [4]string{"id", "at", "city", "v"}
	n := 0
	put := func(cols ...df212Col) TableAdd {
		n++
		return df212Put(t, s, "b", fmt.Sprintf("%d.parquet", n), df212Parquet(rng, 9, cols, nil, 0))
	}
	d := df212Data{rows: 4, day: df212Day0, lo: 1, hi: 4, city: "Ulm", names: names}
	good := df212Put(t, s, "b", "good.parquet", d.bytes(rng))
	strict := json.RawMessage(`{"type":"struct","fields":[{"id":0,"name":"id","required":true,"type":"long"},{"id":0,"name":"at","required":false,"type":"timestamptz"},
		{"id":0,"name":"city","required":false,"type":"string"},{"id":0,"name":"v","required":false,"type":"int"}]}`)
	id := df212Do(t, s, TableChange{Create: true, Schema: strict, Add: []TableAdd{good}, Partition: &[]TablePartition{{Column: "at", Transform: "day"}}}).Table
	loose := df212Do(t, s, TableChange{Create: true, Add: []TableAdd{good}}).Table
	idc := df212Col{name: "id", phys: 2, need: true, lo: df212Long(1), hi: df212Long(2)}
	at := func(from, to int64) df212Col {
		return df212Col{name: "at", phys: 2, logical: df212UTC(true, 2), lo: df212Long(from), hi: df212Long(to)}
	}
	day := df212Day0 * iceDay
	bare := at(day, day)
	bare.lo, bare.hi, bare.nulls = nil, nil, -1
	nullable := idc
	nullable.need, nullable.nulls = false, 1
	numbered := func(id1, id2 int) TableAdd { a, b := idc, at(day, day); a.id, b.id = id1, id2; return put(a, b) }
	text := func(x string) *string { return &x }
	with := func(a TableAdd, part map[string]*string, trust bool) TableAdd {
		a.Partition, a.Trust = part, trust
		return a
	}
	head := must2(s.FileTreeRootAt(id, 0))
	gen := head.Gen
	df212Put(t, s, "b", "no.parquet", []byte("nothing of that kind"))
	big := put(idc, at(day, day), df212Col{name: "v", phys: 2, lo: df212Long(1), hi: df212Long(2)})
	extra := put(idc, at(day, day), df212Col{name: "w", phys: 2})
	for i, c := range []struct {
		x    TableChange
		want error
		text string
	}{
		{TableChange{Add: []TableAdd{good}}, errTableConflict, "already"},
		{TableChange{Add: []TableAdd{put(idc, at(day, day+iceDay))}}, errTable, "one partition"},
		{TableChange{Add: []TableAdd{put(idc, bare)}}, errTable, "one partition"},
		{TableChange{Add: []TableAdd{with(put(idc, bare), map[string]*string{"at_day": text("2023-12-09")}, false)}}, errTable, "does not prove"},
		{TableChange{Add: []TableAdd{with(put(idc, at(day, day)), map[string]*string{"at_day": text("2023-12-10")}, true)}}, errTable, "is 2023-12-09, not"},
		{TableChange{Add: []TableAdd{with(put(idc, at(day, day)), map[string]*string{"x": text("1")}, true)}}, errTable, "no partition field"},
		{TableChange{Add: []TableAdd{put(at(day, day))}}, errTable, "lacks the column id"},
		{TableChange{Add: []TableAdd{put(nullable, at(day, day))}}, errTable, "must not be null"},
		{TableChange{Add: []TableAdd{put(df212Col{name: "id", phys: 6, need: true}, at(day, day))}}, errTable, "is a binary in the file"},
		{TableChange{Add: []TableAdd{big}}, errTable, "wider"},
		{TableChange{Add: []TableAdd{extra}}, errTable, "no column for w"},
		{TableChange{Add: []TableAdd{numbered(2, 1)}}, errTable, "another table's"},
		{TableChange{Add: []TableAdd{numbered(1, 0)}}, errTable, "only 1 of the file's 2"},
		{TableChange{Add: []TableAdd{{From: ComposeSource{Bucket: "b", Key: "no.parquet"}}}}, errTable, "no Parquet"},
		{TableChange{Add: []TableAdd{{From: ComposeSource{Bucket: "b", Key: "gone"}}}}, errNoSuchKey, ""},
		{TableChange{Add: []TableAdd{{From: ComposeSource{Bucket: "b", Prefix: "none/"}}}}, errTable, "no .parquet file"},
		{TableChange{Add: []TableAdd{{From: good.From, Path: "metadata/x"}}}, errTable, "below data/"},
		{TableChange{Add: []TableAdd{{From: good.From, Path: "data/../x"}}}, errTable, "below data/"},
		{TableChange{Add: []TableAdd{{From: good.From, Path: "data/x"}, {From: good.From, Path: "data/x"}}}, errTableConflict, "twice"},
		{TableChange{RemoveWhere: []TableTerm{df212Term("id", "<", "3")}}, errTableConflict, "and others"},
		{TableChange{RemoveWhere: []TableTerm{df212Term("v", ">=", "0")}}, errTableConflict, "and others"}, // one row has null
		{TableChange{RemoveWhere: []TableTerm{df212Term("nope", "<", "3")}}, errTable, "no column"},
		{TableChange{RemoveWhere: []TableTerm{df212Term("id", "~", "3")}}, errTable, "no condition"},
		{TableChange{Remove: []string{"data/none"}}, errTableConflict, "not in the branch"},
		{TableChange{Ref: "none", RemoveAll: true}, errTable, "no branch"},
		{TableChange{SameRows: true, RemoveAll: true, Add: []TableAdd{put(idc, at(day, day))}}, errTable, "4 rows and those that come 9"},
		{TableChange{SameRows: true}, errTable, "same_rows"},
		{TableChange{OpID: "x", Properties: map[string]*string{"a": &names[0]}}, errTable, "makes none"},
		{TableChange{Properties: map[string]*string{tableMapping: &names[0]}}, errTable, "by hand"},
		{TableChange{Evolve: []TableEvolve{{Op: "drop", Path: "at"}}}, errTable, "partitioned by it"},
		{TableChange{Evolve: []TableEvolve{{Op: "widen", Path: "id", Type: &iceType{kind: "int"}}}}, errTable, "cannot become"},
		{TableChange{Evolve: []TableEvolve{{Op: "add", Path: "id", Type: &iceType{kind: "int"}}}}, errTable, "there is a column"},
		{TableChange{Evolve: []TableEvolve{{Op: "add", Path: "z", Type: &iceType{kind: "int"}, Required: true}}}, errTable, "can be null"},
		{TableChange{Evolve: []TableEvolve{{Op: "rename", Path: "v", To: "city"}}}, errTable, "there is a column"},
		{TableChange{Evolve: []TableEvolve{{Op: "drop", Path: "v"}, {Op: "add", Path: "v", Type: &iceType{kind: "string"}}}}, errTable, ""}, // the older file would show its numbers there
		{TableChange{Partition: &[]TablePartition{{Column: "city", Transform: "day"}}}, errTable, "does not take"},
		{TableChange{Partition: &[]TablePartition{{Column: "v", Transform: "bucket[0]"}}}, errTable, "no transform"},
		{TableChange{Partition: &[]TablePartition{{Column: "v", Transform: "bucket[3]", Name: "id"}}}, errTable, "is taken"},
		{TableChange{Refs: []TableRefChange{{Name: "main", Remove: true}}}, errTable, ""},
		{TableChange{Refs: []TableRefChange{{Name: "x", Snapshot: 5}}}, errNoSuchTable, ""},
		{TableChange{Refs: []TableRefChange{{Name: "main", Type: "tag"}}}, errTable, ""},
		{TableChange{Schema: json.RawMessage(`{}`)}, errTable, ""},
		{TableChange{Import: &TableImport{}}, errTable, ""},
		{TableChange{Table: "x"}, errTable, ""},
		{TableChange{Table: newUUIDv7()}, errNoSuchTable, ""},
		{TableChange{Create: true, Add: []TableAdd{good}}, errVolumeConflict, "exists"},
	} {
		c.x.Table = cmp.Or(c.x.Table, id)
		if _, err := s.TableChange(context.Background(), c.x); !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.text) {
			t.Errorf("%d: %v, want %v %q", i, err, c.want, c.text)
		}
	}
	if r := must2(s.FileTreeRootAt(id, 0)); r.Gen != gen || r.commit != head.commit {
		t.Fatal("a refused change left something")
	}
	df212Do(t, s, TableChange{Table: loose, Add: []TableAdd{put(nullable, at(day, day))}}) // the first file had no nulls, and called the column required
	// Two numbers with the same bucket say nothing of those between them.
	bucket := icePart{Transform: "bucket[2]"}
	hi := int64(2)
	for bytes.Equal(bucket.apply(&iceType{kind: "long"}, df212Long(1)), bucket.apply(&iceType{kind: "long"}, df212Long(hi))) == false {
		hi++
	}
	span := idc
	span.hi = df212Long(hi)
	if _, err := s.TableChange(context.Background(), TableChange{Create: true, Add: []TableAdd{put(span)}, Partition: &[]TablePartition{{Column: "id", Transform: "bucket[2]"}}}); !errors.Is(err, errTable) || !strings.Contains(err.Error(), "one partition") {
		t.Fatal(err)
	}
	// The same with leave.
	df212Do(t, s, TableChange{Table: id, Add: []TableAdd{with(put(idc, bare), map[string]*string{"at_day": text("2024-05-05")}, true)}})
	if r := df212Do(t, s, TableChange{Table: id, Add: []TableAdd{extra}, AllowUnmapped: true}); !slices.Equal(r.Unmapped, []string{"w"}) || r.Schema != 0 {
		t.Fatalf("%+v", r)
	}
	r := df212Do(t, s, TableChange{Table: id, Add: []TableAdd{big, put(idc, at(day, day), df212Col{name: "w", phys: 6, logical: df212Is(1)})}, MergeSchema: true})
	v := must2(s.tableOpen(id, 0))
	defer v.close()
	sc := v.meta.schema(r.Schema)
	if r.Schema == 0 || sc.byPath("v").typ.kind != "long" || sc.byPath("v").id != 4 || sc.byPath("w").typ.kind != "string" || sc.byPath("w").id != 5 {
		t.Fatalf("%+v", sc)
	}
	upper := put(idc, at(day, day), df212Col{name: "W", phys: 6, logical: df212Is(1)})
	if _, err := s.TableChange(context.Background(), TableChange{Table: id, Add: []TableAdd{upper}, MergeSchema: true}); !errors.Is(err, errTable) || !strings.Contains(err.Error(), "do not tell them apart") {
		t.Fatal(err)
	}
	df212Do(t, s, TableChange{Table: id, Evolve: []TableEvolve{{Op: "rename", Path: "w", To: "W"}}, Add: []TableAdd{upper}})
	// An older state has the columns it had.
	if x := must2(s.TableScan(id, TableScanOptions{Snapshot: v.meta.Snapshots[0].ID})); x.Schema.byPath("w") != nil {
		t.Fatal("columns of today")
	}
	f, _ := df212Files(t, s, id, TableScanOptions{Where: []TableTerm{df212Term("v", ">", "1")}})
	if len(f) == 0 {
		t.Fatal("bounds of the narrower type")
	}
	narrow := put(idc, at(day, day), df212Col{name: "v", phys: 1, lo: df212Int(-7), hi: df212Int(7)})
	narrow.Path = "data/narrow.parquet"
	df212Do(t, s, TableChange{Table: id, Add: []TableAdd{narrow}})
	if f, _ = df212Files(t, s, id, TableScanOptions{}); len(iceBoundOf(f[narrow.Path].entry.lower, 4)) != 8 {
		t.Fatal("a bound that is no long in a column that is one")
	}
	// A disk that is nearly full takes no files, and lets others go.
	more := put(idc, at(day, day), df212Col{name: "v", phys: 2})
	s.space.statfs = func(string) (int64, int64, error) { return 1 << 20, 1000 << 20, nil }
	if _, err := s.TableChange(context.Background(), TableChange{Table: id, Add: []TableAdd{more}}); !errors.Is(err, errSpaceFloor) {
		t.Fatal(err)
	}
	if r := df212Do(t, s, TableChange{Table: id, Expire: &TableExpire{Keep: 1}, Keep: 1}); r.Expired == 0 {
		t.Fatalf("%+v", r)
	}
}

// TestDF212Space: what a snapshot or tag holds stays through collection; what nothing holds is freed; a table that was transferred or captured is
// whole elsewhere; and data files cost the store nothing when they are added.
func TestDF212Space(t *testing.T) {
	rng := rand.New(rand.NewPCG(212, 7))
	dir := t.TempDir()
	s := df163Open(t, dir)
	collect := func() {
		t.Helper()
		keep := 0
		res := must2(s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep}))
		mustOK(t, s.ApplyHistoryPrune(&res))
		mustOK(t, s.Close())
		must2(gcCollect(dir, true))
		must2(repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100}))
		s = df163Open(t, dir)
	}
	mustOK(t, s.CreateBucket("b"))
	names := [4]string{"id", "at", "city", "v"}
	want := map[string][]byte{}
	var adds []TableAdd
	for i := range 4 {
		d := df212Data{rows: 5, day: df212Day0 + int64(i), lo: 1, hi: 4, names: names}
		b := append(append([]byte("PAR1"), df150Bytes(rng, 300_000)...), d.bytes(rng)[4:]...)
		adds = append(adds, df212Put(t, s, "b", fmt.Sprintf("%d.parquet", i), b))
		want[fmt.Sprint(i)] = b
	}
	r := df212Do(t, s, TableChange{Create: true, Add: adds[:2]})
	id := r.Table
	df212Do(t, s, TableChange{Table: id, Refs: []TableRefChange{{Name: "old", Type: "tag"}}})
	df212Do(t, s, TableChange{Table: id, RemoveAll: true, Add: adds[2:3]})
	df212Do(t, s, TableChange{Table: id, RemoveAll: true, Add: adds[3:]})
	for i := range adds {
		mustOK(t, s.DeleteObject("b", adds[i].From.Key))
	}
	read := func(s *Store, id, ref string) (out []string) {
		f, _ := df212Files(t, s, id, TableScanOptions{Ref: ref})
		rd := must2(s.FileTreeOpenReader(id, 0))
		defer rd.Close()
		for p := range f {
			h := must2(rd.Open(p))
			b := make([]byte, h.Info.Size)
			if n, _ := h.ReadAt(b, 0); n != len(b) {
				t.Fatal(p)
			}
			for k, w := range want {
				if bytes.Equal(b, w) {
					out = append(out, k)
				}
			}
		}
		slices.Sort(out)
		return out
	}
	x := df212Do(t, s, TableChange{Table: id, Expire: &TableExpire{Keep: 1}, Keep: 1})
	if x.Expired != 1 || x.FilesDeleted != 1 || x.OldGenerations == 0 {
		t.Fatalf("%+v", x)
	}
	collect()
	if a, b := read(s, id, "old"), read(s, id, ""); !slices.Equal(a, []string{"0", "1"}) || !slices.Equal(b, []string{"3"}) {
		t.Fatal(a, b)
	}
	// Elsewhere: the tree as a bundle, under its own name.
	var buf bytes.Buffer
	must2(s.FileTreeBundleExport(id, 0, 0, &buf))
	o := df163Open(t, t.TempDir())
	must2(o.FileTreeBundleImport(&buf, false))
	if a, b := read(o, id, "old"), read(o, id, ""); !slices.Equal(a, []string{"0", "1"}) || !slices.Equal(b, []string{"3"}) {
		t.Fatal(a, b)
	}
	if c := must2(o.TableCheck(id, 0, true)); len(c.Problems)+len(c.Unused) > 0 {
		t.Fatalf("%+v", c)
	}
	if x := df212Do(t, s, TableChange{Table: id, Refs: []TableRefChange{{Name: "old", Remove: true}}, Expire: &TableExpire{Keep: 1}, Keep: 1}); x.Expired != 1 || x.FilesDeleted != 2 || x.OldGenerations != 1 {
		t.Fatalf("%+v", x)
	}
	gone := 0
	collect()
	for _, k := range []string{"0", "1", "2"} {
		if n := df212Chunks(s, want[k]); n == 0 {
			gone++
		}
	}
	if gone != 3 || df212Chunks(s, want["3"]) == 0 || !slices.Equal(read(s, id, ""), []string{"3"}) {
		t.Fatalf("%d of 3 contents were freed", gone)
	}
}

// df212Chunks counts how many of a content's chunks the store has, but for short ones: the first four bytes of all Parquet files are one.
func df212Chunks(s *Store, b []byte) (n int) {
	c := newCDCChunker(bytes.NewReader(b))
	defer c.release()
	for {
		p, err := c.nextView()
		if err != nil {
			return n
		}
		if _, err := s.casStat(sha256.Sum256(p)); err == nil && len(p) >= 1<<10 {
			n++
		}
	}
}

// TestDF212Service: the operations on a server and by the commands, on a server and on a store; an owner has its own tables only; Iceberg's
// readers get the files by the names in the metadata.
func TestDF212Service(t *testing.T) {
	rng := rand.New(rand.NewPCG(212, 8))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	for _, b := range []string{"mine", "other"} {
		mustOK(t, s.CreateBucket(b))
	}
	names := [4]string{"id", "at", "city", "v"}
	for i := range 6 {
		d := df212Data{rows: 5, day: df212Day0 + int64(i), lo: int64(i * 10), hi: int64(i*10 + 5), city: "Ulm", names: names}
		df212Put(t, s, "mine", fmt.Sprintf("in/%d.parquet", i), d.bytes(rng))
		df212Put(t, s, "other", fmt.Sprintf("%d.parquet", i), d.bytes(rng))
	}
	online := func(cfg syncClientConfig) func(op string, q url.Values, body []byte) (json.RawMessage, error) {
		return func(op string, q url.Values, body []byte) (json.RawMessage, error) {
			method, name, _ := strings.Cut(op, " ")
			resp, data, err := cfg.signAndDo(context.Background(), method, zeros3TablePrefix+name+"?"+q.Encode(), body, nil)
			if err == nil {
				err = volReplyError(name, resp, data)
			}
			return data, err
		}
	}
	offline := func(op string, q url.Values, body []byte) (json.RawMessage, error) {
		v, err := s.tableOp(context.Background(), nil, op, q.Encode(), body)
		if err != nil {
			return nil, err
		}
		return json.Marshal(v)
	}
	run := func(call func(string, url.Values, []byte) (json.RawMessage, error), cmd string, x TableChange, a tableArgs) (string, error) {
		var b bytes.Buffer
		err := tableCommand(cmd, &x, &a, call, &b)
		return b.String(), err
	}
	df184Do(t, s, OwnerRequest{Op: "create", Name: "team"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "team", Roots: []string{"bucket:mine"}})
	team := cfg
	team.Endpoint += zeros3OwnerPrefix + "team"
	other := df212Do(t, s, TableChange{Create: true, Add: []TableAdd{{From: ComposeSource{Bucket: "other", Prefix: ""}}}})
	for i, call := range []func(string, url.Values, []byte) (json.RawMessage, error){online(cfg), offline, online(team)} {
		add := must2(parseTableFile("s3://mine/in/"))
		out, err := run(call, "create", TableChange{Create: true, Add: []TableAdd{add}, Partition: &[]TablePartition{{Column: "at", Transform: "day"}}}, tableArgs{})
		mustOK(t, err)
		var r TableCommit
		mustOK(t, json.Unmarshal([]byte(out), &r))
		w := must2(parseTableWhere("id >= 42"))
		out, err = run(call, "files", TableChange{Table: r.Table}, tableArgs{where: []TableTerm{w}, stats: true})
		mustOK(t, err)
		var x TableScan
		mustOK(t, json.Unmarshal([]byte(out), &x))
		if len(x.Files) != 2 || x.Files[0].Columns["id"].Lower != "40" || x.Schema.byPath("city") == nil || *x.Files[1].Partition["at_day"] != "2023-12-14" {
			t.Fatalf("%d: %s", i, out)
		}
		for _, cmd := range []string{"show", "snapshots", "metadata", "check", "list"} {
			if out, err = run(call, cmd, TableChange{Table: r.Table}, tableArgs{deep: true}); err != nil || !strings.Contains(out, r.Table) {
				t.Fatalf("%d %s: %v %s", i, cmd, err, out)
			}
			if cmd == "list" && strings.Contains(out, other.Table) == (i == 2) {
				t.Fatalf("%d: tables of others: %s", i, out)
			}
		}
		called := "a.b"
		df212Do(t, s, TableChange{Table: r.Table, Properties: map[string]*string{tableNameProp: &called}})
		out, err = run(call, "fork", TableChange{Table: r.Table}, tableArgs{})
		mustOK(t, err)
		var f TableCommit
		mustOK(t, json.Unmarshal([]byte(out), &f))
		if l := must2(s.Tables()); slices.ContainsFunc(l, func(i TableInfo) bool { return i.Table == f.Table && i.Name != "" }) || !slices.ContainsFunc(l, func(i TableInfo) bool { return i.Table == r.Table && i.Name == "a.b" }) {
			t.Fatalf("%+v", l)
		}
		if f.Table == r.Table || (s.ownerOf("tree", f.Table) != nil) != (i == 2) || (s.ownerOf("tree", r.Table) != nil) != (i == 2) {
			t.Fatalf("%d: whose are they? %s", i, out)
		}
		// By the addresses of the metadata, over S3.
		at := func(uri string) []byte {
			b, k, err := tableAddress(uri)
			mustOK(t, err)
			resp, data, err := map[bool]syncClientConfig{true: team, false: cfg}[i == 2].signAndDo(context.Background(), http.MethodGet, syncObjectPath(b, k), nil, nil)
			if err != nil || resp.StatusCode != http.StatusOK {
				t.Fatal(uri, err, resp)
			}
			return data
		}
		m := must2(parseTableMetadata(at(f.Metadata)))
		if m.Location != tableLocation(f.Table) || m.UUID != f.Table {
			t.Fatalf("%+v", m)
		}
		for _, l := range must2(tableParseList(at(m.snapshot(*m.Current).List))) {
			for _, d := range must2(tableParseLeaf(at(l.path), &l, must2(m.partTypes(m.spec(l.spec))))).files {
				if b := at(d.path); int64(len(b)) != d.size || !strings.HasPrefix(d.path, tableLocation(f.Table)+"/data/at_day=") {
					t.Fatalf("%+v", d)
				}
			}
		}
	}
	for _, x := range []struct {
		op, q, body, code string
		cfg               syncClientConfig
	}{
		{"GET show", "table=" + other.Table, "", "NoSuchTable", team},
		{"POST commit", "", `{"table":"` + other.Table + `","remove_all":true}`, "NoSuchTable", team},
		{"POST commit", "", `{"create":true,"add":[{"from":{"bucket":"other","key":"1.parquet"}}]}`, "NoSuch", team},
		{"POST fork", "table=" + other.Table, "", "NoSuchTable", team},
		{"POST commit", "", `{"table":"` + other.Table + `","remov_all":true}`, "InvalidArgument", cfg},
		{"POST commit", "x=1", `{}`, "InvalidArgument", cfg},
		{"GET files", "table=" + other.Table + "&where=[{\"column\":\"id\"}]", "", "InvalidArgument", cfg},
		{"GET files", "table=" + other.Table + "&ref=none", "", "NoSuchTable", cfg},
		{"GET nothing", "", "", "InvalidArgument", cfg},
	} {
		method, name, _ := strings.Cut(x.op, " ")
		q, _ := url.ParseQuery(x.q)
		resp, data, err := x.cfg.signAndDo(context.Background(), method, zeros3TablePrefix+name+"?"+q.Encode(), []byte(x.body), nil)
		if mustOK(t, err); resp.StatusCode < 400 || !strings.Contains(string(data), x.code) {
			t.Errorf("%+v: %d %s", x, resp.StatusCode, data)
		}
	}
	for x, want := range map[string]string{"a>=5": ">=", "a == 5": "=", "a is null": "is_null", "a is not null": "not_null", "a!=b=c": "!="} {
		if w, err := parseTableWhere(x); err != nil || w.Op != want || w.Column != "a" {
			t.Errorf("%s: %+v %v", x, w, err)
		}
	}
}

// TestDF212Names: a rename keeps the field, old files are read by their names, and a name comes back only where no old file means something else.
func TestDF212Names(t *testing.T) {
	rng := rand.New(rand.NewPCG(212, 9))
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	for _, ids := range []bool{false, true} {
		names := [4]string{"id", "at", "city", "v"}
		d := df212Data{rows: 4, day: df212Day0, lo: 7, hi: 9, city: "Ulm", names: names, ids: ids}
		a := df212Put(t, s, "b", fmt.Sprintf("a%v.parquet", ids), d.bytes(rng))
		id := df212Do(t, s, TableChange{Create: true, Add: []TableAdd{a}}).Table
		r := df212Do(t, s, TableChange{Table: id, Evolve: []TableEvolve{{Op: "rename", Path: "v", To: "value"}, {Op: "drop", Path: "city"}, {Op: "widen", Path: "value", Type: &iceType{kind: "long"}}}})
		f, x := df212Files(t, s, id, TableScanOptions{Stats: true, Where: []TableTerm{df212Term("value", "=", "8")}})
		if len(f) != 1 || r.Schema != 1 || x.Files[0].Columns["value"].Lower != "7" || len(x.Files[0].Columns) != 3 {
			t.Fatalf("%+v", x)
		}
		// Going back to the same columns is the same schema again, and so is the specification.
		if r := df212Do(t, s, TableChange{Table: id, Evolve: []TableEvolve{{Op: "rename", Path: "value", To: "v"}}}); r.Schema != 2 {
			t.Fatalf("%+v", r)
		}
		if r := df212Do(t, s, TableChange{Table: id, Evolve: []TableEvolve{{Op: "rename", Path: "v", To: "value"}}}); r.Schema != 1 {
			t.Fatalf("%+v", r)
		}
		_, err := s.TableChange(context.Background(), TableChange{Table: id, Evolve: []TableEvolve{{Op: "add", Path: "city", Type: &iceType{kind: "long"}}}})
		if (err == nil) != ids {
			t.Fatalf("numbers %v, city again: %v", ids, err)
		}
		v := must2(s.tableOpen(id, 0))
		mapped := v.meta.Properties[tableMapping]
		v.close()
		if (mapped != "") == ids {
			t.Fatalf("mapping %q", mapped)
		}
		if !ids {
			var l []iceName
			mustOK(t, json.Unmarshal([]byte(mapped), &l))
			if len(l) != 4 || !slices.Equal(l[3].Names, []string{"v", "value"}) || !slices.Equal(l[2].Names, []string{"city"}) {
				t.Fatalf("%s", mapped)
			}
			// An old file that comes late is understood, too, and one with both names is not.
			d.lo, d.hi = 1, 2
			df212Do(t, s, TableChange{Table: id, Add: []TableAdd{df212Put(t, s, "b", "late.parquet", d.bytes(rng))}})
			both := df212Parquet(rng, 3, []df212Col{{name: "id", phys: 2, need: true}, {name: "v", phys: 2}, {name: "value", phys: 2}}, nil, 0)
			if _, err := s.TableChange(context.Background(), TableChange{Table: id, Add: []TableAdd{df212Put(t, s, "b", "both.parquet", both)}}); !errors.Is(err, errTable) || !strings.Contains(err.Error(), "same field") {
				t.Fatal(err)
			}
		}
	}
}

// TestDF212Avro: schemas come with the files. Types that contain themselves, or each other so often that nothing takes for ever, are damage.
func TestDF212Avro(t *testing.T) {
	file := func(schema string) []byte {
		w := newAvWriter(schema, 1<<20, nil)
		w.block, w.n = make([]byte, 100), 1
		return w.done()
	}
	nest := `{"type":"record","name":"r0","fields":[{"name":"a","type":"null"}]}`
	for i := range 30 {
		nest = fmt.Sprintf(`{"type":"record","name":"r%d","fields":[{"name":"a","type":%s},{"name":"b","type":"r%d"},{"name":"c","type":"r%d"}]}`, i+1, nest, i, i)
	}
	for _, x := range []string{`{"type":"record","name":"x","fields":[{"name":"a","type":"x"}]}`, `{"type":"record","name":"x","fields":[{"name":"a","type":{"type":"array","items":"x"}}]}`, nest, `{"type":"array","items":"null"}`, `7`, `[]`} {
		at := time.Now()
		if _, err := tableParseList(file(x)); !errors.Is(err, errTableFile) || time.Since(at) > 5*time.Second {
			t.Errorf("%.60s: %v after %v", x, err, time.Since(at))
		}
	}
}

func FuzzDF212Avro(f *testing.F) {
	spec := &iceSpec{Fields: []icePart{{1, 1000, "a b", "identity"}, {2, 1001, "d", "identity"}}}
	types := []*iceType{{kind: "string"}, {kind: "decimal", p: 9, s: 2}}
	file := tableFile{status: 1, snap: 5, seq: 6, fsq: 6, path: "s3://x/y", format: "PARQUET", part: [][]byte{[]byte("q"), {1, 2}}, rows: 3, size: 4, sizes: []iceCount{{1, 2}}, lower: []iceBound{{1, []byte("x")}}, splits: []int64{4}, sort: -1}
	schema := &iceSchema{fields: []iceField{{id: 1, name: "a", typ: types[0]}, {id: 2, name: "d", typ: types[1]}}}
	leaf := tableEncodeLeaf([]tableFile{file, file}, schema, spec, types)
	f.Add(leaf)
	f.Add(tableEncodeList([]tableManifest{{path: "s3://x/m", length: 9, added: 1, sums: []tableSummary{{true, 0, []byte("a"), []byte("b")}, {false, -1, nil, nil}}}}, 1, 2, 3))
	f.Fuzz(func(t *testing.T, b []byte) {
		if l, err := tableParseList(b); err == nil {
			x := tableEncodeList(l, 1, 0, 1)
			if m, err := tableParseList(x); err != nil || len(m) != len(l) {
				t.Fatal(err)
			}
		}
		l, err := tableParseLeaf(b, &tableManifest{}, types)
		if err != nil {
			return
		}
		for _, x := range l.files {
			if len(x.part[1]) > iceDecimalSize(9) {
				return
			}
		}
		m, err := tableParseLeaf(tableEncodeLeaf(l.files, schema, spec, types), &tableManifest{}, types)
		if err != nil || len(m.files) != len(l.files) {
			t.Fatal(err)
		}
	})
}

// FuzzDF212Metadata: what is read as metadata is written and read again as the same, and has all that the engine looks up in it.
func FuzzDF212Metadata(f *testing.F) {
	m := newTableMetadata("x")
	m.Schemas = []*iceSchema{{fields: []iceField{{id: 1, name: "a", typ: &iceType{kind: "long"}}, {id: 2, name: "s", typ: &iceType{kind: "list", fields: []iceField{{id: 3, name: "element", typ: &iceType{kind: "string"}}}}}}}}
	m.Specs[0].Fields = []icePart{{1, 1000, "b", "bucket[4]"}}
	id := int64(7)
	m.Snapshots, m.Current = []*tableSnapshot{{ID: 7, Seq: 1, List: "s3://x/y"}}, &id
	f.Add(must2(json.Marshal(m)))
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := parseTableMetadata(b)
		if err != nil {
			return
		}
		m.at(0, "", "")
		for _, s := range m.Specs {
			must2(m.partTypes(s))
		}
		c, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		n, err := parseTableMetadata(c)
		if err != nil || !bytes.Equal(must2(json.Marshal(n)), c) {
			t.Fatalf("%v: %s", err, c)
		}
	})
}

func FuzzDF212Footer(f *testing.F) {
	rng := rand.New(rand.NewPCG(212, 10))
	d := df212Data{rows: 4, day: df212Day0, lo: 7, hi: 9, city: "Ulm", names: [4]string{"id", "at", "city", "v"}}
	b := d.bytes(rng)
	f.Add(b[len(b)-600:])
	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := pqRead(int64(len(b)), func(off, n int64) ([]byte, error) {
			if off < 0 || n < 0 || off+n > int64(len(b)) {
				t.Fatal("a read outside of the file")
			}
			return b[off : off+n], nil
		})
		if err != nil {
			return
		}
		s := &iceSchema{}
		n := 0
		for _, c := range p.columns {
			if c.typ != nil {
				s.fields = append(s.fields, iceField{name: c.name, typ: c.iceTypeOf(func(*icePQColumn) int { return 0 })})
			}
		}
		iceNumber(s.fields, func() int { n++; return n })
		if _, err := s.check(); err != nil {
			return
		}
		m := &tableMetadata{Schemas: []*iceSchema{s}, Properties: map[string]string{}}
		if mt, _, err := m.match(p, s); err == nil {
			var x tableFile
			mt.fill(&x)
			for i := range x.lower {
				if u := iceBoundOf(x.upper, x.lower[i].id); u != nil && m.column(x.lower[i].id).typ.compare(x.lower[i].b, u) > 0 {
					t.Fatal("bounds the wrong way round")
				}
			}
		}
	})
}

// TestDF212Catalog: commits as an Iceberg writer sends them, made here: a table with its content at once, snapshots that follow each other in one
// commit, conditions that are over, and what is refused. The writer's manifests are its own; the table's are not.
func TestDF212Catalog(t *testing.T) {
	rng := rand.New(rand.NewPCG(212, 11))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("wh"))
	call := func(method, path string, body any, want int) map[string]any {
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
		out := map[string]any{}
		json.Unmarshal(data, &out)
		return out
	}
	type M = map[string]any
	if x := call("GET", "config?warehouse=wh", nil, 200); x["overrides"].(M)["prefix"] != "wh" {
		t.Fatal(x)
	}
	call("GET", "config?warehouse=none", nil, 400)
	names := [4]string{"id", "at", "city", "v"}
	schema := M{"type": "struct", "schema-id": 0, "fields": []M{{"id": 1, "name": "id", "required": true, "type": "long"}, {"id": 2, "name": "at", "required": false, "type": "timestamptz"},
		{"id": 3, "name": "city", "required": false, "type": "string"}, {"id": 4, "name": "v", "required": false, "type": "int"}}}
	create := M{"name": "u", "schema": schema, "stage-create": true, "partition-spec": M{"spec-id": 0, "fields": []M{{"source-id": 2, "field-id": 1000, "name": "d", "transform": "day"}}}}
	staged := call("POST", "wh/namespaces/n/tables", create, 200)["metadata"].(M)
	id, stage := staged["table-uuid"].(string), staged["location"].(string)
	if l := must2(s.Tables()); len(l) != 0 || !strings.HasPrefix(stage, "s3://wh/_tables/") {
		t.Fatalf("%+v %s", l, stage)
	}
	// The writer's side.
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
		d := df212Data{rows: int64(n), day: df212Day0 + day, lo: int64(n), hi: int64(n), city: "Ulm", names: names, ids: true}
		b := d.bytes(rng)
		return tableFile{status: tableAdded, path: put(fmt.Sprintf("data/%d.parquet", n), b), format: "PARQUET", part: [][]byte{df212Int(df212Day0 + day)}, rows: int64(n), size: int64(len(b)), sort: -1}
	}
	manifest := func(snap, seq int64, files ...tableFile) tableManifest {
		m := tableManifest{spec: 0, snap: snap, seq: seq, minSeq: seq}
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
		x := M{"snapshot-id": snap, "sequence-number": seq, "timestamp-ms": time.Now().UnixMilli(), "summary": M{"operation": op, "writer": "test", "total-records": "999"}, "schema-id": 0,
			"manifest-list": put(fmt.Sprintf("metadata/snap-%d.avro", snap), tableEncodeList(l, snap, parent, seq))}
		if parent != 0 {
			x["parent-snapshot-id"] = parent
		}
		return M{"action": "add-snapshot", "snapshot": x}
	}
	ref := func(name string, snap int64) M {
		return M{"action": "set-snapshot-ref", "ref-name": name, "type": "branch", "snapshot-id": snap}
	}
	count := func() (int, int64) {
		f, x := df212Files(t, s, id, TableScanOptions{})
		return len(f), x.Plan.Records
	}
	a, b := file(0), file(1)
	first := M{"requirements": []M{{"type": "assert-create"}}, "updates": []M{{"action": "assign-uuid", "uuid": id}, {"action": "upgrade-format-version", "format-version": 2}, {"action": "add-schema", "schema": schema},
		{"action": "set-current-schema", "schema-id": -1}, {"action": "add-spec", "spec": create["partition-spec"]}, {"action": "set-default-spec", "spec-id": -1}, {"action": "set-location", "location": stage},
		{"action": "set-properties", "updates": M{"x": "y"}}, snapshot(11, 0, 1, "append", manifest(11, 1, a, b)), ref("main", 11)}}
	res := call("POST", "wh/namespaces/n/tables/u", first, 200)
	if k, r := count(); k != 2 || r != a.rows+b.rows || res["metadata"].(M)["current-snapshot-id"].(float64) != 11 || res["metadata"].(M)["location"] != stage {
		t.Fatalf("%d files, %v", k, res)
	}
	call("POST", "wh/namespaces/n/tables/u", first, 409)
	call("POST", "wh/namespaces/n/tables", create, 409)
	if page := must2(s.ListObjectsV2("wh", "", "", "", 100)); len(page.contents) != 0 {
		t.Fatalf("the writer's files are left: %+v", page.contents)
	}
	// Two snapshots in one commit, as an overwrite has them: the second one also takes out a file that the first one brought.
	v := must2(s.tableOpen(id, 0))
	rows := must2(v.manifests(v.meta.snapshot(11)))
	live := must2(v.leaf(&rows[0])).files
	v.close()
	gone, stays := live[0], live[1]
	gone.status, stays.status = tableDeleted, tableKept
	c, d, e := file(2), file(3), file(4)
	one := manifest(12, 2, c, d)
	c.status = tableDeleted
	d.status = tableKept
	two := manifest(13, 3, e, c, d)
	commit := M{"requirements": []M{{"type": "assert-table-uuid", "uuid": id}, {"type": "assert-ref-snapshot-id", "ref": "main", "snapshot-id": 11}},
		"updates": []M{snapshot(12, 11, 2, "delete", one, manifest(12, 2, gone, stays)), snapshot(13, 12, 3, "append", two, manifest(13, 3, stays)), ref("main", 13)}}
	call("POST", "wh/namespaces/n/tables/u", commit, 200)
	if k, r := count(); k != 3 || r != stays.rows+d.rows+e.rows {
		t.Fatalf("%d files, %d rows", k, r)
	}
	call("POST", "wh/namespaces/n/tables/u", commit, 409)
	ck := must2(s.TableCheck(id, 0, true))
	if len(ck.Problems)+len(ck.Unused) > 0 || ck.Snapshots != 3 {
		t.Fatalf("%+v", ck)
	}
	v = must2(s.tableOpen(id, 0))
	if x := v.meta.snapshot(13).Summary; x["writer"] != "test" || x["total-records"] == "999" || x["operation"] != "append" || v.meta.Properties["x"] != "y" || v.meta.Properties[tableNameProp] != "n.u" {
		t.Fatalf("%+v", v.meta)
	}
	v.close()
	gen := must2(s.FileTreeRootAt(id, 0)).Gen
	f := file(5)
	lied := f
	lied.rows++
	wrong := file(6)
	wrong.part = [][]byte{df212Int(df212Day0)}
	far := f
	far.path = "s3://wh/elsewhere.parquet"
	deletes := manifest(14, 4, f)
	deletes.content = 1
	at := func(x string, v any) M {
		return M{"type": "assert-" + x, map[string]string{"ref-snapshot-id": "snapshot-id", "current-schema-id": "current-schema-id", "default-spec-id": "default-spec-id", "last-assigned-field-id": "last-assigned-field-id"}[x]: v, "ref": "main"}
	}
	add := func(m tableManifest) func() []M {
		return func() []M { return []M{snapshot(14, 13, 4, "append", m), ref("main", 14)} }
	}
	do := func(l ...M) func() []M { return func() []M { return l } }
	for i, c := range []struct {
		require M
		updates func() []M // when its turn comes: they all have the same names
		code    int
	}{
		{at("ref-snapshot-id", 11), add(manifest(14, 4, f)), 409},
		{at("ref-snapshot-id", nil), add(manifest(14, 4, f)), 409},
		{at("current-schema-id", 7), do(), 409},
		{at("default-spec-id", 7), do(), 409},
		{at("last-assigned-field-id", 3), do(), 409},
		{M{"type": "assert-table-uuid", "uuid": newUUIDv7()}, do(), 409},
		{M{"type": "assert-magic"}, do(M{"action": "set-properties", "updates": M{"a": "b"}}), 400},
		{at("ref-snapshot-id", 13), do(M{"action": "magic"}), 400},
		{at("ref-snapshot-id", 13), add(manifest(14, 4, lied)), 400},
		{at("ref-snapshot-id", 13), add(manifest(14, 4, wrong)), 400},
		{at("ref-snapshot-id", 13), add(manifest(14, 4, far)), 400},
		{at("ref-snapshot-id", 13), add(deletes), 400},
		{at("ref-snapshot-id", 13), func() []M { return []M{snapshot(14, 12, 4, "append", manifest(14, 4, f)), ref("main", 14)} }, 409},
		{at("ref-snapshot-id", 13), func() []M { return []M{snapshot(14, 13, 4, "append", manifest(14, 4, f))} }, 400},
		{at("ref-snapshot-id", 13), do(M{"action": "set-location", "location": "s3://wh/x"}), 400},
		{at("ref-snapshot-id", 13), do(M{"action": "add-schema", "schema": M{"type": "struct", "schema-id": 1, "fields": []M{{"id": 1, "name": "id", "required": true, "type": "int"}, {"id": 2, "name": "at", "required": false, "type": "timestamptz"}}}}, M{"action": "set-current-schema", "schema-id": -1}), 400},
		{at("ref-snapshot-id", 13), do(M{"action": "add-schema", "schema": M{"type": "struct", "schema-id": 1, "fields": []M{{"id": 1, "name": "id", "required": true, "type": "long"}}}}, M{"action": "set-current-schema", "schema-id": -1}), 400},
	} {
		if x := call("POST", "wh/namespaces/n/tables/u", M{"requirements": []M{c.require}, "updates": c.updates()}, c.code); x["error"].(M)["message"] == "" {
			t.Fatal(i, x)
		}
		if g := must2(s.FileTreeRootAt(id, 0)).Gen; g != gen {
			t.Fatalf("%d changed the table", i)
		}
	}
	grown := M{"type": "struct", "schema-id": 1, "fields": append(slices.Clone(schema["fields"].([]M))[1:4:4], M{"id": 1, "name": "key", "required": true, "type": "long"}, M{"id": 5, "name": "id", "required": false, "type": "string"})}
	order := M{"order-id": 1, "fields": []M{{"source-id": 1, "transform": "identity", "direction": "asc", "null-order": "nulls-first"}}}
	call("POST", "wh/namespaces/n/tables/u", M{"requirements": []M{at("current-schema-id", 0)}, "updates": []M{{"action": "add-schema", "schema": grown}, {"action": "set-current-schema", "schema-id": -1},
		{"action": "add-sort-order", "sort-order": order}, {"action": "set-default-sort-order", "sort-order-id": -1}, {"action": "remove-properties", "removals": []string{"x"}},
		{"action": "set-snapshot-ref", "ref-name": "t", "type": "tag", "snapshot-id": 12}}}, 200)
	v = must2(s.tableOpen(id, 0))
	if sc := v.meta.schema(v.meta.CurrentSchema); v.meta.CurrentSchema != 1 || sc.byPath("key").id != 1 || sc.byPath("id").id != 5 || v.meta.LastColumn != 5 || v.meta.DefaultSort != 1 || v.meta.Refs["t"].Type != "tag" || v.meta.Properties["x"] != "" {
		t.Fatalf("%+v", v.meta)
	}
	v.close()
	call("POST", "wh/namespaces/n/tables/u", M{"requirements": []M{}, "updates": []M{{"action": "remove-snapshot-ref", "ref-name": "t"}, {"action": "remove-snapshots", "snapshot-ids": []int64{11}}}}, 200)
	if ck := must2(s.TableCheck(id, 0, true)); ck.Snapshots != 2 || len(ck.Problems)+len(ck.Unused) > 0 {
		t.Fatalf("%+v", ck)
	}
	// Names.
	create["name"], create["stage-create"] = "w", false
	call("POST", "wh/namespaces/n/tables", create, 200)
	if x := call("GET", "wh/namespaces/n/tables", nil, 200)["identifiers"].([]any); len(x) != 2 {
		t.Fatal(x)
	}
	if x := call("GET", "wh/namespaces", nil, 200)["namespaces"].([]any); len(x) != 1 {
		t.Fatal(x)
	}
	call("HEAD", "wh/namespaces/n/tables/w", nil, 204)
	call("HEAD", "wh/namespaces/n/tables/none", nil, 404)
	call("GET", "wh/namespaces/n/tables/none", nil, 404)
	call("DELETE", "wh/namespaces/n/tables/u", nil, 204)
	call("GET", "wh/namespaces/n/tables/u", nil, 404)
	if k, _ := count(); k != 3 {
		t.Fatal("a table without a name is a table")
	}
	call("DELETE", "wh/namespaces/n/tables/w?purgeRequested=true", nil, 204)
	if l := must2(s.Tables()); len(l) != 1 {
		t.Fatalf("%+v", l)
	}
	// A body whose digest is in the signature only: taken here, with the same strictness, and nowhere else.
	for _, c := range []struct {
		path, body, sent string
		code             int
	}{{zeros3IcebergPrefix + "wh/namespaces", `{"namespace":["q"]}`, `{"namespace":["q"]}`, 200}, {zeros3IcebergPrefix + "wh/namespaces", `{"namespace":["q"]}`, `{"namespace":["r"]}`, 403}, {zeros3TablePrefix + "commit", `{}`, `{}`, 403}} {
		req := must2(http.NewRequest("POST", cfg.Endpoint+c.path, strings.NewReader(c.sent)))
		df212Sign(req, cfg, []byte(c.body))
		resp := must2(http.DefaultClient.Do(req))
		resp.Body.Close()
		if resp.StatusCode != c.code {
			t.Errorf("%+v: %d", c, resp.StatusCode)
		}
	}
}

// df212Sign is SigV4 with the body's digest in the canonical request alone.
func df212Sign(req *http.Request, cfg syncClientConfig, body []byte) {
	now := time.Now().UTC()
	date, day := now.Format("20060102T150405Z"), now.Format("20060102")
	req.Header.Set("X-Amz-Date", date)
	mac := func(k []byte, x string) []byte { h := hmac.New(sha256.New, k); h.Write([]byte(x)); return h.Sum(nil) }
	sum := sha256.Sum256(body)
	canonical := fmt.Sprintf("POST\n%s\n\nhost:%s\nx-amz-date:%s\n\nhost;x-amz-date\n%x", req.URL.Path, req.URL.Host, date, sum)
	scope := day + "/" + cfg.Region + "/s3/aws4_request"
	csum := sha256.Sum256([]byte(canonical))
	k := mac(mac(mac(mac([]byte("AWS4"+cfg.Creds.SecretAccessKey), day), cfg.Region), "s3"), "aws4_request")
	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=host;x-amz-date, Signature=%x", cfg.Creds.AccessKeyID, scope, mac(k, fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%x", date, scope, csum))))
}
