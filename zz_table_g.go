package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// ---- Iceberg's REST catalog -----------------------------------------------------------------
//
// Engines that write Iceberg tables put data files and manifests into a bucket and send a commit that names them, under conditions. Here
// such a commit becomes a TableChange: what its snapshots add and remove is found by comparing their manifests with those of the snapshot
// before, the files are taken into the tree and looked at like any others, and the manifests are the table's own. The commit's snapshots keep
// their numbers. What the writer put into the bucket is deleted once the table has it.
//
// The catalog's warehouse is that bucket. Writers are given a location in it, below iceStage; what is there already is named at its place in
// the tree. A table is called by the property zeros3.name, NAMESPACE.TABLE; a namespace is there as long as anybody asks for it.

const (
	zeros3IcebergPrefix = "/_zeros3/v1/iceberg/v1/"
	iceStage            = "_tables/"
	iceMaxSigned        = 4 << 20 // a body without a digest in its header, which is read before its signature is checked
)

type iceRequirement struct {
	Type          string `json:"type"`
	UUID          string `json:"uuid"`
	Ref           string `json:"ref"`
	Snapshot      *int64 `json:"snapshot-id"`
	LastField     *int   `json:"last-assigned-field-id"`
	Schema        *int   `json:"current-schema-id"`
	LastPartition *int   `json:"last-assigned-partition-id"`
	Spec          *int   `json:"default-spec-id"`
	Sort          *int   `json:"default-sort-order-id"`
}

type iceUpdate struct {
	Action      string            `json:"action"`
	Schema      *iceSchema        `json:"schema"`
	SchemaID    *int              `json:"schema-id"`
	Spec        *iceSpec          `json:"spec"`
	SpecID      *int              `json:"spec-id"`
	Snapshot    *tableSnapshot    `json:"snapshot"`
	Ref         string            `json:"ref-name"`
	Type        string            `json:"type"`
	SnapshotID  int64             `json:"snapshot-id"`
	SnapshotIDs []int64           `json:"snapshot-ids"`
	Updates     map[string]string `json:"updates"`
	Removals    []string          `json:"removals"`
	Sort        json.RawMessage   `json:"sort-order"`
	SortID      *int              `json:"sort-order-id"`
	Location    string            `json:"location"`
	UUID        string            `json:"uuid"`
	Format      int               `json:"format-version"`
}

// iceCommit is what a change from the catalog has beside a TableChange's fields.
type iceCommit struct {
	require []iceRequirement
	schemas []*iceSchema
	schema  *int              // the one to be current, -1: the last one added
	sorts   []json.RawMessage // orders added
	sort    *int
	snaps   []iceSnap
}

// iceSnap is one snapshot of a commit.
type iceSnap struct {
	snap   *tableSnapshot
	add    []TableAdd
	src    []tableSource
	remove []string
}

func iceErr(format string, a ...any) error { return tableErr("catalog: "+format, a...) }

// check is about the table as the commit finds it.
func (c *iceCommit) check(m *tableMetadata) error {
	fail := func(what string, have, want any) error {
		return tableConflict("%s is %v, and the commit expects %v", what, have, want)
	}
	for _, r := range c.require {
		num := func(what string, have int, want *int) error {
			if want == nil || *want != have {
				return fail(what, have, want)
			}
			return nil
		}
		var err error
		switch r.Type {
		case "assert-create":
			return tableConflict("the table is there")
		case "assert-table-uuid":
			if r.UUID != m.UUID {
				return fail("the table", m.UUID, r.UUID)
			}
		case "assert-ref-snapshot-id":
			ref, there := m.Refs[r.Ref]
			if there != (r.Snapshot != nil) || there && ref.ID != *r.Snapshot {
				return fail("the snapshot of "+r.Ref, ref.ID, r.Snapshot)
			}
		case "assert-last-assigned-field-id":
			err = num("the last column's number", m.LastColumn, r.LastField)
		case "assert-current-schema-id":
			err = num("the schema", m.CurrentSchema, r.Schema)
		case "assert-last-assigned-partition-id":
			err = num("the last partition field's number", m.LastPartition, r.LastPartition)
		case "assert-default-spec-id":
			err = num("the partition specification", m.DefaultSpec, r.Spec)
		case "assert-default-sort-order-id":
			err = num("the sort order", m.DefaultSort, r.Sort)
		default:
			err = iceErr("requirement %q is not known", r.Type)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// apply brings schemas and sort orders into the next metadata.
func (c *iceCommit) apply(e *tableEdit) error {
	m := e.m
	var last *iceSchema
	for _, s := range c.schemas {
		if _, err := s.check(); err != nil {
			return err
		}
		var bad error
		iceWalk(s.fields, "", func(p string, f *iceField, _ *iceType) bool { // what evolve would refuse
			was := m.column(f.id)
			switch {
			case was == nil:
				name := p[strings.LastIndexByte(p, '.')+1:]
				if id := m.taken(s.holder(f.id), name, f.id); id != 0 {
					bad = tableErr("column %s: files without field numbers mean the column %d by this name", p, id)
				} else if f.required && len(m.Snapshots) > 0 {
					bad = tableErr("column %s: the files that are there do not have it, so it can be null", p)
				}
			case was.typ.kind != f.typ.kind && !f.typ.widens(was.typ), !was.typ.nested() && !f.typ.widens(was.typ):
				bad = tableErr("column %s cannot become a %s", p, f.typ)
			case f.required && !was.required:
				bad = tableErr("column %s: rows may have been null", p)
			}
			return bad == nil
		})
		for _, p := range m.spec(m.DefaultSpec).Fields {
			if _, f := s.byID(p.Source); f == nil && p.Transform != "void" && bad == nil {
				bad = tableErr("the table is partitioned by column %d, which the schema lacks", p.Source)
			}
		}
		if bad != nil {
			return bad
		}
		last = s
	}
	if c.schema != nil {
		if *c.schema != -1 && (last == nil || last.id != *c.schema) {
			if last = m.schema(*c.schema); last == nil {
				return iceErr("there is no schema %d", *c.schema)
			}
		}
		if last == nil {
			return iceErr("no schema was added")
		}
		if err := e.setSchema(last.clone()); err != nil {
			return err
		}
	}
	if len(c.sorts) > 0 || c.sort != nil {
		var all []json.RawMessage
		if err := json.Unmarshal(m.SortOrders, &all); err != nil {
			return err
		}
		ids := map[int]bool{}
		at := func(b json.RawMessage) (int, error) {
			var x struct {
				ID *int `json:"order-id"`
			}
			if err := json.Unmarshal(b, &x); err != nil || x.ID == nil {
				return 0, iceErr("a sort order has a number")
			}
			return *x.ID, nil
		}
		for _, b := range all {
			if id, err := at(b); err == nil {
				ids[id] = true
			}
		}
		lastID := m.DefaultSort
		for _, b := range c.sorts {
			id, err := at(b)
			if err != nil {
				return err
			}
			if lastID = id; !ids[id] {
				all, ids[id], e.dirty = append(all, b), true, true
			}
		}
		if c.sort != nil {
			if *c.sort != -1 {
				lastID = *c.sort
			}
			if !ids[lastID] {
				return iceErr("there is no sort order %d", lastID)
			}
			e.dirty = e.dirty || m.DefaultSort != lastID
			m.DefaultSort = lastID
		}
		b, err := json.Marshal(all)
		if err != nil {
			return err
		}
		m.SortOrders = b
	}
	return nil
}

// iceChange turns a commit into a change. staged are the objects of the writer that the table does not need afterwards.
func (s *Store) iceChange(ctx context.Context, id, stage string, require []iceRequirement, updates []iceUpdate) (x TableChange, staged []ComposeSource, err error) {
	c := &iceCommit{require: require}
	x = TableChange{Table: id, Properties: map[string]*string{}, ice: c, AllowUnmapped: true}
	var v *tableView
	if slices.ContainsFunc(require, func(r iceRequirement) bool { return r.Type == "assert-create" }) { // the table comes with its content
		x.Create = true
		v = &tableView{s: s, id: id, meta: newTableMetadata(id)}
		for i := range updates {
			if u := &updates[i]; u.Action == "add-schema" && u.Schema != nil {
				v.meta.Schemas, v.meta.CurrentSchema = []*iceSchema{u.Schema}, u.Schema.id
			}
		}
		if len(v.meta.Schemas) == 0 {
			return x, nil, iceErr("a new table needs a schema")
		}
		if x.Schema, err = json.Marshal(v.meta.Schemas[0]); err != nil {
			return x, nil, err
		}
	} else if v, err = s.tableOpen(id, 0); err != nil {
		return x, nil, err
	}
	defer v.close()
	schema := v.meta.schema(v.meta.CurrentSchema)
	specs := slices.Clone(v.meta.Specs)
	refs := map[int64]string{}
	var spec *iceSpec
	for i := range updates {
		u := &updates[i]
		switch u.Action {
		case "assign-uuid":
			if u.UUID != id {
				return x, nil, iceErr("a table keeps its number, %s", id)
			}
		case "upgrade-format-version":
			if u.Format > 2 {
				return x, nil, iceErr("format version %d is not known", u.Format)
			}
		case "set-location":
			if strings.TrimSuffix(u.Location, "/") != stage {
				return x, nil, iceErr("a table's place is its tree")
			}
		case "add-schema":
			if u.Schema == nil {
				return x, nil, iceErr("no schema")
			}
			if !x.Create {
				c.schemas = append(c.schemas, u.Schema)
			}
		case "set-current-schema":
			if x.Create {
				break
			}
			if c.schema = u.SchemaID; u.SchemaID == nil {
				return x, nil, iceErr("no schema")
			}
			if *u.SchemaID == -1 && len(c.schemas) > 0 {
				schema = c.schemas[len(c.schemas)-1]
			} else if i := slices.IndexFunc(c.schemas, func(s *iceSchema) bool { return s.id == *u.SchemaID }); i >= 0 {
				schema = c.schemas[i]
			} else if s := v.meta.schema(*u.SchemaID); s != nil {
				schema = s
			}
		case "add-spec":
			if u.Spec == nil {
				return x, nil, iceErr("no partition specification")
			}
			specs = append(specs, u.Spec)
		case "set-default-spec":
			if u.SpecID == nil {
				return x, nil, iceErr("no partition specification")
			}
			i := len(specs) - 1
			if *u.SpecID != -1 {
				i = -1
				for k := range specs {
					if specs[k].ID == *u.SpecID {
						i = k
					}
				}
			}
			if i < 0 {
				return x, nil, iceErr("there is no partition specification %d", *u.SpecID)
			}
			spec = specs[i]
		case "add-sort-order":
			c.sorts = append(c.sorts, u.Sort)
		case "set-default-sort-order":
			c.sort = u.SortID
		case "set-properties":
			for k, val := range u.Updates {
				x.Properties[k] = &val
			}
		case "remove-properties":
			for _, k := range u.Removals {
				x.Properties[k] = nil
			}
		case "add-snapshot":
			if u.Snapshot == nil || u.Snapshot.ID <= 0 || u.Snapshot.List == "" {
				return x, nil, iceErr("no snapshot")
			}
			c.snaps = append(c.snaps, iceSnap{snap: u.Snapshot})
		case "set-snapshot-ref":
			if refs[u.SnapshotID] = u.Ref; !slices.ContainsFunc(c.snaps, func(n iceSnap) bool { return n.snap.ID == u.SnapshotID }) {
				x.Refs = append(x.Refs, TableRefChange{Name: u.Ref, Type: u.Type, Snapshot: u.SnapshotID})
			} else if u.Type != "branch" {
				return x, nil, iceErr("a new snapshot belongs to a branch")
			} else {
				x.Ref = u.Ref
			}
		case "remove-snapshot-ref":
			x.Refs = append(x.Refs, TableRefChange{Name: u.Ref, Remove: true})
		case "remove-snapshots":
			if len(u.SnapshotIDs) > 0 {
				x.Expire = &TableExpire{Snapshots: u.SnapshotIDs}
			}
		default:
			return x, nil, iceErr("update %q is not known", u.Action)
		}
	}
	if spec != nil {
		l := []TablePartition{}
		for _, p := range spec.Fields {
			path, _ := schema.byID(p.Source)
			if path == "" {
				return x, nil, iceErr("partition %s of no column", p.Name)
			}
			l = append(l, TablePartition{Column: path, Transform: p.Transform, Name: p.Name})
		}
		x.Partition = &l
	} else {
		spec = v.meta.spec(v.meta.DefaultSpec)
	}
	if len(c.snaps) == 0 {
		return x, nil, nil
	}
	if n := len(c.snaps); refs[c.snaps[n-1].snap.ID] == "" {
		return x, nil, iceErr("a new snapshot belongs to a branch")
	}
	if spec.ID != 0 && x.Create { // it will be the first one
		return x, nil, iceErr("the first partition specification has the number 0")
	}
	// Each snapshot against the one before it: only manifests that are in one of the two lists are read.
	w := &tableView{s: s, id: id, meta: v.meta.clone(), rd: v.rd}
	w.meta.Schemas, w.meta.Specs = append(w.meta.Schemas, c.schemas...), specs
	h := s.rootSources()
	defer h.held.close()
	seen := map[string]bool{}
	w.far = func(at string) ([]byte, error) {
		if rel, err := v.rel(at); err == nil {
			return v.read(rel)
		}
		if !strings.HasPrefix(at, stage+"/") {
			return nil, iceErr("%s is neither in the table nor where its writers put files", at)
		}
		b, k, err := tableAddress(at)
		if err != nil {
			return nil, err
		}
		src := ComposeSource{Bucket: b, Key: k}
		in, _, err := h.held.open(&src)
		if err != nil {
			return nil, err
		}
		if in.size > tableMaxFile {
			return nil, iceErr("%s has %d bytes", at, in.size)
		}
		if !seen[at] {
			seen[at], staged = true, append(staged, src)
		}
		return iceReadAll(in)
	}
	adopted := map[string]string{} // files of an earlier snapshot of the commit
	parent := v.meta.snapshot(v.meta.Refs[x.Ref].ID)
	before, err := v.manifests(parent)
	if err != nil {
		return x, nil, err
	}
	at := int64(0)
	if parent != nil {
		at = parent.ID
	}
	for i := range c.snaps {
		n := &c.snaps[i]
		if p := n.snap.Parent; p != nil && *p != at || p == nil && at != 0 {
			return x, nil, tableConflict("snapshot %d does not follow the newest one of %s, %d", n.snap.ID, x.Ref, at)
		}
		after, err := w.manifests(n.snap)
		if err != nil {
			return x, nil, err
		}
		files := func(l, other []tableManifest) (map[string]*tableFile, error) {
			had := map[string]bool{}
			for k := range other {
				had[other[k].path] = true
			}
			out := map[string]*tableFile{}
			err := w.leaves(tablePointers(l, func(r *tableManifest) bool { return !had[r.path] }), func(r *tableManifest, leaf *tableLeaf) error {
				for k := range leaf.files {
					if f := &leaf.files[k]; f.status != tableDeleted {
						if out[f.path] = f; f.status == tableAdded && r.spec != spec.ID && !slices.EqualFunc(w.meta.spec(r.spec).Fields, spec.Fields, func(a, b icePart) bool { return a.Source == b.Source && a.Transform == b.Transform }) {
							return iceErr("%s is of the partition specification %d, not of the present one", f.path, r.spec)
						}
					}
				}
				return nil
			})
			return out, err
		}
		if k := slices.IndexFunc(after, func(r tableManifest) bool { return r.content != 0 && r.live() > 0 }); k >= 0 {
			return x, nil, iceErr("delete files are not known here; let the writer write the files anew (copy-on-write)")
		}
		old, err := files(before, after)
		if err != nil {
			return x, nil, err
		}
		new, err := files(after, before)
		if err != nil {
			return x, nil, err
		}
		for p := range old {
			if new[p] == nil {
				rel, err := v.rel(p)
				if err != nil {
					if rel = adopted[p]; rel == "" {
						return x, nil, err
					}
				}
				n.remove = append(n.remove, rel)
			}
		}
		slices.Sort(n.remove)
		for _, p := range slices.Sorted(maps.Keys(new)) {
			f := new[p]
			if old[p] != nil {
				continue
			}
			if !strings.HasPrefix(p, stage+"/") {
				return x, nil, iceErr("the new file %s is not where the table's writers put files", p)
			}
			b, k, err := tableAddress(p)
			if err != nil {
				return x, nil, err
			}
			if !strings.EqualFold(f.format, "parquet") {
				return x, nil, iceErr("%s is a file of the format %s; Parquet is known here", p, f.format)
			}
			if !seen[p] {
				seen[p], staged = true, append(staged, ComposeSource{Bucket: b, Key: k})
			}
			a := TableAdd{From: ComposeSource{Bucket: b, Key: k}, Trust: true, part: f.part, rows: f.rows, size: f.size}
			n.add = append(n.add, a)
		}
		one := TableChange{Add: n.add}
		if n.src, err = s.tableSources(ctx, &one); err != nil {
			return x, nil, err
		}
		for k := range n.src {
			if q := &n.src[k]; q.info.rows != q.add.rows || q.info.size != q.add.size {
				return x, nil, iceErr("%s has %d rows and %d bytes, and its manifest says %d and %d", q.from.Key, q.info.rows, q.info.size, q.add.rows, q.add.size)
			}
			q := &n.src[k]
			adopted["s3://"+q.from.Bucket+"/"+q.from.Key] = "data/" + spec.dirOf(w.meta, q.add.part) + q.name
		}
		before, at = after, n.snap.ID
	}
	return x, staged, nil
}

func (p *iceSpec) dirOf(m *tableMetadata, part [][]byte) string {
	types, err := m.partTypes(p)
	if err != nil || len(types) != len(part) {
		return ""
	}
	return p.dir(types, part)
}

type iceErrorBody struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    int    `json:"code"`
	} `json:"error"`
}

func writeIceError(w http.ResponseWriter, err error) {
	code, kind := http.StatusInternalServerError, "ServiceFailure"
	for _, c := range []struct {
		err  error
		code int
		kind string
	}{{errTableConflict, http.StatusConflict, "CommitFailedException"}, {errVolumeConflict, http.StatusConflict, "CommitFailedException"}, {errVolumeBusy, http.StatusConflict, "CommitFailedException"},
		{errTableThere, http.StatusConflict, "AlreadyExistsException"}, {errNoSuchTable, http.StatusNotFound, "NoSuchTableException"}, {errNoSuchFileTree, http.StatusNotFound, "NoSuchTableException"},
		{errNoSuchKey, http.StatusBadRequest, "BadRequestException"}, {errNoSuchBucket, http.StatusBadRequest, "BadRequestException"}, {errVolumeArgument, http.StatusBadRequest, "BadRequestException"},
		{errTable, http.StatusBadRequest, "BadRequestException"}} {
		if errors.Is(err, c.err) {
			code, kind = c.code, c.kind
			break
		}
	}
	var b iceErrorBody
	b.Error.Message, b.Error.Type, b.Error.Code = err.Error(), kind, code
	writeSyncJSON(w, code, b)
}

var errTableThere = errors.New("table: there is one of this name")

// tableNamed finds a table by its name.
func (s *Store) tableNamed(name string) (string, error) {
	l, err := s.Tables()
	for _, i := range l {
		if err == nil && i.Name == name {
			return i.Table, nil
		}
	}
	return "", cmp.Or(err, fmt.Errorf("%w: %s", errNoSuchTable, name))
}

// handleIceberg serves the part of the REST catalog that engines need to find, create, read and change tables.
func (srv *Server) handleIceberg(w http.ResponseWriter, r *http.Request, rawPath, rawQuery string, check payloadCheck) {
	body, ok := readBufferedBodyLimit(w, r, rawPath, check, tableMaxBody)
	if !ok {
		return
	}
	code, reply, err := srv.store.iceberg(r.Context(), r.Method, strings.TrimPrefix(rawPath, zeros3IcebergPrefix), rawQuery, body)
	switch {
	case err != nil && r.Method == http.MethodHead:
		w.WriteHeader(http.StatusNotFound)
	case err != nil:
		writeIceError(w, err)
	case reply == nil:
		w.WriteHeader(code)
	default:
		writeSyncJSON(w, code, reply)
	}
}

type iceTableName struct {
	Namespace []string `json:"namespace"`
	Name      string   `json:"name"`
}

func (s *Store) iceberg(ctx context.Context, method, path, rawQuery string, body []byte) (code int, reply any, err error) {
	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		return 0, nil, iceErr("malformed query")
	}
	parts := strings.Split(path, "/")
	for i := range parts {
		if parts[i], err = url.PathUnescape(parts[i]); err != nil {
			return 0, nil, iceErr("malformed path")
		}
	}
	if method == "GET" && path == "config" {
		b := q.Get("warehouse")
		b = strings.Trim(strings.TrimPrefix(b, "s3://"), "/")
		if b == "" || s.HeadBucket(b) != nil {
			return 0, nil, iceErr("the warehouse is a bucket of the store, where writers put their files; %q is none", b)
		}
		return 200, map[string]any{"defaults": map[string]string{}, "overrides": map[string]string{"prefix": b}, "endpoints": []string{
			"GET /v1/{prefix}/namespaces", "POST /v1/{prefix}/namespaces", "GET /v1/{prefix}/namespaces/{namespace}", "HEAD /v1/{prefix}/namespaces/{namespace}",
			"GET /v1/{prefix}/namespaces/{namespace}/tables", "POST /v1/{prefix}/namespaces/{namespace}/tables", "GET /v1/{prefix}/namespaces/{namespace}/tables/{table}",
			"HEAD /v1/{prefix}/namespaces/{namespace}/tables/{table}", "POST /v1/{prefix}/namespaces/{namespace}/tables/{table}", "DELETE /v1/{prefix}/namespaces/{namespace}/tables/{table}"}}, nil
	}
	if len(parts) < 2 || parts[1] != "namespaces" || s.HeadBucket(parts[0]) != nil {
		return 0, nil, iceErr("%s %s is not served", method, path)
	}
	bucket, rest := parts[0], parts[2:]
	stage := func(id string) string { return "s3://" + bucket + "/" + iceStage + id }
	name := func(ns, table string) (string, error) {
		if ns == "" || table == "" || strings.ContainsAny(ns, "\x1f") || strings.Contains(table, ".") {
			return "", iceErr("a table is called NAMESPACE.TABLE, without dots in TABLE and levels in NAMESPACE")
		}
		return ns + "." + table, nil
	}
	loaded := func(id string) (int, any, error) {
		v, err := s.tableOpen(id, 0)
		if err != nil {
			return 0, nil, err
		}
		defer v.close()
		m := *v.meta
		m.Location = stage(id) // where writers put what is new; everything that is there has its own address
		return 200, map[string]any{"metadata-location": tableLocation(id) + "/" + tableMetaPath(v.version), "metadata": &m, "config": map[string]string{}}, nil
	}
	switch op := fmt.Sprint(method, " ", len(rest)); {
	case op == "GET 0":
		l, err := s.Tables()
		if err != nil {
			return 0, nil, err
		}
		out, seen := [][]string{}, map[string]bool{}
		for _, i := range l {
			if ns, _, ok := cutLast(i.Name, "."); ok && !seen[ns] && q.Get("parent") == "" {
				seen[ns] = true
				out = append(out, []string{ns})
			}
		}
		return 200, map[string]any{"namespaces": out}, nil
	case op == "POST 0":
		var x struct {
			Namespace []string `json:"namespace"`
		}
		if json.Unmarshal(body, &x) != nil || len(x.Namespace) != 1 || x.Namespace[0] == "" {
			return 0, nil, iceErr("a namespace has one level")
		}
		return 200, map[string]any{"namespace": x.Namespace, "properties": map[string]string{}}, nil
	case op == "GET 1":
		return 200, map[string]any{"namespace": rest[:1], "properties": map[string]string{}}, nil
	case op == "HEAD 1":
		return 204, nil, nil
	case len(rest) < 2 || rest[1] != "tables":
	case op == "GET 2":
		l, err := s.Tables()
		if err != nil {
			return 0, nil, err
		}
		out := []iceTableName{}
		for _, i := range l {
			if ns, t, ok := cutLast(i.Name, "."); ok && ns == rest[0] {
				out = append(out, iceTableName{[]string{ns}, t})
			}
		}
		return 200, map[string]any{"identifiers": out}, nil
	case op == "POST 2":
		var x struct {
			Name       string            `json:"name"`
			Location   string            `json:"location"`
			Schema     json.RawMessage   `json:"schema"`
			Spec       *iceSpec          `json:"partition-spec"`
			Sort       json.RawMessage   `json:"write-order"`
			Stage      bool              `json:"stage-create"`
			Properties map[string]string `json:"properties"`
		}
		if err := json.Unmarshal(body, &x); err != nil {
			return 0, nil, iceErr("%v", err)
		}
		n, err := name(rest[0], x.Name)
		if err != nil {
			return 0, nil, err
		}
		if x.Location != "" && !strings.HasPrefix(x.Location, "s3://"+bucket+"/") {
			return 0, nil, iceErr("a table's place is its tree, not %s", x.Location)
		}
		defer s.tables.turn("name")() // two creations of one name
		if _, err := s.tableNamed(n); err == nil {
			return 0, nil, fmt.Errorf("%w: %s", errTableThere, n)
		} else if !errors.Is(err, errNoSuchTable) {
			return 0, nil, err
		}
		c := TableChange{Create: true, Schema: x.Schema, Properties: map[string]*string{tableNameProp: &n}}
		for k, v := range x.Properties {
			if k != tableNameProp {
				c.Properties[k] = &v
			}
		}
		var schema iceSchema
		if err := json.Unmarshal(x.Schema, &schema); err != nil {
			return 0, nil, iceErr("schema: %v", err)
		}
		if x.Spec != nil {
			l := []TablePartition{}
			for _, p := range x.Spec.Fields {
				path, _ := schema.byID(p.Source)
				if path == "" {
					return 0, nil, iceErr("partition %s of no column", p.Name)
				}
				l = append(l, TablePartition{Column: path, Transform: p.Transform, Name: p.Name})
			}
			c.Partition = &l
		}
		if len(x.Sort) > 0 && string(x.Sort) != "null" {
			c.ice = &iceCommit{sorts: []json.RawMessage{x.Sort}, sort: new(int)}
			*c.ice.sort = -1
		}
		if x.Stage { // nothing is made: the commit that comes makes it, with its content
			if err := c.check(); err != nil {
				return 0, nil, err
			}
			v := &tableView{s: s, id: c.Table}
			if _, _, err := v.plan(ctx, &c, nil); err != nil {
				return 0, nil, err
			}
			m := *v.meta
			m.Location = stage(c.Table)
			return 200, map[string]any{"metadata": &m, "config": map[string]string{}}, nil
		}
		res, err := s.TableChange(ctx, c)
		if err != nil {
			return 0, nil, err
		}
		return loaded(res.Table)
	case len(rest) == 3:
		n, err := name(rest[0], rest[2])
		if err != nil {
			return 0, nil, err
		}
		id, err := s.tableNamed(n)
		if err != nil && (method != "POST" || !errors.Is(err, errNoSuchTable)) {
			return 0, nil, err
		}
		switch method {
		case "HEAD":
			return 204, nil, nil
		case "GET":
			return loaded(id)
		case "DELETE": // only with purgeRequested the files go; without it the table loses its name, and goes on under its ID
			if q.Get("purgeRequested") == "true" {
				return 204, nil, s.FileTreeDelete(id)
			}
			_, err := s.TableChange(ctx, TableChange{Table: id, Properties: map[string]*string{tableNameProp: nil}})
			return 204, nil, err
		case "POST":
			var x struct {
				Requirements []iceRequirement `json:"requirements"`
				Updates      []iceUpdate      `json:"updates"`
			}
			if err := json.Unmarshal(body, &x); err != nil {
				if !errors.Is(err, errTable) {
					err = iceErr("%v", err)
				}
				return 0, nil, err
			}
			create := slices.ContainsFunc(x.Requirements, func(r iceRequirement) bool { return r.Type == "assert-create" })
			switch {
			case create && err == nil:
				return 0, nil, fmt.Errorf("%w: %s", errTableThere, n)
			case !create && err != nil:
				return 0, nil, err
			case create:
				defer s.tables.turn("name")()
				if _, err := s.tableNamed(n); err == nil {
					return 0, nil, fmt.Errorf("%w: %s", errTableThere, n)
				}
				i := slices.IndexFunc(x.Updates, func(u iceUpdate) bool { return u.Action == "assign-uuid" })
				if i < 0 {
					return 0, nil, iceErr("a staged table is made with the number it was given")
				}
				id = x.Updates[i].UUID
			}
			c, staged, err := s.iceChange(ctx, id, stage(id), x.Requirements, x.Updates)
			if err != nil {
				return 0, nil, err
			}
			if c.Create {
				c.Properties[tableNameProp] = &n
			}
			if _, err := s.TableChange(ctx, c); err != nil {
				return 0, nil, err
			}
			for _, o := range staged { // the table has them; what stays after a crash does no harm
				s.DeleteObject(o.Bucket, o.Key)
			}
			return loaded(id)
		}
	}
	return 0, nil, iceErr("%s %s is not served", method, path)
}

func cutLast(x, sep string) (before, after string, ok bool) {
	if i := strings.LastIndex(x, sep); i >= 0 {
		return x[:i], x[i+len(sep):], true
	}
	return x, "", false
}
