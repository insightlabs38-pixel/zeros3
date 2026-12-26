package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// ---- predicates ---------------------------------------------------------------------------------

// TableTerm is a condition on a column; several hold together. No comparison holds for null or for what is no number.
type TableTerm struct {
	Column string            `json:"column"`
	Op     string            `json:"op"` // = != < <= > >= in is_null not_null
	Value  json.RawMessage   `json:"value,omitempty"`
	Values []json.RawMessage `json:"values,omitempty"` // in
}

type tableCond struct {
	id   int
	typ  *iceType
	op   string
	vals [][]byte
}

type tableFilter struct {
	m     *tableMetadata
	conds []tableCond
}

func (m *tableMetadata) filter(terms []TableTerm, schema *iceSchema) (*tableFilter, error) {
	f := &tableFilter{m: m}
	for _, x := range terms {
		c := schema.byPath(x.Column)
		if c == nil || c.typ.nested() {
			return nil, tableErr("where: there is no column %q with single values", x.Column)
		}
		for in := schema.holder(c.id); in != 0; in = schema.holder(in) {
			if _, h := schema.byID(in); h.typ.kind != "struct" {
				return nil, tableErr("where: a row has many of %s", x.Column)
			}
		}
		vals, n := x.Values, len(x.Values)
		if x.Value != nil {
			vals, n = append([]json.RawMessage{x.Value}, vals...), n+1
		}
		ok := false
		switch x.Op {
		case "=", "!=", "<", "<=", ">", ">=":
			ok = n == 1 && x.Value != nil
		case "in":
			ok = n > 0 && x.Value == nil && n <= 10000
		case "is_null", "not_null":
			ok = n == 0
		}
		if !ok {
			return nil, tableErr("where: %s %s is no condition with %d values", x.Column, x.Op, n)
		}
		t := tableCond{id: c.id, typ: c.typ, op: x.Op}
		for _, v := range vals {
			text := string(v)
			if len(v) > 0 && v[0] == '"' {
				if err := json.Unmarshal(v, &text); err != nil {
					return nil, tableErr("where: %v", err)
				}
			}
			b, err := c.typ.parse(text)
			if err != nil {
				return nil, fmt.Errorf("where: %s: %w", x.Column, err)
			}
			t.vals = append(t.vals, b)
		}
		f.conds = append(f.conds, t)
	}
	return f, nil
}

// tableRange is what is known of some values: lo and hi hold all of them that are not null.
type tableRange struct {
	lo, hi      []byte
	null, value int8 // whether some are null, and whether some are not: 1 yes, 0 no, -1 not known
	nan         int8
}

// may reports whether a value in r may meet the condition; all whether each does. A partition's value stands for many: with rough it is known only
// that a value on this side of it has a partition on the same side, or the same one.
func (c *tableCond) may(t *iceType, op string, vals [][]byte, r tableRange) bool {
	switch op {
	case "is_null":
		return r.null != 0
	case "not_null":
		return r.value != 0
	}
	if r.value == 0 {
		return false
	}
	if r.lo == nil || r.hi == nil {
		return true
	}
	in := func(v []byte) bool { return t.compare(r.lo, v) <= 0 && t.compare(v, r.hi) <= 0 }
	switch op {
	case "=", "in":
		return slices.ContainsFunc(vals, in)
	case "<":
		return t.compare(r.lo, vals[0]) < 0
	case "<=":
		return t.compare(r.lo, vals[0]) <= 0
	case ">":
		return t.compare(r.hi, vals[0]) > 0
	case ">=":
		return t.compare(r.hi, vals[0]) >= 0
	}
	return true
}

func (c *tableCond) all(t *iceType, r tableRange) bool {
	switch c.op {
	case "is_null":
		return r.value == 0
	case "not_null":
		return r.null == 0
	}
	if r.null != 0 || r.lo == nil || r.hi == nil || t.floating() && r.nan != 0 {
		return false
	}
	lo, hi := func(v []byte) int { return t.compare(r.lo, v) }, func(v []byte) int { return t.compare(r.hi, v) }
	switch v := c.vals[0]; c.op {
	case "=", "in":
		return t.compare(r.lo, r.hi) == 0 && slices.ContainsFunc(c.vals, func(v []byte) bool { return lo(v) == 0 })
	case "!=":
		return lo(v) > 0 || hi(v) < 0
	case "<":
		return hi(v) < 0
	case "<=":
		return hi(v) <= 0
	case ">":
		return lo(v) > 0
	case ">=":
		return lo(v) >= 0
	}
	return false
}

// parts asks the same of a partition field's values.
func (c *tableCond) mayPart(p *icePart, res *iceType, r tableRange) bool {
	if p.Transform == "void" {
		return true
	}
	if c.op == "is_null" || c.op == "not_null" {
		return c.may(res, c.op, nil, r)
	}
	op := c.op
	if p.Transform != "identity" {
		switch {
		case op == "!=":
			return r.value != 0
		case op == "=" || op == "in":
		case !p.monotone():
			return r.value != 0
		case op == "<":
			op = "<="
		case op == ">":
			op = ">="
		}
	}
	vals := make([][]byte, len(c.vals))
	for i, v := range c.vals {
		vals[i] = p.apply(c.typ, v)
	}
	return c.may(res, op, vals, r)
}

func (c *tableCond) allPart(p *icePart, res *iceType, r tableRange) bool {
	switch {
	case p.Transform == "void":
		return false
	case p.Transform == "identity" || c.op == "is_null" || c.op == "not_null":
		return c.all(res, r)
	case p.monotone() && r.value == 1 && r.null == 0 && len(c.vals) == 1:
		v := p.apply(c.typ, c.vals[0])
		switch c.op {
		case "<", "<=":
			return res.compare(r.hi, v) < 0
		case ">", ">=":
			return res.compare(r.lo, v) > 0
		}
	}
	return false
}

func (f *tableFilter) manifest(m *tableManifest) bool {
	spec := f.m.spec(m.spec)
	types, err := f.m.partTypes(spec)
	if err != nil || len(m.sums) != len(types) {
		return true
	}
	for i := range spec.Fields {
		s := &m.sums[i]
		r := tableRange{lo: s.lo, hi: s.hi, value: -1, null: map[bool]int8{true: 1}[s.null], nan: s.nan}
		if s.lo == nil && s.nan <= 0 && !types[i].floating() {
			r.value = 0
		}
		for j := range f.conds {
			if c := &f.conds[j]; c.id == spec.Fields[i].Source && !c.mayPart(&spec.Fields[i], types[i], r) {
				return false
			}
		}
	}
	return true
}

// file reports whether a row of the file may meet all conditions, or with every whether each row does.
func (f *tableFilter) file(d *tableFile, spec *iceSpec, every bool) bool {
	types, err := f.m.partTypes(spec)
	if err != nil {
		return !every
	}
	for j := range f.conds {
		c, holds := &f.conds[j], false
		for i := range spec.Fields {
			if spec.Fields[i].Source != c.id {
				continue
			}
			r := tableRange{lo: d.part[i], hi: d.part[i], value: 1, nan: 0}
			if d.part[i] == nil {
				r.value, r.null = 0, 1
			}
			if !c.mayPart(&spec.Fields[i], types[i], r) {
				return false
			}
			holds = holds || c.allPart(&spec.Fields[i], types[i], r)
		}
		r := tableRange{lo: iceBoundOf(d.lower, c.id), hi: iceBoundOf(d.upper, c.id), null: -1, value: -1, nan: -1}
		nulls, ok := iceCountOf(d.nulls, c.id)
		values, there := iceCountOf(d.counts, c.id)
		if ok {
			r.null = map[bool]int8{true: 1}[nulls > 0]
			if there {
				r.value = map[bool]int8{true: 1}[nulls < values]
			}
		}
		if n, ok := iceCountOf(d.nans, c.id); ok {
			r.nan = map[bool]int8{true: 1}[n > 0]
		}
		if !c.may(c.typ, c.op, c.vals, r) {
			return false
		}
		if every && !holds && !c.all(c.typ, r) {
			return false
		}
	}
	return true
}

// ---- reading a table's state ------------------------------------------------------------------------

// TableScanOptions name a state of a table and what of it is wanted.
type TableScanOptions struct {
	Generation uint64 // of the tree, 0: the head
	Snapshot   int64
	Ref        string // branch or tag
	AsOf       string // RFC 3339: what main was at that time
	Where      []TableTerm
	Stats      bool
}

// TableScan are the data files that a query of one state has to read.
type TableScan struct {
	Table      string          `json:"table"`
	Generation uint64          `json:"generation"`
	Commitment string          `json:"commitment"` // proves the state, files and all
	Snapshot   int64           `json:"snapshot_id,omitempty"`
	Seq        int64           `json:"sequence_number,omitempty"`
	Schema     *iceSchema      `json:"schema"`
	Files      []TableDataFile `json:"files"`
	Plan       TablePlanStats  `json:"plan"`
}

type TablePlanStats struct {
	Manifests     int   `json:"manifests"`
	ManifestsRead int   `json:"manifests_read"`
	Files         int   `json:"files"`        // of the state
	FilesLooked   int   `json:"files_looked"` // entries of the manifests read
	Records       int64 `json:"records"`      // in the files returned
	Bytes         int64 `json:"bytes"`        // ... their size
	MetadataFiles int64 `json:"metadata_files"`
	MetadataBytes int64 `json:"metadata_bytes"`
}

// TableDataFile is a data file of a state.
type TableDataFile struct {
	Path      string                      `json:"path"` // in the tree
	Records   int64                       `json:"records"`
	Size      int64                       `json:"size"`
	Format    string                      `json:"format"`
	Spec      int                         `json:"spec_id"`
	Partition map[string]string           `json:"partition,omitempty"`
	Snapshot  int64                       `json:"snapshot_id"` // that added it
	Seq       int64                       `json:"sequence_number"`
	Columns   map[string]TableColumnStats `json:"columns,omitempty"`

	entry *tableFile // for readers in the engine
}

// TableColumnStats is what the manifest says of a column. Bounds of text are cut, so that all values lie between them.
type TableColumnStats struct {
	Field  int    `json:"field_id"`
	Values int64  `json:"values"`
	Nulls  *int64 `json:"nulls,omitempty"`
	Size   int64  `json:"size"`
	Lower  string `json:"lower,omitempty"`
	Upper  string `json:"upper,omitempty"`
}

// TableScan plans a read of one state of a table: which files, by partitions first and then by what is known of columns.
func (s *Store) TableScan(id string, opt TableScanOptions) (*TableScan, error) {
	v, err := s.tableOpen(id, opt.Generation)
	if err != nil {
		return nil, err
	}
	defer v.close()
	return v.scan(opt)
}

func (v *tableView) scan(opt TableScanOptions) (*TableScan, error) {
	m := v.meta
	snap, err := m.at(opt.Snapshot, opt.Ref, opt.AsOf)
	if err != nil {
		return nil, err
	}
	out := &TableScan{Table: v.id, Generation: v.rd.root.Gen, Commitment: hex.EncodeToString(v.rd.root.commit[:]), Schema: m.schema(m.CurrentSchema), Files: []TableDataFile{}}
	if snap != nil {
		out.Snapshot, out.Seq = snap.ID, snap.Seq
		if r := m.Refs[opt.Ref]; (opt.Snapshot != 0 || opt.AsOf != "" || r.Type == "tag") && snap.SchemaID != nil && m.schema(*snap.SchemaID) != nil {
			out.Schema = m.schema(*snap.SchemaID) // an older state has the columns it had; a branch those of now
		}
	}
	f, err := m.filter(opt.Where, out.Schema)
	if err != nil {
		return nil, err
	}
	rows, err := v.manifests(snap)
	if err != nil {
		return nil, err
	}
	p := &out.Plan
	todo := tablePointers(rows, func(r *tableManifest) bool {
		if r.live() == 0 {
			return false
		}
		p.Manifests++
		p.Files += r.live()
		return f.manifest(r)
	})
	if i := slices.IndexFunc(todo, func(r *tableManifest) bool { return r.content != 0 }); i >= 0 {
		return nil, tableErr("snapshot %d has delete files, which are not known here", snap.ID)
	}
	p.ManifestsRead = len(todo)
	names := map[int]string{}
	iceWalk(out.Schema.fields, "", func(path string, f *iceField, _ *iceType) bool { names[f.id] = path; return true })
	err = v.leaves(todo, func(r *tableManifest, l *tableLeaf) error {
		spec := m.spec(r.spec)
		types, err := m.partTypes(spec)
		if err != nil {
			return err
		}
		for i := range l.files {
			d := &l.files[i]
			if d.status == tableDeleted {
				continue
			}
			if p.FilesLooked++; !f.file(d, spec, false) {
				continue
			}
			rel, err := v.rel(d.path)
			if err != nil {
				return err
			}
			p.Records += d.rows
			p.Bytes += d.size
			x := TableDataFile{Path: rel, Records: d.rows, Size: d.size, Format: d.format, Spec: r.spec, Snapshot: d.snap, Seq: d.seq, entry: d}
			for j := range spec.Fields {
				if x.Partition == nil {
					x.Partition = map[string]string{}
				}
				x.Partition[spec.Fields[j].Name] = spec.Fields[j].text(types[j], d.part[j])
			}
			if opt.Stats {
				x.Columns = map[string]TableColumnStats{}
				for _, c := range d.counts {
					name, f := names[c.id], m.column(c.id)
					if name == "" || f == nil {
						continue
					}
					y := TableColumnStats{Field: c.id, Values: c.n}
					if n, ok := iceCountOf(d.nulls, c.id); ok {
						y.Nulls = &n
					}
					y.Size, _ = iceCountOf(d.sizes, c.id)
					if b := iceBoundOf(d.lower, c.id); b != nil {
						y.Lower = f.typ.format(b)
					}
					if b := iceBoundOf(d.upper, c.id); b != nil {
						y.Upper = f.typ.format(b)
					}
					x.Columns[name] = y
				}
			}
			out.Files = append(out.Files, x)
		}
		return nil
	})
	p.MetadataFiles, p.MetadataBytes = v.files.get(), v.bytes.get()
	return out, err
}

// TableInfo is what `table show` prints.
type TableInfo struct {
	Table      string              `json:"table"`
	Name       string              `json:"name,omitempty"`
	Generation uint64              `json:"generation"`
	Commitment string              `json:"commitment"`
	Location   string              `json:"location"`
	Metadata   string              `json:"metadata"`
	Records    int64               `json:"records"`
	Files      int64               `json:"files"`
	Bytes      int64               `json:"bytes"`
	Snapshot   int64               `json:"snapshot_id,omitempty"`
	Schema     *iceSchema          `json:"schema,omitempty"`
	Spec       *iceSpec            `json:"partition,omitempty"`
	Properties map[string]string   `json:"properties,omitempty"`
	Refs       map[string]tableRef `json:"refs,omitempty"`
	Snapshots  []*tableSnapshot    `json:"snapshots,omitempty"`
}

func (v *tableView) info(whole bool) TableInfo {
	m := v.meta
	i := TableInfo{Table: v.id, Name: m.Properties[tableNameProp], Generation: v.rd.root.Gen, Commitment: hex.EncodeToString(v.rd.root.commit[:]),
		Location: tableLocation(v.id), Metadata: tableLocation(v.id) + "/" + tableMetaPath(v.version)}
	if m.Current != nil {
		i.Snapshot = *m.Current
		s := m.snapshot(i.Snapshot).Summary
		i.Records, _ = strconv.ParseInt(s["total-records"], 10, 64)
		i.Files, _ = strconv.ParseInt(s["total-data-files"], 10, 64)
		i.Bytes, _ = strconv.ParseInt(s["total-files-size"], 10, 64)
	}
	if whole {
		i.Schema, i.Spec, i.Properties, i.Refs, i.Snapshots = m.schema(m.CurrentSchema), m.spec(m.DefaultSpec), m.Properties, m.Refs, m.Snapshots
	}
	return i
}

// Tables lists the trees that are tables.
func (s *Store) Tables() ([]TableInfo, error) {
	out := []TableInfo{}
	ids, err := s.FileTrees()
	for _, id := range ids {
		v, err := s.tableOpen(id, 0)
		if errors.Is(err, errNoSuchTable) {
			continue
		} else if err != nil {
			return out, fmt.Errorf("%s: %w", id, err)
		}
		out = append(out, v.info(false))
		v.close()
	}
	return out, err
}

// TableCheck is what a check found.
type TableCheck struct {
	Table     string   `json:"table"`
	Snapshots int      `json:"snapshots"`
	Manifests int      `json:"manifests"`
	Files     int      `json:"files"`
	Footers   int      `json:"footers_read,omitempty"`
	Unused    []string `json:"unused,omitempty"` // files of the tree that nothing names
	Problems  []string `json:"problems,omitempty"`
}

// TableCheck compares everything the metadata of every snapshot says with the files that are there; with deep also with their footers.
func (s *Store) TableCheck(id string, gen uint64, deep bool) (*TableCheck, error) {
	v, err := s.tableOpen(id, gen)
	if err != nil {
		return nil, err
	}
	defer v.close()
	c, m := &TableCheck{Table: id, Snapshots: len(v.meta.Snapshots)}, v.meta
	bad := func(format string, a ...any) {
		if len(c.Problems) < 100 {
			c.Problems = append(c.Problems, fmt.Sprintf(format, a...))
		}
	}
	there := map[string]int64{}
	if err := v.rd.Walk("", func(i FileTreeInfo) error {
		if i.Type == 0 {
			there[i.Path] = i.Size
		}
		return nil
	}); err != nil {
		return nil, err
	}
	used := map[string]bool{tableHint: true, tableMetaPath(v.version): true}
	name := func(at, what string, size int64) string {
		rel, err := v.rel(at)
		if err != nil {
			bad("%s: %v", what, err)
			return ""
		}
		used[rel] = true
		if n, ok := there[rel]; !ok {
			bad("%s %s is missing", what, rel)
			return ""
		} else if size >= 0 && n != size {
			bad("%s %s has %d bytes, not %d", what, rel, n, size)
		}
		return rel
	}
	for _, l := range m.MetadataLog {
		name(l.File, "metadata file", -1)
	}
	seen, files := map[string]bool{}, map[string]*tableFile{}
	for _, sn := range m.Snapshots {
		if name(sn.List, "manifest list", -1) == "" {
			continue
		}
		rows, err := v.manifests(sn)
		if err != nil {
			bad("snapshot %d: %v", sn.ID, err)
			continue
		}
		live, inSnap := int64(0), map[string]bool{}
		records := int64(0)
		var ok []*tableManifest
		for i := range rows {
			if name(rows[i].path, "manifest", rows[i].length) != "" {
				ok = append(ok, &rows[i])
			}
		}
		if err := v.leaves(ok, func(r *tableManifest, l *tableLeaf) error {
			first := !seen[r.path]
			if first {
				seen[r.path] = true
				c.Manifests++
			}
			spec := m.spec(r.spec)
			types, err := m.partTypes(spec)
			if err != nil {
				return err
			}
			var x tableManifest
			x.minSeq = r.seq
			x.count(l.files, types)
			if x.added != r.added || x.kept != r.kept || x.gone != r.gone || x.rAdded != r.rAdded || x.rKept != r.rKept || x.rOut != r.rOut {
				bad("snapshot %d: manifest %s has other counts than its list says", sn.ID, r.path)
			}
			for i, t := range types {
				if i < len(r.sums) && (x.sums[i].null && !r.sums[i].null || x.sums[i].lo != nil && (r.sums[i].lo == nil || t.compare(x.sums[i].lo, r.sums[i].lo) < 0 || t.compare(x.sums[i].hi, r.sums[i].hi) > 0)) {
					bad("snapshot %d: manifest %s has partitions that its list leaves out", sn.ID, r.path)
				}
			}
			for i := range l.files {
				f := &l.files[i]
				if f.status == tableDeleted {
					continue
				}
				live, records = live+1, records+f.rows
				if inSnap[f.path] {
					bad("snapshot %d has the file %s twice", sn.ID, f.path)
				}
				inSnap[f.path] = true
				if files[f.path] == nil {
					files[f.path] = f
					c.Files++
					if rel := name(f.path, "data file", f.size); rel != "" && deep && f.format == "PARQUET" {
						c.Footers++
						if err := v.footer(rel, f, spec, types); err != nil {
							bad("data file %s: %v", rel, err)
						}
					}
				}
			}
			return nil
		}); err != nil {
			bad("snapshot %d: %v", sn.ID, err)
			continue
		}
		for k, n := range map[string]int64{"total-data-files": live, "total-records": records} {
			if x := sn.Summary[k]; x != "" && x != strconv.FormatInt(n, 10) {
				bad("snapshot %d: %s is %d, not %s", sn.ID, k, n, x)
			}
		}
	}
	for p := range there {
		if !used[p] {
			c.Unused = append(c.Unused, p)
		}
	}
	slices.Sort(c.Unused)
	return c, nil
}

// footer reads a data file's own account of itself and compares.
func (v *tableView) footer(rel string, f *tableFile, spec *iceSpec, types []*iceType) error {
	h, err := v.rd.Open(rel)
	if err != nil {
		return err
	}
	p, err := pqRead(h.Info.Size, func(off, n int64) ([]byte, error) {
		b := make([]byte, n)
		if k, err := h.ReadAt(b, off); k < len(b) {
			return nil, cmpErr(err, io.ErrUnexpectedEOF)
		}
		return b, nil
	})
	if err != nil {
		return err
	}
	if p.rows != f.rows {
		return fmt.Errorf("it has %d rows, not %d", p.rows, f.rows)
	}
	mt, _, err := v.meta.match(p, v.meta.schema(v.meta.CurrentSchema))
	if err != nil {
		return nil // a later schema may refuse it as a new file
	}
	var x tableFile
	exact := mt.fill(&x)
	for i := range spec.Fields {
		q := &spec.Fields[i]
		s, ok := exact[q.Source]
		t := v.meta.column(q.Source).typ
		if ok && s.lo != nil && s.nulls == 0 && q.monotone() && f.part[i] != nil &&
			(types[i].compare(q.apply(t, s.lo), f.part[i]) != 0 || types[i].compare(q.apply(t, s.hi), f.part[i]) != 0) {
			return fmt.Errorf("its partition %s is not %s", q.Name, q.text(types[i], f.part[i]))
		}
	}
	for _, b := range x.lower {
		if o := iceBoundOf(f.lower, b.id); o != nil && v.meta.column(b.id).typ.compare(o, b.b) > 0 {
			return fmt.Errorf("column %d has smaller values than its lower bound", b.id)
		}
	}
	for _, b := range x.upper {
		if o := iceBoundOf(f.upper, b.id); o != nil && v.meta.column(b.id).typ.compare(o, b.b) < 0 {
			return fmt.Errorf("column %d has greater values than its upper bound", b.id)
		}
	}
	return nil
}

// ---- carrying out a change -------------------------------------------------------------------------

// planned plans a change of the table's newest generation, whose turn the caller has.
func (s *Store) tablePlanned(ctx context.Context, x *TableChange, src []tableSource) (ops []FileTreeOp, res TableCommit, root *FileTreeRoot, err error) {
	v := &tableView{s: s, id: x.Table}
	if !x.Create {
		if v, err = s.tableOpen(x.Table, 0); err != nil {
			return nil, res, nil, err
		}
		root = v.rd.root
	}
	defer v.close()
	ops, res, err = v.plan(ctx, x, src)
	if root != nil {
		res.Generation, res.Commitment = root.Gen, hex.EncodeToString(root.commit[:])
	}
	return ops, res, root, err
}

func (x *TableChange) check() error {
	switch {
	case x.Create && x.Table == "":
		x.Table = newUUIDv7()
	case !validSnapshotUUID(x.Table) || isOwnerID(x.Table):
		return tableErr("a table is named by its ID")
	}
	if x.Import != nil && !x.Create {
		return tableErr("a table is imported as a new one (create)")
	}
	if x.Schema != nil && !x.Create {
		return tableErr("the schema of a table that is there changes by steps (evolve)")
	}
	if x.Keep < 0 || x.DryRun && x.Keep > 0 {
		return tableErr("keep_generations is a number, and nothing goes in a dry run")
	}
	return nil
}

// TableChange carries out a change of one table: its next generation, or nothing. Changes of one table wait for each other here, so that
// two that do not contradict each other both succeed; what contradicts is a conflict and changes nothing.
func (s *Store) TableChange(ctx context.Context, x TableChange) (res TableCommit, err error) {
	if err := x.check(); err != nil {
		return res, err
	}
	defer s.beginOp()()
	src, err := s.tableSources(ctx, &x)
	if err != nil {
		return res, err
	}
	defer s.tables.turn(x.Table)()
	for round := 0; ; round++ {
		ops, res, root, err := s.tablePlanned(ctx, &x, src)
		res.Repeats = round
		if x.DryRun && err == nil && res.Status == "committed" {
			res.Status = "planned"
		}
		if err != nil || ops == nil || x.DryRun {
			return res, err
		}
		opt := FileTreeApplyOptions{Create: x.Create, Keep: x.Keep, Fold: res.FilesDeleted > 0}
		if root != nil {
			opt.Expect, opt.Commitment = root.Gen, root.commit
		}
		fireTestHook(hookTablePlanned)
		a, err := s.FileTreeApply(x.Table, opt, func(fn func(n int, op *FileTreeOp) error) error {
			for i := range ops {
				if err := cmp.Or(ctx.Err(), fn(i+1, &ops[i])); err != nil {
					return err
				}
			}
			return nil
		})
		if errors.Is(err, errVolumeConflict) && !x.Create && round < 8 { // someone changed the tree itself
			continue
		}
		if err != nil {
			return res, err
		}
		if a.Status == "missing" {
			return res, errFileTreeChunk
		}
		res.Generation, res.Commitment, res.OldGenerations = a.Root.Gen, hex.EncodeToString(a.Root.commit[:]), a.Dropped
		return res, nil
	}
}

// tableTxn plans the changes of tables in a transaction and puts what they do to their trees in their place. free gives the turns back.
func (s *Store) tableTxn(ctx context.Context, q *TransactionRequest) (out []TableCommit, free func(), err error) {
	var turns []func()
	free = func() {
		for _, f := range turns {
			f()
		}
	}
	var at []int
	for i := range q.Roots {
		if r := &q.Roots[i]; r.Table != nil {
			x := r.Table
			if r.Tree == "" || x.Table != "" && x.Table != r.Tree || r.Do != nil || r.From != nil || r.Merge != nil || x.OpID != "" || x.Keep != 0 || x.DryRun || x.Create && !r.Create {
				return nil, free, txnErr("root %d: the change of a table stands beside its tree and nothing else, and has no operation ID, keep_generations or dry_run of its own", i)
			}
			at = append(at, i)
		}
	}
	slices.SortFunc(at, func(a, b int) int { return strings.Compare(q.Roots[a].Tree, q.Roots[b].Tree) }) // so that two transactions do not wait for each other
	roots := slices.Clone(q.Roots)
	q.Roots = roots
	var idle []int
	for k, i := range at {
		r := &roots[i]
		if k > 0 && roots[at[k-1]].Tree == r.Tree {
			return nil, free, txnErr("root %d: tree %s is there twice", i, r.Tree)
		}
		x := *r.Table
		x.Table, x.Create = r.Tree, r.Create
		if err := x.check(); err != nil {
			return nil, free, err
		}
		src, err := s.tableSources(ctx, &x)
		if err != nil {
			return nil, free, err
		}
		turns = append(turns, s.tables.turn(x.Table))
		ops, res, root, err := s.tablePlanned(ctx, &x, src)
		if err != nil {
			return nil, free, err
		}
		if root != nil {
			if r.Expect != 0 && r.Expect != root.Gen {
				return nil, free, fmt.Errorf("%w: table %s is at generation %d, expected %d", errVolumeConflict, r.Tree, root.Gen, r.Expect)
			}
			r.Expect = root.Gen
			r.Commitment = cmp.Or(r.Commitment, hex.EncodeToString(root.commit[:]))
		}
		if r.Table = nil; ops == nil {
			idle = append(idle, i)
			q.If = append(slices.Clone(q.If), TransactionCondition{Tree: r.Tree, Generation: r.Expect, Commitment: r.Commitment})
		}
		r.Do = ops
		out = append(out, res)
	}
	for _, i := range slices.Backward(slices.Sorted(slices.Values(idle))) {
		q.Roots = slices.Delete(q.Roots, i, i+1)
	}
	return out, free, nil
}

// TableFork makes a table of its own out of a state of another one: all its snapshots, sharing every data file.
func (s *Store) TableFork(ctx context.Context, id string, gen uint64) (res TableCommit, err error) {
	v, err := s.tableOpen(id, gen)
	if err != nil {
		return res, err
	}
	gen = v.rd.root.Gen
	v.close()
	r, err := s.FileTreeFork(id, gen)
	if err != nil {
		return res, err
	}
	return s.TableChange(ctx, TableChange{Table: r.Tree})
}

// ---- service -----------------------------------------------------------------------------------------

const (
	zeros3TablePrefix = "/_zeros3/v1/table/"
	tableAPIVersion   = 1
	tableMaxBody      = 64 << 20
)

func writeTableError(w http.ResponseWriter, err error) {
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{errTableConflict, http.StatusConflict, "TableConflict"},
		{errTable, http.StatusBadRequest, "InvalidArgument"},
		{errNoSuchTable, http.StatusNotFound, "NoSuchTable"},
		{errTableFile, http.StatusInternalServerError, "DamagedTable"},
	} {
		if errors.Is(err, c.err) {
			writeSyncError(w, c.status, c.code, err.Error())
			return
		}
	}
	writeTreeError(w, err)
}

func (srv *Server) handleTable(w http.ResponseWriter, r *http.Request, rawPath, rawQuery string, check payloadCheck) {
	body, ok := readBufferedBodyLimit(w, r, rawPath, check, tableMaxBody)
	if !ok {
		return
	}
	reply, err := srv.store.tableOp(r.Context(), ownScope(r), r.Method+" "+strings.TrimPrefix(rawPath, zeros3TablePrefix), rawQuery, body)
	if err != nil {
		writeTableError(w, err)
		return
	}
	if raw, ok := reply.(json.RawMessage); ok {
		w.Header().Set("Content-Type", "application/json")
		w.Write(raw)
		return
	}
	writeSyncJSON(w, http.StatusOK, reply)
}

// ownTable checks what a change names, and makes a new table the owner's.
func (s *Store) ownTable(o *owner, x *TableChange) error {
	if o == nil {
		return nil
	}
	src := make([]ComposeSource, 0, len(x.Add)+1)
	for i := range x.Add {
		src = append(src, x.Add[i].From)
	}
	if x.Import != nil { // files of the table may lie in any bucket: only those of one that has the metadata file are taken
		return tableErr("a table is imported on the store's own path")
	}
	if err := s.ownSources(o, src); err != nil {
		return err
	}
	if !x.Create {
		return s.ownHas(o, "tree", x.Table, errNoSuchTable)
	}
	if err := x.check(); err != nil {
		return err
	}
	return s.ownClaims([]ownClaim{{o, ownKey{"tree", x.Table}}})
}

func (s *Store) tableOp(ctx context.Context, o *owner, op, rawQuery string, body []byte) (any, error) {
	var q *volQuery
	id, gen := "", uint64(0)
	query := func(allowed ...string) error {
		q = parseVolQuery(rawQuery, append(allowed, "table", "generation")...)
		id, gen = q.q.Get("table"), uint64(q.num("generation", false))
		if q.err != nil {
			return q.err
		}
		return s.ownHas(o, "tree", id, fmt.Errorf("%w: %s", errNoSuchTable, id))
	}
	view := func(fn func(v *tableView) (any, error)) (any, error) {
		v, err := s.tableOpen(id, gen)
		if err != nil {
			return nil, err
		}
		defer v.close()
		return fn(v)
	}
	switch op {
	case "GET list":
		l, err := s.Tables()
		l = slices.DeleteFunc(l, func(i TableInfo) bool { return s.ownHas(o, "tree", i.Table, errNoSuchTable) != nil })
		return map[string]any{"tables": l}, err
	case "GET show":
		if err := query(); err != nil {
			return nil, err
		}
		return view(func(v *tableView) (any, error) { return v.info(true), nil })
	case "GET metadata": // as the file is
		if err := query(); err != nil {
			return nil, err
		}
		return view(func(v *tableView) (any, error) {
			b, err := v.read(tableMetaPath(v.version))
			return json.RawMessage(b), err
		})
	case "GET files":
		if err := query("snapshot", "ref", "as_of", "where", "stats"); err != nil {
			return nil, err
		}
		opt := TableScanOptions{Snapshot: q.num("snapshot", false), Ref: q.q.Get("ref"), AsOf: q.q.Get("as_of"), Stats: q.flag("stats")}
		if x := q.q.Get("where"); x != "" {
			if err := volJSON([]byte(x), &opt.Where); err != nil {
				return nil, err
			}
		}
		if q.err != nil {
			return nil, q.err
		}
		return view(func(v *tableView) (any, error) { return volReply(v.scan(opt)) })
	case "GET check":
		if err := query("deep"); err != nil {
			return nil, err
		}
		deep := q.flag("deep")
		if q.err != nil {
			return nil, q.err
		}
		return volReply(s.TableCheck(id, gen, deep))
	case "POST commit":
		var x TableChange
		if q = parseVolQuery(rawQuery); q.err != nil {
			return nil, q.err
		}
		if err := volJSON(body, &x); err != nil {
			return nil, err
		}
		if err := s.ownTable(o, &x); err != nil {
			return nil, err
		}
		return volReply(s.TableChange(ctx, x))
	case "POST fork":
		if err := query(); err != nil {
			return nil, err
		}
		return volReply(s.TableFork(ctx, id, gen))
	}
	return nil, tableErr("%s is not an operation on tables", op)
}

// ---- CLI ---------------------------------------------------------------------------------------------

const tableUsage = `usage: zeros3 table COMMAND [flags] [ARGUMENTS]
Tables of immutable Parquet files with snapshots, on an offline store (-store DIR) or a running server (-endpoint URL). A table is a file
tree; TABLE is the tree's ID. Its metadata are Iceberg's (format version 2), so readers of that find it at s3://tree-TABLE.
  create [-schema FILE] [-partition SPEC] [-name NAME] [s3://BUCKET/KEY.parquet | s3://BUCKET/PREFIX/]...
                                       new table; without -schema it has the columns of the first file
  import [-current] [-moved OLD=NEW] s3://BUCKET/.../X.metadata.json
                                       new table out of an Iceberg table that lies in a bucket
  add TABLE s3://BUCKET/KEY.parquet | s3://BUCKET/PREFIX/ ...
                                       (-merge-schema, -allow-unmapped, -set PARTITION=VALUE, -trust)
  replace TABLE -where COND | -all | -remove PATH ... [s3://...]...
                                       files out and files in, as one snapshot (-same-rows)
  remove TABLE PATH...                 or with -where COND
  commit TABLE FILE|-                  a change as JSON (protocol: "Tables")
  list | show TABLE | metadata TABLE | snapshots TABLE | check [-deep] TABLE
  files TABLE                          data files of a state (-snapshot, -as-of, -where COND, -stats)
  evolve TABLE STEP...                 add:NAME:TYPE  drop:NAME  rename:OLD:NEW  widen:NAME:TYPE  optional:NAME
  partition TABLE SPEC                 for files that come: "day(ts), bucket[16](id), city", or "" for none
  set TABLE KEY=VALUE...               properties; KEY= removes one
  tag | branch TABLE NAME [SNAPSHOT]   make or move one; -rm removes it, -fast-forward refuses anything else
  rollback TABLE SNAPSHOT              let the branch (-ref) name an older snapshot again
  expire -keep N [-before TIME] TABLE  forget older snapshots and files that only they had
  fork TABLE                           a table of its own with the same snapshots and files
-ref BRANCH is what a change changes and a read reads (main). -if-snapshot N refuses a change unless the branch is at N. -operation-id X:
a change repeated with the same X is made once. -keep-generations N drops older generations of the tree, which gc then frees.
COND is COLUMN=VALUE, also != < <= > >=, "COLUMN is null", "COLUMN is not null"; -where may be given again, and all must hold.`

var tableCommands = map[string]struct {
	min    int
	writes bool
}{"create": {0, true}, "import": {1, true}, "add": {2, true}, "replace": {1, true}, "remove": {1, true}, "commit": {2, true}, "list": {0, false}, "show": {1, false}, "metadata": {1, false},
	"snapshots": {1, false}, "check": {1, false}, "files": {1, false}, "evolve": {2, true}, "partition": {2, true}, "set": {2, true}, "tag": {2, true}, "branch": {2, true},
	"rollback": {2, true}, "expire": {1, true}, "fork": {1, true}}

func tableFail(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "zeros3: table: %s\n", strings.TrimPrefix(err.Error(), "table: "))
		os.Exit(1)
	}
}

// parseTableWhere reads "ts>=2024-01-01".
func parseTableWhere(x string) (t TableTerm, err error) {
	if c, ok := strings.CutSuffix(x, " is null"); ok {
		return TableTerm{Column: strings.TrimSpace(c), Op: "is_null"}, nil
	}
	if c, ok := strings.CutSuffix(x, " is not null"); ok {
		return TableTerm{Column: strings.TrimSpace(c), Op: "not_null"}, nil
	}
	i := strings.IndexAny(x, "=<>!")
	if i <= 0 {
		return t, tableErr("%q is no condition", x)
	}
	n := 1
	if i+1 < len(x) && x[i+1] == '=' {
		n = 2
	}
	t.Column, t.Op = strings.TrimSpace(x[:i]), x[i:i+n]
	if t.Op == "==" {
		t.Op = "="
	}
	if t.Op == "!" {
		return t, tableErr("%q is no condition", x)
	}
	t.Value, err = json.Marshal(strings.TrimSpace(x[i+n:]))
	return t, err
}

// parseTablePartition reads "day(ts), bucket[16](id), city".
func parseTablePartition(x string) ([]TablePartition, error) {
	out := []TablePartition{}
	for part := range strings.SplitSeq(x, ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		p := TablePartition{Column: part, Transform: "identity"}
		if i := strings.IndexByte(part, '('); i > 0 && strings.HasSuffix(part, ")") {
			p.Transform, p.Column = part[:i], part[i+1:len(part)-1]
		}
		if _, _, err := iceTransform(p.Transform); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func parseTableFile(x string) (a TableAdd, err error) {
	b, k, ok := strings.Cut(strings.TrimPrefix(x, "s3://"), "/")
	if !strings.HasPrefix(x, "s3://") || b == "" || !ok {
		return a, tableErr("%q is no s3://BUCKET/KEY or s3://BUCKET/PREFIX/", x)
	}
	if a.From.Bucket = b; k == "" || strings.HasSuffix(k, "/") {
		a.From.Prefix = k
	} else {
		a.From.Key = k
	}
	return a, nil
}

func runTable(args []string) {
	usage := func() {
		fmt.Fprintln(os.Stderr, tableUsage)
		os.Exit(2)
	}
	if len(args) == 0 {
		usage()
	}
	cmd := args[0]
	c, ok := tableCommands[cmd]
	if !ok {
		fmt.Fprintf(os.Stderr, "zeros3: table: unknown command %q\n", cmd)
		usage()
	}
	f := flag.NewFlagSet("table "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), tableUsage) }
	dir := f.String("store", "./zeros3-data", "path to an offline store")
	online := snapshotExportFlags(f)
	f.Lookup("endpoint").Usage = "work on this running server instead of -store"
	var x TableChange
	var a tableArgs
	f.Uint64Var(&a.gen, "gen", 0, "generation of the tree (0: the head)")
	f.StringVar(&x.Ref, "ref", "", "branch or tag (main)")
	ifSnap := f.String("if-snapshot", "", "refuse unless the branch is at this snapshot (0: it has none)")
	f.StringVar(&x.OpID, "operation-id", "", "a change repeated with the same ID is made once")
	f.IntVar(&x.Keep, "keep-generations", 0, "then delete generations of the tree but the newest so many")
	f.BoolVar(&x.DryRun, "dry-run", false, "say what the change would do")
	f.BoolVar(&x.MergeSchema, "merge-schema", false, "new and wider columns of the files change the schema")
	f.BoolVar(&x.AllowUnmapped, "allow-unmapped", false, "columns that the table cannot have stay in the files unseen")
	f.BoolVar(&x.SameRows, "same-rows", false, "replace: the rows stay the same")
	f.BoolVar(&x.RemoveAll, "all", false, "replace, remove: every file")
	f.Func("remove", "replace: a file that goes; may be given again", func(p string) error { x.Remove = append(x.Remove, p); return nil })
	f.Func("where", "condition; may be given again", func(w string) error {
		t, err := parseTableWhere(w)
		a.where = append(a.where, t)
		return err
	})
	part := map[string]string{}
	f.Func("set", "add: PARTITION=VALUE of the files; may be given again", func(p string) error {
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			return errors.New("needs PARTITION=VALUE")
		}
		part[k] = v
		return nil
	})
	trust := f.Bool("trust", false, "add: take -set as it is, though a file does not prove it")
	schema := f.String("schema", "", "create: file with an Iceberg schema as JSON")
	spec := f.String("partition", "", "create: partitions, as in \"day(ts), bucket[16](id)\"")
	name := f.String("name", "", "create: a name that list shows")
	moved := map[string]string{}
	f.Func("moved", "import: OLD=s3://BUCKET/PREFIX: the metadata names files by OLD that lie there now; may be given again", func(p string) error {
		i := strings.LastIndex(p, "=s3://")
		if i <= 0 {
			return errors.New("needs OLD=s3://BUCKET/PREFIX")
		}
		moved[p[:i]] = p[i+1:]
		return nil
	})
	current := f.Bool("current", false, "import: only the current snapshot")
	f.Int64Var(&a.snapshot, "snapshot", 0, "files: a snapshot")
	f.StringVar(&a.asOf, "as-of", "", "files: what main was at this time, RFC 3339")
	f.BoolVar(&a.stats, "stats", false, "files: with what is known of the columns")
	f.BoolVar(&a.deep, "deep", false, "check: read the footer of every file")
	var expire TableExpire
	f.IntVar(&expire.Keep, "keep", 0, "expire: snapshots of each branch that stay")
	f.StringVar(&expire.Before, "before", "", "expire: only snapshots older than this time, RFC 3339")
	remove := f.Bool("rm", false, "tag, branch: remove it")
	forward := f.Bool("fast-forward", false, "tag, branch: refuse unless the new snapshot descends from the present one")
	f.Parse(args[1:])
	arg := f.Args()
	if len(arg) < c.min || cmd == "expire" && expire.Keep < 1 {
		usage()
	}
	if cmd != "create" && cmd != "import" && cmd != "list" {
		x.Table = arg[0]
		arg = arg[1:]
	}
	if *ifSnap != "" {
		n, err := strconv.ParseInt(*ifSnap, 10, 64)
		tableFail(err)
		x.If = &TableIf{Snapshot: &n}
	}
	files := func() {
		for _, y := range arg {
			t, err := parseTableFile(y)
			tableFail(err)
			if t.Trust = *trust; len(part) > 0 {
				t.Partition = part
			}
			x.Add = append(x.Add, t)
		}
	}
	partition := func(p string) {
		l, err := parseTablePartition(p)
		tableFail(err)
		x.Partition = &l
	}
	switch cmd {
	case "create":
		x.Create = true
		files()
		if *schema != "" {
			b, err := os.ReadFile(*schema)
			tableFail(err)
			x.Schema = b
		}
		if *spec != "" {
			partition(*spec)
		}
	case "import":
		x.Create, x.Import = true, &TableImport{Metadata: arg[0], History: map[bool]string{true: "current"}[*current], Moved: moved}
	case "add":
		files()
	case "replace":
		x.RemoveWhere = a.where
		files()
	case "remove":
		x.RemoveWhere, x.Remove = a.where, append(x.Remove, arg...)
	case "commit":
		in := io.Reader(os.Stdin)
		if arg[0] != "-" {
			h, err := os.Open(arg[0])
			tableFail(err)
			defer h.Close()
			in = h
		}
		b, err := io.ReadAll(in)
		tableFail(err)
		id := x.Table
		x = TableChange{}
		tableFail(volJSON(b, &x))
		x.Table = id
	case "evolve":
		for _, y := range arg {
			p := strings.SplitN(y, ":", 3)
			s := TableEvolve{Op: p[0]}
			if len(p) > 1 {
				s.Path = p[1]
			}
			if len(p) > 2 && s.Op == "rename" {
				s.To = p[2]
			} else if len(p) > 2 {
				t, err := iceParseType(p[2])
				tableFail(err)
				s.Type = t
			}
			x.Evolve = append(x.Evolve, s)
		}
	case "partition":
		partition(arg[0])
	case "set":
		x.Properties = map[string]*string{}
		for _, y := range arg {
			k, v, ok := strings.Cut(y, "=")
			if !ok {
				usage()
			}
			if x.Properties[k] = &v; v == "" {
				x.Properties[k] = nil
			}
		}
	case "tag", "branch":
		r := TableRefChange{Name: arg[0], Type: cmd, Remove: *remove, FastForward: *forward, From: x.Ref}
		if x.Ref = ""; len(arg) > 1 {
			n, err := strconv.ParseInt(arg[1], 10, 64)
			tableFail(err)
			r.Snapshot = n
		}
		if x.Refs = []TableRefChange{r}; x.If != nil {
			x.Refs[0].IfSnapshot, x.If = x.If.Snapshot, nil
		}
	case "rollback":
		n, err := strconv.ParseInt(arg[0], 10, 64)
		tableFail(err)
		x.Refs = []TableRefChange{{Name: cmp.Or(x.Ref, "main"), Snapshot: n}}
	case "expire":
		x.Expire = &expire
	}
	if x.Create && *name != "" {
		x.Properties = map[string]*string{tableNameProp: name}
	}
	a.ref = x.Ref
	call := func(op string, q url.Values, body []byte) (json.RawMessage, error) { return nil, nil }
	if cfg, ok := online(); ok {
		call = func(op string, q url.Values, body []byte) (out json.RawMessage, err error) {
			method, name, _ := strings.Cut(op, " ")
			path := zeros3TablePrefix + name
			if len(q) > 0 {
				path += "?" + q.Encode()
			}
			resp, data, err := cfg.signAndDo(context.Background(), method, path, body, nil)
			if err == nil {
				err = volReplyError(name, resp, data)
			}
			return data, err
		}
		tableFail(tableCommand(cmd, &x, &a, call, os.Stdout))
		return
	}
	if _, err := os.Stat(filepath.Join(*dir, "FORMAT.json")); err != nil {
		tableFail(err)
	}
	lock, err := acquireStoreLock(*dir, c.writes)
	tableFail(err)
	defer lock.release()
	open := OpenStoreShared
	if c.writes {
		open = OpenStore
	}
	s, err := open(*dir)
	tableFail(err)
	call = func(op string, q url.Values, body []byte) (json.RawMessage, error) {
		v, err := s.tableOp(context.Background(), nil, op, q.Encode(), body)
		if err != nil {
			return nil, err
		}
		return json.Marshal(v)
	}
	err = tableCommand(cmd, &x, &a, call, os.Stdout)
	if cerr := s.Close(); err == nil {
		err = cerr
	}
	tableFail(err)
}

// tableArgs are what reads take.
type tableArgs struct {
	gen         uint64
	ref, asOf   string
	snapshot    int64
	where       []TableTerm
	stats, deep bool
}

// tableCommand carries out a command by the operations of the service, on a server or on an open store.
func tableCommand(cmd string, x *TableChange, a *tableArgs, call func(op string, q url.Values, body []byte) (json.RawMessage, error), w io.Writer) error {
	q := url.Values{}
	if x.Table != "" {
		q.Set("table", x.Table)
	}
	if a.gen != 0 {
		q.Set("generation", fmt.Sprint(a.gen))
	}
	show := func(op string) error {
		b, err := call(op, q, nil)
		if err == nil {
			var buf bytes.Buffer
			if err = json.Indent(&buf, b, "", "  "); err == nil {
				_, err = fmt.Fprintln(w, buf.String())
			}
		}
		return err
	}
	lines := func(op, field string) error {
		b, err := call(op, q, nil)
		if err != nil {
			return err
		}
		var m map[string]json.RawMessage
		var l []json.RawMessage
		if err = json.Unmarshal(b, &m); err == nil && m[field] != nil {
			err = json.Unmarshal(m[field], &l)
		}
		for _, x := range l {
			fmt.Fprintf(w, "%s\n", x)
		}
		return err
	}
	switch cmd {
	case "list":
		return lines("GET list", "tables")
	case "snapshots":
		return lines("GET show", "snapshots")
	case "show", "metadata":
		return show("GET " + cmd)
	case "check":
		if a.deep {
			q.Set("deep", "1")
		}
		b, err := call("GET check", q, nil)
		if err != nil {
			return err
		}
		var c TableCheck
		if err := json.Unmarshal(b, &c); err != nil {
			return err
		}
		if err := ckShow(w, c); err != nil || len(c.Problems) == 0 {
			return err
		}
		return fmt.Errorf("%d problems", len(c.Problems))
	case "files":
		for k, v := range map[string]string{"ref": a.ref, "as_of": a.asOf} {
			if v != "" {
				q.Set(k, v)
			}
		}
		if a.snapshot != 0 {
			q.Set("snapshot", fmt.Sprint(a.snapshot))
		}
		if a.stats {
			q.Set("stats", "1")
		}
		if len(a.where) > 0 {
			b, err := json.Marshal(a.where)
			if err != nil {
				return err
			}
			q.Set("where", string(b))
		}
		return show("GET files")
	case "fork":
		return show("POST fork")
	}
	b, err := json.Marshal(x)
	if err != nil {
		return err
	}
	if b, err = call("POST commit", nil, b); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, b, "", "  "); err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, buf.String())
	return err
}
