package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ---- requests -----------------------------------------------------------------------

// TableChange is one change of a table: everything in it takes effect as one generation, or nothing.
type TableChange struct {
	Table  string       `json:"table,omitempty"`
	Create bool         `json:"create,omitempty"`       // there is none of this ID, which the client made ("": the server makes one)
	Import *TableImport `json:"import,omitempty"`       // create: take over an Iceberg table
	If     *TableIf     `json:"if,omitempty"`           // refuse unless
	OpID   string       `json:"operation_id,omitempty"` // a change that makes a snapshot is made once

	Schema     json.RawMessage    `json:"schema,omitempty"`     // create: Iceberg's form
	Evolve     []TableEvolve      `json:"evolve,omitempty"`     // the next schema
	Partition  *[]TablePartition  `json:"partition,omitempty"`  // how files that are added from now on are partitioned
	Properties map[string]*string `json:"properties,omitempty"` // null removes one

	Ref           string            `json:"ref,omitempty"` // the branch whose files change (main)
	Add           []TableAdd        `json:"add,omitempty"`
	Remove        []string          `json:"remove,omitempty"`       // paths of files
	RemoveWhere   []TableTerm       `json:"remove_where,omitempty"` // all files whose every row matches; one that matches in part refuses the change
	RemoveAll     bool              `json:"remove_all,omitempty"`
	SameRows      bool              `json:"same_rows,omitempty"`      // the files added hold the rows of those removed, laid out anew
	MergeSchema   bool              `json:"merge_schema,omitempty"`   // new and wider columns of the files change the schema
	AllowUnmapped bool              `json:"allow_unmapped,omitempty"` // columns that the table does not have, or cannot, stay in the files unseen
	Summary       map[string]string `json:"summary,omitempty"`        // kept with the snapshot

	Refs   []TableRefChange `json:"refs,omitempty"`
	Expire *TableExpire     `json:"expire,omitempty"`
	Keep   int              `json:"keep_generations,omitempty"` // then delete generations of the tree but the newest so many
	DryRun bool             `json:"dry_run,omitempty"`

	ice *iceCommit // what a commit from Iceberg's catalog has beside
}

// TableIf are the conditions of a change.
type TableIf struct {
	Generation uint64 `json:"generation,omitempty"`
	Snapshot   *int64 `json:"snapshot,omitempty"` // of Ref; 0: it has none
	Schema     *int   `json:"schema,omitempty"`
	Spec       *int   `json:"spec,omitempty"`
}

// TableImport names the metadata file of an Iceberg table that lies in a bucket.
type TableImport struct {
	Metadata string `json:"metadata"`          // s3://BUCKET/KEY
	History  string `json:"history,omitempty"` // all (every snapshot that is there) or current
	// Moved says where files are now that the metadata names elsewhere: old beginnings of addresses, and s3://BUCKET/PREFIX.
	Moved map[string]string `json:"moved,omitempty"`
}

// TableEvolve is one step to the next schema. Paths are names joined by dots.
type TableEvolve struct {
	Op       string   `json:"op"` // add, drop, rename, widen, optional
	Path     string   `json:"path"`
	To       string   `json:"to,omitempty"` // rename: the new name, without a path
	Type     *iceType `json:"type,omitempty"`
	Required bool     `json:"required,omitempty"` // add: only while the table has no files
	Doc      string   `json:"doc,omitempty"`
}

// TablePartition is a field of a partition specification.
type TablePartition struct {
	Column    string `json:"column"`
	Transform string `json:"transform"`
	Name      string `json:"name,omitempty"`
}

// TableAdd is a data file: a Parquet file of any root, which keeps its bytes; or with From a bucket and a prefix all of them below.
type TableAdd struct {
	From      ComposeSource      `json:"from"`
	Path      string             `json:"path,omitempty"`            // in the table ("": made from its partition and name)
	Partition map[string]*string `json:"partition,omitempty"`       // null: null
	Trust     bool               `json:"trust_partition,omitempty"` // the partition is as given, though the file does not prove it

	part       [][]byte // the partition as values
	rows, size int64    // what a manifest says
}

// TableRefChange makes, moves or removes a branch or tag.
type TableRefChange struct {
	Name        string `json:"name"`
	Type        string `json:"type,omitempty"`     // tag or branch, of a new one
	Snapshot    int64  `json:"snapshot,omitempty"` // 0: that of From
	From        string `json:"from,omitempty"`     // another branch or tag ("": main)
	Remove      bool   `json:"remove,omitempty"`
	FastForward bool   `json:"fast_forward,omitempty"` // refuse unless the new snapshot descends from the present one
	IfSnapshot  *int64 `json:"if_snapshot,omitempty"`
}

// TableExpire forgets snapshots, and files that no other one has. What a branch or tag names stays, and of each branch the newest.
type TableExpire struct {
	Keep      int     `json:"keep,omitempty"`      // of each branch (1)
	Before    string  `json:"before,omitempty"`    // RFC 3339: only older ones
	Snapshots []int64 `json:"snapshots,omitempty"` // only these
}

// TableCommit is the reply.
type TableCommit struct {
	Table      string `json:"table"`
	Status     string `json:"status"` // committed, unchanged, repeated or planned
	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment,omitempty"`
	Metadata   string `json:"metadata"` // what an Iceberg reader is given
	Schema     int    `json:"schema_id"`
	Spec       int    `json:"spec_id"`
	Ref        string `json:"ref,omitempty"`
	Snapshot   int64  `json:"snapshot_id,omitempty"` // of Ref, or of main
	Seq        int64  `json:"sequence_number,omitempty"`

	Added          int      `json:"files_added,omitempty"`
	Removed        int      `json:"files_removed,omitempty"`
	AddedRows      int64    `json:"records_added,omitempty"`
	RemovedRows    int64    `json:"records_removed,omitempty"`
	Unmapped       []string `json:"unmapped_columns,omitempty"`
	Manifests      int      `json:"manifests_written"`
	Reused         int      `json:"manifests_reused"`
	MetadataBytes  int64    `json:"metadata_bytes"` // of the files written, before chunks are shared
	Expired        int      `json:"snapshots_expired,omitempty"`
	FilesDeleted   int      `json:"files_deleted,omitempty"`
	BytesDeleted   int64    `json:"bytes_deleted,omitempty"`
	OldGenerations int      `json:"generations_deleted,omitempty"`
}

// tableSource is a file to add, looked at.
type tableSource struct {
	add  *TableAdd
	from ComposeSource // pinned to what was looked at
	info *pqInfo
	name string
}

const tableMaxAdd = 200000

// tableSources opens the files of a change and reads their footers. What it finds stays true: each is named by its version.
func (s *Store) tableSources(ctx context.Context, x *TableChange) (out []tableSource, err error) {
	h := s.rootSources()
	defer h.held.close()
	var in []*composeInput
	take := func(a *TableAdd, src ComposeSource) error {
		if len(out) == tableMaxAdd {
			return tableErr("more than %d files at once", tableMaxAdd)
		}
		i, res, err := h.held.open(&src)
		if err != nil {
			return err
		}
		at := src.Key
		if src.Bucket != "" {
			src.Version, src.ETag = res.Version, res.ETag
		} else if src.Snapshot == "" {
			src.Generation, src.Commitment, at = res.Generation, res.Commitment, src.Path
		}
		if i.tar != nil || i.size > ftMaxFile {
			return tableErr("%s cannot be a data file", at)
		}
		id := sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%s\x00%d\x00%s\x00%s\x00%d", src.ETag, src.Snapshot, src.Commitment, src.Generation, src.Volume, at, i.size))
		if src.ETag != "" { // the same content under another key is another file only if its path is given
			id = sha256.Sum256(fmt.Appendf(nil, "%s\x00%d", res.ETag, i.size))
		}
		base := path.Base(at)
		ext := path.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		if stem == "" || len(base) > 180 || !utf8.ValidString(base) || strings.ContainsFunc(base, func(r rune) bool { return r < ' ' || r == 127 || strings.ContainsRune(`\?#%*:|"<>`, r) }) {
			stem, ext = "file", ".parquet"
		}
		in = append(in, i)
		out = append(out, tableSource{add: a, from: src, name: fmt.Sprintf("%s-%x%s", stem, id[:6], cmp.Or(ext, ".parquet"))})
		return nil
	}
	for i := range x.Add {
		a := &x.Add[i]
		if a.From.Bucket == "" || a.From.Key != "" {
			if err := take(a, a.From); err != nil {
				return nil, fmt.Errorf("file %d: %w", i, err)
			}
			continue
		}
		if a.Path != "" || a.From != (ComposeSource{Bucket: a.From.Bucket, Prefix: a.From.Prefix}) {
			return nil, tableErr("everything below a prefix is named by a bucket and the prefix, and gets no path")
		}
		n := len(out)
		for after := ""; ; {
			page, err := s.ListObjectsV2(a.From.Bucket, a.From.Prefix, "", after, 1000)
			if err != nil {
				return nil, err
			}
			for _, o := range page.contents {
				if !strings.HasSuffix(strings.ToLower(o.key), ".parquet") {
					continue
				}
				if err := take(a, ComposeSource{Bucket: a.From.Bucket, Key: o.key}); err != nil {
					return nil, fmt.Errorf("s3://%s/%s: %w", a.From.Bucket, o.key, err)
				}
			}
			if !page.truncated {
				break
			}
			after = page.lastConsumedKey
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if len(out) == n {
			return nil, tableErr("there is no .parquet file below s3://%s/%s", a.From.Bucket, a.From.Prefix)
		}
	}
	errs := make([]error, len(out))
	parallelFor(len(out), min(8, 2*maintWorkers()), 1, func(i int) {
		if errs[i] = ctx.Err(); errs[i] != nil {
			return
		}
		out[i].info, errs[i] = pqRead(in[i].size, func(off, n int64) ([]byte, error) {
			b := make([]byte, n)
			r := in[i].open(off, n)
			defer r.Close()
			_, err := io.ReadFull(r, b)
			return b, err
		})
	})
	for i, err := range errs {
		if err != nil {
			if f := out[i].from; !errors.Is(err, context.Canceled) {
				err = fmt.Errorf("%s: %w", cmp.Or(f.Key, f.Path, f.Volume), err)
			}
			return nil, err
		}
	}
	return out, nil
}

// ---- one change, planned on one generation ----------------------------------------------

type tableEdit struct {
	v     *tableView
	m     *tableMetadata // the next one
	x     *TableChange
	now   int64
	dirty bool
	moved bool // it was another table's: what came before is not its history

	puts []string // new metadata files, in v.fresh
	data []FileTreeOp
	dirs map[string]bool
	drop map[string]int64 // files that go: their size
	here map[string]bool  // data files that come
	res  *TableCommit
	as   *tableSnapshot // the snapshot has this number and summary
}

func (e *tableEdit) at(rel string) string { return e.m.Location + "/" + rel }

func (e *tableEdit) put(rel string, b []byte) {
	if _, twice := e.v.fresh[rel]; !twice {
		e.puts = append(e.puts, rel)
	}
	e.v.fresh[rel] = b
	e.res.MetadataBytes += int64(len(b))
}

func tableRandomID() int64 {
	var b [8]byte
	for {
		rand.Read(b[:])
		if v := int64(binary.LittleEndian.Uint64(b[:]) >> 1); v > 1<<32 {
			return v
		}
	}
}

// plan makes the operations on the tree that carry out the change; none if nothing changes.
func (v *tableView) plan(ctx context.Context, x *TableChange, src []tableSource) (ops []FileTreeOp, res TableCommit, err error) {
	v.fresh = map[string][]byte{}
	e := &tableEdit{v: v, x: x, dirs: map[string]bool{}, drop: map[string]int64{}, here: map[string]bool{}, res: &res}
	ref := cmp.Or(x.Ref, "main")
	res = TableCommit{Table: v.id, Status: "unchanged", Ref: x.Ref}
	if x.Create {
		if err := e.create(ctx, src); err != nil {
			return nil, res, err
		}
	} else {
		e.m = v.meta.clone()
		if x.OpID != "" {
			for _, s := range e.m.Snapshots {
				if s.Summary[tableOpKey] == x.OpID {
					e.finish(ref)
					res.Status, res.Snapshot, res.Seq = "repeated", s.ID, s.Seq
					return nil, res, nil
				}
			}
		}
		if err := e.conditions(ref); err != nil {
			return nil, res, err
		}
		if x.ice != nil {
			if err := x.ice.check(e.m); err != nil {
				return nil, res, err
			}
		}
		if e.m.Location != tableLocation(v.id) { // the tree is a copy of another table's: from now on it is one of its own
			if err := e.rebase(v.meta, v, func(f *tableFile, rel string, had bool) (string, error) { return rel, nil }); err != nil {
				return nil, res, err
			}
		}
	}
	e.now = max(time.Now().UnixMilli(), e.m.LastUpdated)
	v.meta = e.m // paths and numbers are looked up in the new one from here on; it has all that the old one had
	steps := []func() error{e.properties, func() error { return e.evolve(x.Evolve) }, func() error { return e.files(ctx, ref, src) }, e.refs, e.expire}
	if x.ice != nil {
		steps[1] = func() error { return x.ice.apply(e) }
		if len(x.ice.snaps) > 0 {
			steps[2] = func() error {
				for i := range x.ice.snaps {
					n, y := &x.ice.snaps[i], *x
					y.Add, y.Remove, e.x, e.as = n.add, n.remove, &y, n.snap
					if err := e.files(ctx, ref, n.src); err != nil {
						return err
					}
				}
				return nil
			}
		}
	}
	for _, step := range steps {
		if err := cmp.Or(ctx.Err(), step()); err != nil {
			return nil, res, err
		}
	}
	if x.OpID != "" && res.Snapshot == 0 {
		return nil, res, tableErr("an operation ID is kept with the snapshot that a change makes, and this one makes none")
	}
	if !e.dirty {
		e.finish(ref)
		return nil, res, nil
	}
	ops, err = e.ops()
	e.finish(ref)
	res.Status = "committed"
	return ops, res, err
}

func (e *tableEdit) finish(ref string) {
	r := e.res
	r.Schema, r.Spec, r.Metadata = e.m.CurrentSchema, e.m.DefaultSpec, tableLocation(e.v.id)+"/"+tableMetaPath(max(1, e.v.version))
	if b, ok := e.m.Refs[ref]; ok && r.Snapshot == 0 {
		if s := e.m.snapshot(b.ID); s != nil {
			r.Snapshot, r.Seq = s.ID, s.Seq
		}
	}
}

func (e *tableEdit) conditions(ref string) error {
	c := e.x.If
	if c == nil {
		return nil
	}
	head := e.m.Refs[ref].ID
	switch {
	case c.Generation != 0 && e.v.rd.root.Gen != c.Generation:
		return tableConflict("the table is at generation %d, expected %d", e.v.rd.root.Gen, c.Generation)
	case c.Snapshot != nil && *c.Snapshot != head:
		return tableConflict("%s is at snapshot %d, expected %d", ref, head, *c.Snapshot)
	case c.Schema != nil && *c.Schema != e.m.CurrentSchema:
		return tableConflict("the table has the schema %d, expected %d", e.m.CurrentSchema, *c.Schema)
	case c.Spec != nil && *c.Spec != e.m.DefaultSpec:
		return tableConflict("the table has the partition specification %d, expected %d", e.m.DefaultSpec, *c.Spec)
	}
	return nil
}

// ops writes the metadata file, and lists what the change does to the tree.
func (e *tableEdit) ops() ([]FileTreeOp, error) {
	m, v := e.m, e.v
	m.LastUpdated = e.now
	if v.version > 0 && !e.moved {
		m.MetadataLog = append(m.MetadataLog, tableMetaLog{e.at(tableMetaPath(v.version)), v.metaTime})
		most := tableKeepMeta
		if n, err := strconv.Atoi(m.Properties[tableVersions]); err == nil && n >= 0 && n <= 1000 {
			most = n
		}
		for len(m.MetadataLog) > most {
			if rel, err := v.rel(m.MetadataLog[0].File); err == nil {
				if i, err := v.rd.Stat(rel); err == nil {
					e.drop[rel] = i.Size
				}
			}
			m.MetadataLog = m.MetadataLog[1:]
		}
	}
	v.version++
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	if _, err := parseTableMetadata(b); err != nil { // what is written can be read again
		return nil, err
	}
	e.put(tableMetaPath(v.version), b)
	e.put(tableHint, []byte(strconv.Itoa(v.version)))
	e.dirs[strings.TrimSuffix(tableMeta, "/")] = true
	var ops []FileTreeOp
	for d := range e.dirs {
		ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
	}
	slices.SortFunc(ops, func(a, b FileTreeOp) int { return strings.Compare(a.Path, b.Path) })
	ops = append(ops, e.data...)
	for _, p := range e.puts {
		if _, gone := e.drop[p]; gone { // written and expired by one change
			delete(e.drop, p)
			continue
		}
		ops = append(ops, FileTreeOp{Op: "put", Path: p, Data: v.fresh[p]})
	}
	return e.removals(ops)
}

// removals adds the files that go, and directories that are empty then.
func (e *tableEdit) removals(ops []FileTreeOp) ([]FileTreeOp, error) {
	gone := make([]string, 0, len(e.drop))
	for p := range e.drop {
		gone = append(gone, p)
	}
	slices.Sort(gone)
	left := map[string]int{}
	for _, p := range gone {
		ops = append(ops, FileTreeOp{Op: "remove", Path: p})
		left[path.Dir(p)]--
	}
	dirs := make([]string, 0, len(left))
	for d := range left {
		dirs = append(dirs, d)
	}
	for ; len(dirs) > 0; dirs = dirs[1:] {
		d := dirs[0]
		if d == "." || d == "data" || d == "metadata" || e.dirs[d] {
			continue
		}
		l, err := e.v.rd.ReadDir(d)
		if err != nil {
			return nil, err
		}
		if len(l)+left[d] == 0 {
			ops = append(ops, FileTreeOp{Op: "remove", Path: d})
			if up := path.Dir(d); up != "." {
				if left[up]--; !slices.Contains(dirs[1:], up) {
					dirs = append(dirs, up)
				}
			}
			left[d] = math.MinInt32 // once
		}
	}
	return ops, nil
}

// ---- new tables ---------------------------------------------------------------------------

func newTableMetadata(id string) *tableMetadata {
	return &tableMetadata{Version: 2, UUID: id, Location: tableLocation(id), SortOrders: json.RawMessage(`[{"order-id":0,"fields":[]}]`),
		Properties: map[string]string{}, Refs: map[string]tableRef{}, LastPartition: 999, Specs: []*iceSpec{{Fields: []icePart{}}}}
}

func (e *tableEdit) create(ctx context.Context, src []tableSource) error {
	x := e.x
	if x.If != nil {
		return tableErr("a new table has no state to expect")
	}
	if x.Import != nil {
		if x.Schema != nil || x.Evolve != nil {
			return tableErr("an imported table has its schema")
		}
		return e.adopt(ctx)
	}
	e.m = newTableMetadata(e.v.id)
	schema := &iceSchema{}
	next := 0
	number := func() int { next++; return next }
	switch {
	case x.Schema != nil:
		if err := json.Unmarshal(x.Schema, schema); err != nil {
			if errors.Is(err, errTable) {
				return err
			}
			return tableErr("schema: %v", err)
		}
		if _, err := schema.check(); err != nil { // numbers are wanted only if all are there
			iceNumber(schema.fields, number)
		}
	case len(src) > 0:
		with, all := src[0].info.ids()
		for _, c := range src[0].info.columns {
			if c.typ == nil {
				continue
			}
			f := iceField{name: c.name, required: c.required}
			f.id = max(c.id, 0)
			f.typ = c.iceTypeOf(func(k *pqColumn) int { return max(k.id, 0) })
			schema.fields = append(schema.fields, f)
		}
		if with < all {
			iceNumber(schema.fields, number)
		}
	default:
		return tableErr("a new table needs a schema, or a file that has one")
	}
	last, err := schema.check()
	if err != nil {
		return err
	}
	schema.id, e.m.LastColumn, e.dirty = 0, last, true
	e.m.Schemas = []*iceSchema{schema}
	return nil
}

func iceNumber(l []iceField, next func() int) {
	for i := range l {
		l[i].id = next()
	}
	for i := range l {
		if l[i].typ != nil {
			iceNumber(l[i].typ.fields, next)
		}
	}
}

// ---- properties and schemas ----------------------------------------------------------------

func (e *tableEdit) properties() error {
	for k, v := range e.x.Properties {
		if k == tableMapping || k == tableByName || k == "" {
			return tableErr("property %q is not set by hand", k)
		}
		if v == nil {
			if _, ok := e.m.Properties[k]; ok {
				delete(e.m.Properties, k)
				e.dirty = true
			}
		} else if old, ok := e.m.Properties[k]; !ok || old != *v {
			e.m.Properties[k], e.dirty = *v, true
		}
	}
	return nil
}

func (e *tableEdit) schema() *iceSchema { return e.m.schema(e.m.CurrentSchema) }

// find returns the list that holds the field at path, and its place there.
func (s *iceSchema) find(path string) (l *[]iceField, i int) {
	var walk func(l *[]iceField, path string) (*[]iceField, int)
	walk = func(l *[]iceField, path string) (*[]iceField, int) {
		for i := range *l {
			f := &(*l)[i]
			if f.name == path {
				return l, i
			}
			if rest, ok := strings.CutPrefix(path, f.name+"."); ok && f.typ.nested() {
				if l, i := walk(&f.typ.fields, rest); l != nil {
					return l, i
				}
			}
		}
		return nil, 0
	}
	return walk(&s.fields, path)
}

// taken returns another field that had this name in the same place, which old files without numbers may mean by it.
func (m *tableMetadata) taken(in int, name string, id int) int {
	if m.Properties[tableByName] != "true" {
		return 0
	}
	for _, s := range m.Schemas {
		l := s.fields
		if in != 0 {
			_, f := s.byID(in)
			if f == nil {
				continue
			}
			l = f.typ.fields
		}
		for i := range l {
			if l[i].name == name && l[i].id != id {
				return l[i].id
			}
		}
	}
	return 0
}

func (e *tableEdit) evolve(steps []TableEvolve) error {
	if len(steps) == 0 {
		return nil
	}
	m, s := e.m, e.schema().clone()
	next := func() int { m.LastColumn++; return m.LastColumn }
	for _, x := range steps {
		if x.Op == "add" {
			if x.Type == nil {
				return tableErr("add %s: a column needs a type", x.Path)
			}
			l, in, name := &s.fields, 0, x.Path
			if i := strings.LastIndexByte(x.Path, '.'); i >= 0 {
				if pl, pi := s.find(x.Path[:i]); pl != nil {
					p := &(*pl)[pi]
					if p.typ.kind != "struct" {
						return tableErr("add %s: %s is a %s", x.Path, x.Path[:i], p.typ.kind)
					}
					l, in, name = &p.typ.fields, p.id, x.Path[i+1:]
				}
			}
			if slices.ContainsFunc(*l, func(f iceField) bool { return f.name == name }) {
				return tableErr("there is a column %s", x.Path)
			}
			if x.Required && len(m.Snapshots) > 0 {
				return tableErr("add %s: the files that are there do not have the column, so it can be null", x.Path)
			}
			if id := m.taken(in, name, 0); id != 0 {
				return tableErr("add %s: files without field numbers mean the column %d by this name; use another one", x.Path, id)
			}
			f := []iceField{{name: name, required: x.Required, typ: x.Type, doc: x.Doc}}
			f = iceCloneFields(f)
			iceNumber(f, next)
			*l = append(*l, f[0])
			continue
		}
		l, i := s.find(x.Path)
		if l == nil {
			return tableErr("%s: there is no column %s", x.Op, x.Path)
		}
		f := &(*l)[i]
		in := s.holder(f.id)
		element := in != 0 && func() bool { _, p := s.byID(in); return p.typ.kind != "struct" }()
		switch x.Op {
		case "drop":
			if element {
				return tableErr("drop %s: it is a part of a list or map", x.Path)
			}
			for _, p := range m.spec(m.DefaultSpec).Fields {
				if _, used := (&iceSchema{fields: []iceField{*f}}).byID(p.Source); used != nil && p.Transform != "void" {
					return tableErr("drop %s: the table is partitioned by it", x.Path)
				}
			}
			for _, id := range s.ident {
				if _, used := (&iceSchema{fields: []iceField{*f}}).byID(id); used != nil {
					return tableErr("drop %s: it identifies rows", x.Path)
				}
			}
			*l = slices.Delete(*l, i, i+1)
		case "rename":
			if element || x.To == "" {
				return tableErr("rename %s: it needs a new name, and is no part of a list or map", x.Path)
			}
			if slices.ContainsFunc(*l, func(f iceField) bool { return f.name == x.To }) {
				return tableErr("there is a column %s", x.To)
			}
			if id := m.taken(in, x.To, f.id); id != 0 {
				return tableErr("rename %s: files without field numbers mean the column %d by %s; use another name", x.Path, id, x.To)
			}
			f.name = x.To
		case "widen":
			if x.Type == nil || !x.Type.widens(f.typ) {
				return tableErr("widen %s: a %s cannot become that; int becomes long, float double, and decimals get more digits", x.Path, f.typ)
			}
			for _, sp := range m.Specs {
				for _, p := range sp.Fields {
					if p.Source == f.id && f.typ.kind == "decimal" && strings.HasPrefix(p.Transform, "bucket") {
						return tableErr("widen %s: the table is partitioned by its hash", x.Path)
					}
				}
			}
			f.typ = x.Type
		case "optional":
			if s.ident != nil && slices.Contains(s.ident, f.id) || element && l == &s.fields {
				return tableErr("optional %s: it identifies rows", x.Path)
			}
			f.required = false
		default:
			return tableErr("%q is no step of a schema: add, drop, rename, widen, optional", x.Op)
		}
	}
	return e.setSchema(s)
}

// holder returns the number of the field that has this one in it, 0: the table.
func (s *iceSchema) holder(id int) (in int) {
	iceWalk(s.fields, "", func(_ string, f *iceField, _ *iceType) bool {
		if slices.ContainsFunc(f.typ.fields, func(k iceField) bool { return k.id == id }) {
			in = f.id
		}
		return in == 0
	})
	return in
}

// setSchema makes s the current schema: the same one if the table had it before.
func (e *tableEdit) setSchema(s *iceSchema) error {
	last, err := s.check()
	if err != nil {
		return err
	}
	m := e.m
	m.LastColumn = max(m.LastColumn, last)
	if s.equalTo(e.schema()) {
		return nil
	}
	e.dirty = true
	i := slices.IndexFunc(m.Schemas, func(o *iceSchema) bool { return s.equalTo(o) })
	if i < 0 {
		s.id = 0
		for _, o := range m.Schemas {
			s.id = max(s.id, o.id+1)
		}
		i, m.Schemas = len(m.Schemas), append(m.Schemas, s)
	}
	m.CurrentSchema = m.Schemas[i].id
	if m.Properties[tableMapping] != "" {
		return e.mapNames()
	}
	return nil
}

func (s *iceSchema) equalTo(o *iceSchema) bool {
	return slices.Equal(s.ident, o.ident) && (&iceType{kind: "struct", fields: s.fields}).equal(&iceType{kind: "struct", fields: o.fields})
}

// mapNames writes down which names mean which field, for files that have no numbers.
func (e *tableEdit) mapNames() error {
	names, err := e.m.names()
	if err != nil {
		return err
	}
	b, err := json.Marshal(iceNames(names, e.schema().fields))
	if err == nil && e.m.Properties[tableMapping] != string(b) {
		e.m.Properties[tableMapping], e.dirty = string(b), true
	}
	return err
}

// partitions makes fields the specification of files that come.
func (e *tableEdit) partitions(fields []TablePartition) error {
	m, s := e.m, e.schema()
	spec := &iceSpec{Fields: []icePart{}}
	names := map[string]bool{}
	for _, x := range fields {
		f := s.byPath(x.Column)
		if f == nil {
			return tableErr("partition: there is no column %q", x.Column)
		}
		p := icePart{Source: f.id, Transform: cmp.Or(x.Transform, "identity"), Name: x.Name}
		kind, _, err := iceTransform(p.Transform)
		if err != nil {
			return err
		}
		if p.Name == "" {
			p.Name = strings.ReplaceAll(x.Column, ".", "_")
			if kind != "identity" {
				p.Name += "_" + map[string]string{"truncate": "trunc"}[kind]
				if kind != "truncate" {
					p.Name = strings.TrimSuffix(p.Name, "_") + "_" + kind
				}
			}
		}
		if _, err := p.result(f.typ); err != nil {
			return err
		}
		if f.typ.floating() && kind == "identity" {
			return tableErr("partition %s: a %s may be no number, which files do not say", p.Name, f.typ)
		}
		if in := s.holder(f.id); in != 0 {
			if _, h := s.byID(in); h.typ.kind != "struct" {
				return tableErr("partition %s: a row has many of %s", p.Name, x.Column)
			}
		}
		if c := s.byPath(p.Name); names[p.Name] || c != nil && (c.id != f.id || kind != "identity") {
			return tableErr("partition %s: the name is taken", p.Name)
		}
		names[p.Name] = true
		for _, old := range m.Specs { // the same field keeps its number
			for _, q := range old.Fields {
				if q.Source == p.Source && q.Transform == p.Transform && !slices.ContainsFunc(spec.Fields, func(o icePart) bool { return o.ID == q.ID }) {
					p.ID = q.ID
				}
			}
		}
		if p.ID == 0 {
			m.LastPartition = max(m.LastPartition, 999) + 1
			p.ID = m.LastPartition
		}
		spec.Fields = append(spec.Fields, p)
	}
	i := slices.IndexFunc(m.Specs, func(o *iceSpec) bool { return slices.Equal(o.Fields, spec.Fields) })
	if i < 0 {
		for _, o := range m.Specs {
			spec.ID = max(spec.ID, o.ID+1)
		}
		i, m.Specs = len(m.Specs), append(m.Specs, spec)
		if e.v.version == 0 && len(m.Snapshots) == 0 { // the first one of a new table
			spec.ID, m.Specs, i = 0, []*iceSpec{spec}, 0
		}
	}
	if m.DefaultSpec != m.Specs[i].ID || e.v.version == 0 {
		m.DefaultSpec, e.dirty = m.Specs[i].ID, true
	}
	return nil
}

// ---- files -------------------------------------------------------------------------------

// files brings schema, specification and files of the change together, and makes the snapshot.
func (e *tableEdit) files(ctx context.Context, ref string, src []tableSource) error {
	x := e.x
	matches := make([]*tableMatch, len(src))
	where := func(i int, err error) error {
		f := src[i].from
		return fmt.Errorf("%s: %w", cmp.Or(f.Key, f.Path, f.Volume), err)
	}
	for round := 0; ; round++ { // a file may add what an earlier one is measured against
		s, grew := e.schema(), false
		for i := range src {
			var news []tableUnknown
			var err error
			if matches[i], news, err = e.m.match(src[i].info, e.schema()); err != nil {
				return where(i, err)
			}
			wider := slices.ContainsFunc(news, func(n tableUnknown) bool { return n.field != 0 })
			if len(news) > 0 && (x.MergeSchema || wider) {
				if !x.MergeSchema {
					return where(i, tableErr("%d columns are wider than the table's (%s); widen them first, or ask for merge_schema", len(news), news[0].path))
				}
				if s, err = e.merge(s, news); err != nil {
					return where(i, err)
				}
				if err := e.setSchema(s); err != nil {
					return where(i, err)
				}
				grew = true
			}
		}
		if !grew || round > 3 {
			break
		}
	}
	unmapped := map[string]bool{}
	for i, mt := range matches {
		if out := append(mt.unknown, mt.opaque...); len(out) > 0 {
			if !x.AllowUnmapped {
				return where(i, tableErr("the table has no column for %s; ask for merge_schema, or for allow_unmapped to leave them in the file unseen", strings.Join(out, ", ")))
			}
			for _, c := range out {
				unmapped[c] = true
			}
		}
		if !mt.byID && e.m.Properties[tableByName] != "true" {
			e.m.Properties[tableByName], e.dirty = "true", true
		}
	}
	for c := range unmapped {
		e.res.Unmapped = append(e.res.Unmapped, c)
	}
	slices.Sort(e.res.Unmapped)
	if e.m.Properties[tableByName] == "true" {
		if err := e.mapNames(); err != nil {
			return err
		}
	}
	if x.Partition != nil {
		if err := e.partitions(*x.Partition); err != nil {
			return err
		}
	}
	spec := e.m.spec(e.m.DefaultSpec)
	types, err := e.m.partTypes(spec)
	if err != nil {
		return err
	}
	adds := make([]tableFile, 0, len(src))
	for i := range src {
		f := tableFile{status: tableAdded, format: "PARQUET"}
		exact := matches[i].fill(&f)
		if f.part, err = e.partition(spec, types, matches[i], exact, src[i].add); err != nil {
			return where(i, err)
		}
		rel := src[i].add.Path
		if rel == "" {
			rel = "data/" + spec.dir(types, f.part) + src[i].name
		} else if !strings.HasPrefix(rel, "data/") || path.Clean(rel) != rel || !utf8.ValidString(rel) || len(rel) > 1024 {
			return where(i, tableErr("a data file lies below data/, not at %q", rel))
		}
		if e.here[rel] {
			return where(i, tableConflict("the change has %s twice", rel))
		}
		if e.v.rd != nil {
			if _, err := e.v.rd.Stat(rel); err == nil {
				return where(i, tableConflict("the table has the file %s already, in this or in another snapshot", rel))
			} else if !errors.Is(err, fs.ErrNotExist) {
				return where(i, err)
			}
		}
		e.here[rel], e.dirs[path.Dir(rel)] = true, true
		from := src[i].from
		e.data = append(e.data, FileTreeOp{Op: "compose", Path: rel, From: &from})
		f.path = e.at(rel)
		adds = append(adds, f)
	}
	if e.as == nil && len(adds) == 0 && len(x.Remove) == 0 && len(x.RemoveWhere) == 0 && !x.RemoveAll {
		if x.SameRows {
			return tableErr("same_rows needs files that go and files that come")
		}
		return nil
	}
	return e.commit(ctx, ref, adds)
}

// merge adds what files have and the schema has not.
func (e *tableEdit) merge(s *iceSchema, news []tableUnknown) (*iceSchema, error) {
	s = s.clone()
	m := e.m
	for _, n := range news {
		if n.field != 0 {
			_, f := s.byID(n.field)
			if t := n.c.iceTypeOf(func(*pqColumn) int { return 0 }); t.widens(f.typ) {
				f.typ = t
			}
			continue
		}
		name := n.path[strings.LastIndexByte(n.path, '.')+1:]
		if n.in == 0 {
			name = n.path
		}
		if id := m.taken(n.in, name, 0); id != 0 {
			return nil, tableErr("column %s: files without field numbers mean the column %d by this name", n.path, id)
		}
		var bad error
		number := func(c *pqColumn) int {
			if c.id > 0 {
				if c.id <= m.LastColumn {
					bad = tableErr("column %s of the file has the number %d, which the table has given away", n.path, c.id)
				}
				return c.id
			}
			m.LastColumn++
			return m.LastColumn
		}
		f := iceField{name: name, id: number(n.c)}
		if f.typ = n.c.iceTypeOf(number); bad != nil {
			return nil, bad
		}
		l := &s.fields
		if n.in != 0 {
			_, h := s.byID(n.in)
			l = &h.typ.fields
		}
		if !slices.ContainsFunc(*l, func(o iceField) bool { return o.name == name }) {
			*l = append(*l, f)
		}
		last, _ := s.check()
		m.LastColumn = max(m.LastColumn, last)
	}
	return s, nil
}

// dir is where files of a partition lie.
func (s *iceSpec) dir(types []*iceType, part [][]byte) string {
	var b strings.Builder
	for i := range s.Fields {
		if s.Fields[i].Transform == "void" {
			continue
		}
		v := s.Fields[i].text(types[i], part[i])
		if len(v) > 80 {
			h := sha256.Sum256([]byte(v))
			v = fmt.Sprintf("%x", h[:16])
		}
		b.WriteString(tableEscape(s.Fields[i].Name) + "=" + tableEscape(v) + "/")
	}
	return b.String()
}

// tableEscape makes one name of a directory that no reader takes for something else.
func tableEscape(x string) string {
	var b strings.Builder
	for i := 0; i < len(x); i++ {
		c := x[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' && i > 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "_%02X", c)
		}
	}
	if b.Len() > 120 {
		h := sha256.Sum256([]byte(x))
		return fmt.Sprintf("%x", h[:16])
	}
	return b.String()
}

// partition finds the one value of each field that all rows of the file have. A file that does not prove it is refused, unless its sender answers for it.
func (e *tableEdit) partition(spec *iceSpec, types []*iceType, mt *tableMatch, exact map[int]pqStats, a *TableAdd) ([][]byte, error) {
	out := make([][]byte, len(types))
	for name := range a.Partition {
		if !slices.ContainsFunc(spec.Fields, func(p icePart) bool { return p.Name == name }) {
			return nil, tableErr("the table has no partition field %q", name)
		}
	}
	there := map[int]bool{}
	for _, id := range mt.field {
		there[id] = true
	}
	for i := range spec.Fields {
		p := &spec.Fields[i]
		if p.Transform == "void" {
			continue
		}
		t := e.m.column(p.Source).typ
		s, ok := exact[p.Source]
		known := false
		switch {
		case !there[p.Source] || mt.file.rows == 0: // every row is null
			known = true
		case !ok || s.nulls < 0:
		case s.nulls == s.values:
			known = true
		case s.nulls == 0 && s.lo != nil && !t.floating():
			lo, hi := p.apply(t, s.lo), p.apply(t, s.hi)
			if known = types[i].compare(lo, hi) == 0 && (p.monotone() || t.compare(s.lo, s.hi) == 0); known {
				out[i] = append([]byte{}, lo...)
			}
		}
		given, has := a.Partition[p.Name]
		if a.part != nil && i < len(a.part) {
			if !known {
				out[i] = a.part[i]
			} else if v := a.part[i]; (v == nil) != (out[i] == nil) || v != nil && types[i].compare(v, out[i]) != 0 {
				return nil, tableErr("its partition %s is %s, not %s", p.Name, p.text(types[i], out[i]), p.text(types[i], v))
			}
			continue
		}
		if !has {
			if !known {
				return nil, tableErr("its rows are not proven to be in one partition %s (%s); store them in one file for each value, or partition the table otherwise", p.Name, p.Transform)
			}
			continue
		}
		var v []byte
		if given != nil {
			var err error
			if v, err = p.read(types[i], *given); err != nil {
				return nil, err
			}
			if v == nil {
				v = []byte{}
			}
		}
		same := (v == nil) == (out[i] == nil) && (v == nil || types[i].compare(v, out[i]) == 0)
		switch {
		case known && same, !known && a.Trust, !there[p.Source] && p.Transform == "identity": // of the last, the partition is the value that readers see
			out[i] = v
		case known:
			return nil, tableErr("its partition %s is %s, not %s", p.Name, p.text(types[i], out[i]), p.text(types[i], v))
		default:
			return nil, tableErr("the file does not prove that its partition %s is %s; trust_partition takes it as given", p.Name, p.text(types[i], v))
		}
	}
	return out, nil
}
