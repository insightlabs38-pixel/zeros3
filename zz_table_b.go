package main

import (
	"bytes"
	"cmp"
	"compress/flate"
	"compress/gzip"
	"container/list"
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
	"sync"
	"time"
)

func sha256Sum16(x string) [16]byte { h := sha256.Sum256([]byte(x)); return [16]byte(h[:16]) }

func tableDeflate(b []byte) []byte {
	var out bytes.Buffer
	z, _ := flate.NewWriter(&out, flate.DefaultCompression)
	z.Write(b)
	z.Close()
	return out.Bytes()
}

func tableInflate(b []byte) ([]byte, error) {
	out, err := io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(b)), tableMaxFile+1))
	if err != nil || len(out) > tableMaxFile {
		return nil, fmt.Errorf("%w: a compressed block", errTableFile)
	}
	return out, nil
}

var (
	errTable         = errors.New("table: invalid request")
	errTableConflict = errors.New("table: conflict")
	errNoSuchTable   = errors.New("table: no such table")
)

func tableErr(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errTable}, a...)...)
}

func tableConflict(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errTableConflict}, a...)...)
}

const (
	tableMaxFile  = 512 << 20 // a metadata file
	tableMeta     = "metadata/"
	tableHint     = tableMeta + "version-hint.text"
	tableMapping  = "schema.name-mapping.default"
	tableByName   = "zeros3.columns-by-name" // property: a file without field numbers was added
	tableVersions = "write.metadata.previous-versions-max"
	tableNameProp = "zeros3.name"
	tableOpKey    = "zeros3.operation-id"
)

// Bounds; variables for tests and the lab.
var (
	tableBlock     = 16 << 10        // of a manifest list, before compression; a manifest is one block
	tableLeafBytes = int64(64 << 10) // the entries of a manifest before compression: about a quarter of that is stored
	tableMaxStats  = 100             // columns whose statistics are kept, as in other writers
	tableCacheMax  = int64(128 << 20)
	tableKeepMeta  = 10 // older metadata files
)

// ---- files of a table: rows of manifests ----------------------------------------------

type (
	iceCount struct {
		id int
		n  int64
	}
	iceBound struct {
		id int
		b  []byte
	}
)

func iceCountOf(l []iceCount, id int) (int64, bool) {
	i, ok := slices.BinarySearchFunc(l, id, func(c iceCount, id int) int { return cmp.Compare(c.id, id) })
	if !ok {
		return 0, false
	}
	return l[i].n, true
}

func iceBoundOf(l []iceBound, id int) []byte {
	i, ok := slices.BinarySearchFunc(l, id, func(c iceBound, id int) int { return cmp.Compare(c.id, id) })
	if !ok {
		return nil
	}
	return l[i].b
}

const (
	tableKept    = 0 // status of an entry
	tableAdded   = 1
	tableDeleted = 2
)

// tableFile is an entry of a manifest: one data file.
type tableFile struct {
	status         int
	snap, seq, fsq int64
	path, format   string
	part           [][]byte
	rows, size     int64
	sizes          []iceCount // of columns, by field, as those below
	counts, nulls  []iceCount
	nans           []iceCount
	lower, upper   []iceBound
	splits         []int64
	sort           int // -1: none
}

// tableManifest is a row of a manifest list.
type tableManifest struct {
	path                string
	length              int64
	spec, content       int
	seq, minSeq, snap   int64
	added, kept, gone   int
	rAdded, rKept, rOut int64
	sums                []tableSummary // by field of the specification
}

type tableSummary struct {
	null   bool
	nan    int8 // -1: not known
	lo, hi []byte
}

func (m *tableManifest) live() int { return m.added + m.kept }

// tableLeaf is a decoded manifest. It is shared and never changed.
type tableLeaf struct {
	spec    int
	content string
	files   []tableFile
	charge  int64
}

func tableManifestSchema(spec *iceSpec, types []*iceType) string {
	var parts []string
	for i, f := range spec.Fields {
		t, js := types[i], ""
		switch t.kind {
		case "date":
			js = `{"type":"int","logicalType":"date"}`
		case "time":
			js = `{"type":"long","logicalType":"time-micros"}`
		case "timestamp", "timestamptz":
			js = fmt.Sprintf(`{"type":"long","logicalType":"timestamp-micros","adjust-to-utc":%v}`, t.kind == "timestamptz")
		case "decimal":
			js = fmt.Sprintf(`{"type":"fixed","name":"decimal_%d_%d_f%d","size":%d,"logicalType":"decimal","precision":%d,"scale":%d}`, t.p, t.s, f.ID, iceDecimalSize(t.p), t.p, t.s)
		case "uuid":
			js = fmt.Sprintf(`{"type":"fixed","name":"uuid_f%d","size":16,"logicalType":"uuid"}`, f.ID)
		case "fixed":
			js = fmt.Sprintf(`{"type":"fixed","name":"fixed_f%d","size":%d}`, f.ID, t.p)
		case "binary":
			js = `"bytes"`
		default:
			js = strconv.Quote(t.kind)
		}
		name, _ := json.Marshal(f.Name)
		parts = append(parts, fmt.Sprintf(`{"name":%q,"type":["null",%s],"default":null,"field-id":%d,"iceberg-field-name":%s}`, avName(f.Name), js, f.ID, name))
	}
	m := func(name string, id, key, val int, typ string) string {
		return fmt.Sprintf(`{"name":%q,"type":["null",{"type":"array","items":{"type":"record","name":"k%d_v%d","fields":[{"name":"key","type":"int","field-id":%d},{"name":"value","type":%q,"field-id":%d}]},"logicalType":"map"}],"default":null,"field-id":%d}`,
			name, key, val, key, typ, val, id)
	}
	return `{"type":"record","name":"manifest_entry","fields":[{"name":"status","type":"int","field-id":0},` +
		`{"name":"snapshot_id","type":["null","long"],"default":null,"field-id":1},{"name":"sequence_number","type":["null","long"],"default":null,"field-id":3},` +
		`{"name":"file_sequence_number","type":["null","long"],"default":null,"field-id":4},{"name":"data_file","type":{"type":"record","name":"r2","fields":[` +
		`{"name":"content","type":"int","field-id":134},{"name":"file_path","type":"string","field-id":100},{"name":"file_format","type":"string","field-id":101},` +
		`{"name":"partition","type":{"type":"record","name":"r102","fields":[` + strings.Join(parts, ",") + `]},"field-id":102},` +
		`{"name":"record_count","type":"long","field-id":103},{"name":"file_size_in_bytes","type":"long","field-id":104},` +
		m("column_sizes", 108, 117, 118, "long") + "," + m("value_counts", 109, 119, 120, "long") + "," + m("null_value_counts", 110, 121, 122, "long") + "," +
		m("nan_value_counts", 137, 138, 139, "long") + "," + m("lower_bounds", 125, 126, 127, "bytes") + "," + m("upper_bounds", 128, 129, 130, "bytes") +
		`,{"name":"split_offsets","type":["null",{"type":"array","items":"long","element-id":133}],"default":null,"field-id":132},` +
		`{"name":"sort_order_id","type":["null","int"],"default":null,"field-id":140}]},"field-id":2}]}`
}

// iceDecimalSize is the least number of bytes that hold every decimal of p digits.
func iceDecimalSize(p int) int {
	for n := 1; ; n++ {
		if d := float64(8*n-1) * 0.30102999566398119521; int(d) >= p {
			return n
		}
	}
}

func (f *tableFile) append(b []byte, types []*iceType) []byte {
	opt := func(v int64, there bool) {
		if b = avOpt(b, there); there {
			b = binary.AppendVarint(b, v)
		}
	}
	b = binary.AppendVarint(b, int64(f.status))
	opt(f.snap, true)
	opt(f.seq, true)
	opt(f.fsq, true)
	b = avBytes(avBytes(append(b, 0), f.path), f.format)
	for i, t := range types {
		v := f.part[i]
		if b = avOpt(b, v != nil); v == nil {
			continue
		}
		switch {
		case t.integral():
			b = binary.AppendVarint(b, iceInt(v))
		case t.kind == "double" && len(v) == 4:
			b = binary.LittleEndian.AppendUint64(b, math.Float64bits(iceFloat(v)))
		case t.kind == "decimal":
			x := iceBig(v)
			fill := make([]byte, iceDecimalSize(t.p))
			copy(fill[max(0, len(fill)-len(v)):], v)
			for j := 0; j < len(fill)-len(v) && x.Sign() < 0; j++ {
				fill[j] = 0xff
			}
			b = append(b, fill...)
		case t.kind == "string" || t.kind == "binary":
			b = avBytes(b, v)
		default:
			b = append(b, v...)
		}
	}
	b = binary.AppendVarint(binary.AppendVarint(b, f.rows), f.size)
	counts := func(l []iceCount) {
		if b = avOpt(b, len(l) > 0); len(l) > 0 {
			b = binary.AppendVarint(b, int64(len(l)))
			for _, c := range l {
				b = binary.AppendVarint(binary.AppendVarint(b, int64(c.id)), c.n)
			}
			b = append(b, 0)
		}
	}
	bounds := func(l []iceBound) {
		if b = avOpt(b, len(l) > 0); len(l) > 0 {
			b = binary.AppendVarint(b, int64(len(l)))
			for _, c := range l {
				b = avBytes(binary.AppendVarint(b, int64(c.id)), c.b)
			}
			b = append(b, 0)
		}
	}
	counts(f.sizes)
	counts(f.counts)
	counts(f.nulls)
	counts(f.nans)
	bounds(f.lower)
	bounds(f.upper)
	if b = avOpt(b, len(f.splits) > 0); len(f.splits) > 0 {
		b = binary.AppendVarint(b, int64(len(f.splits)))
		for _, x := range f.splits {
			b = binary.AppendVarint(b, x)
		}
		b = append(b, 0)
	}
	opt(int64(f.sort), f.sort >= 0)
	return b
}

// tableEncodeLeaf writes a manifest. The entries' paths are what the file says: whole addresses.
func tableEncodeLeaf(files []tableFile, schema *iceSchema, spec *iceSpec, types []*iceType) []byte {
	js, _ := json.Marshal(schema)
	fields, _ := json.Marshal(append([]icePart{}, spec.Fields...))
	w := newAvWriter(tableManifestSchema(spec, types), 1<<20, [][2]string{{"schema", string(js)}, {"schema-id", strconv.Itoa(schema.id)},
		{"partition-spec", string(fields)}, {"partition-spec-id", strconv.Itoa(spec.ID)}, {"format-version", "2"}, {"content", "data"}})
	for i := range files {
		w.block = files[i].append(w.block, types)
		w.end()
	}
	return w.done()
}

func tableParseLeaf(b []byte, m *tableManifest, types []*iceType) (*tableLeaf, error) {
	l := &tableLeaf{spec: m.spec, charge: 256}
	ints := func(r *avReader, t *avType) (out []iceCount) {
		if t = r.pick(t); t == nil {
			return nil
		}
		if t.kind != "array" || t.of[0].kind != "record" || len(t.of[0].fields) != 2 {
			r.fail()
			return nil
		}
		kv := t.of[0].fields
		r.items(func() {
			k, _ := r.num(kv[0].typ)
			n, ok := r.num(kv[1].typ)
			if ok {
				out = append(out, iceCount{int(k), n})
			}
		})
		slices.SortFunc(out, func(a, b iceCount) int { return cmp.Compare(a.id, b.id) })
		l.charge += int64(len(out)) * 16
		return out
	}
	bounds := func(r *avReader, t *avType) (out []iceBound) {
		if t = r.pick(t); t == nil {
			return nil
		}
		if t.kind != "array" || t.of[0].kind != "record" || len(t.of[0].fields) != 2 {
			r.fail()
			return nil
		}
		kv := t.of[0].fields
		r.items(func() {
			k, _ := r.num(kv[0].typ)
			out = append(out, iceBound{int(k), append([]byte{}, r.data(kv[1].typ)...)})
			l.charge += int64(len(out[len(out)-1].b)) + 32
		})
		slices.SortFunc(out, func(a, b iceBound) int { return cmp.Compare(a.id, b.id) })
		return out
	}
	meta, err := avRecords(b, func(r *avReader, t *avType) error {
		f := tableFile{sort: -1, part: make([][]byte, len(types))}
		var snap, seq, fsq bool
		content := int64(0)
		var keyed bool
		for i := range t.fields {
			x := &t.fields[i]
			switch x.id {
			case 0:
				v, _ := r.num(x.typ)
				f.status = int(v)
			case 1:
				f.snap, snap = r.num(x.typ)
			case 3:
				f.seq, seq = r.num(x.typ)
			case 4:
				f.fsq, fsq = r.num(x.typ)
			case 2:
				d := r.pick(x.typ)
				if d == nil || d.kind != "record" {
					return fmt.Errorf("%w: manifest entry", errTableFile)
				}
				for j := range d.fields {
					y := &d.fields[j]
					switch y.id {
					case 134:
						content, _ = r.num(y.typ)
					case 100:
						f.path = string(r.data(y.typ))
					case 101:
						f.format = string(r.data(y.typ))
					case 102:
						p := r.pick(y.typ)
						if p == nil || p.kind != "record" || len(p.fields) != len(types) {
							return fmt.Errorf("%w: a partition of other fields than its specification", errTableFile)
						}
						for k := range p.fields {
							f.part[k] = append([]byte(nil), r.value(p.fields[k].typ, types[k])...)
						}
					case 103:
						f.rows, _ = r.num(y.typ)
					case 104:
						f.size, _ = r.num(y.typ)
					case 108:
						f.sizes = ints(r, y.typ)
					case 109:
						f.counts = ints(r, y.typ)
					case 110:
						f.nulls = ints(r, y.typ)
					case 137:
						f.nans = ints(r, y.typ)
					case 125:
						f.lower = bounds(r, y.typ)
					case 128:
						f.upper = bounds(r, y.typ)
					case 131:
						keyed = r.data(y.typ) != nil
					case 132:
						if s := r.pick(y.typ); s != nil && s.kind == "array" {
							r.items(func() { v, _ := r.num(s.of[0]); f.splits = append(f.splits, v) })
						}
					case 140:
						if v, ok := r.num(y.typ); ok {
							f.sort = int(v)
						}
					default:
						r.skip(y.typ)
					}
				}
			default:
				r.skip(x.typ)
			}
		}
		if r.bad {
			return nil
		}
		if keyed || content != 0 && m.content == 0 {
			return tableErr("%s is encrypted or no data file", f.path)
		}
		if f.status < tableKept || f.status > tableDeleted || f.path == "" || f.rows < 0 || f.size < 0 {
			return fmt.Errorf("%w: manifest entry", errTableFile)
		}
		if !snap { // inherited
			f.snap = m.snap
		}
		if !seq {
			f.seq = m.seq
		}
		if !fsq {
			f.fsq = m.seq
		}
		l.files = append(l.files, f)
		l.charge += int64(len(f.path)) + 320
		return nil
	})
	if err != nil {
		return nil, err
	}
	l.content = meta["content"]
	return l, nil
}

const tableListSchema = `{"type":"record","name":"manifest_file","fields":[{"name":"manifest_path","type":"string","field-id":500},` +
	`{"name":"manifest_length","type":"long","field-id":501},{"name":"partition_spec_id","type":"int","field-id":502},{"name":"content","type":"int","field-id":517},` +
	`{"name":"sequence_number","type":"long","field-id":515},{"name":"min_sequence_number","type":"long","field-id":516},{"name":"added_snapshot_id","type":"long","field-id":503},` +
	`{"name":"added_files_count","type":"int","field-id":504},{"name":"existing_files_count","type":"int","field-id":505},{"name":"deleted_files_count","type":"int","field-id":506},` +
	`{"name":"added_rows_count","type":"long","field-id":512},{"name":"existing_rows_count","type":"long","field-id":513},{"name":"deleted_rows_count","type":"long","field-id":514},` +
	`{"name":"partitions","type":["null",{"type":"array","items":{"type":"record","name":"r508","fields":[{"name":"contains_null","type":"boolean","field-id":509},` +
	`{"name":"contains_nan","type":["null","boolean"],"default":null,"field-id":518},{"name":"lower_bound","type":["null","bytes"],"default":null,"field-id":510},` +
	`{"name":"upper_bound","type":["null","bytes"],"default":null,"field-id":511}]},"element-id":508}],"default":null,"field-id":507}]}`

func tableEncodeList(l []tableManifest, snap, parent, seq int64) []byte {
	p := "null"
	if parent != 0 {
		p = strconv.FormatInt(parent, 10)
	}
	w := newAvWriter(tableListSchema, tableBlock, [][2]string{{"snapshot-id", strconv.FormatInt(snap, 10)}, {"parent-snapshot-id", p}, {"sequence-number", strconv.FormatInt(seq, 10)}, {"format-version", "2"}})
	for i := range l {
		m, b := &l[i], w.block
		b = avBytes(b, m.path)
		for _, v := range []int64{m.length, int64(m.spec), int64(m.content), m.seq, m.minSeq, m.snap, int64(m.added), int64(m.kept), int64(m.gone), m.rAdded, m.rKept, m.rOut} {
			b = binary.AppendVarint(b, v)
		}
		b = append(b, 2)
		if len(m.sums) > 0 {
			b = binary.AppendVarint(b, int64(len(m.sums)))
			for _, s := range m.sums {
				b = append(b, map[bool]byte{true: 1}[s.null])
				if b = avOpt(b, s.nan >= 0); s.nan >= 0 {
					b = append(b, byte(s.nan))
				}
				for _, x := range [][]byte{s.lo, s.hi} {
					if b = avOpt(b, x != nil); x != nil {
						b = avBytes(b, x)
					}
				}
			}
		}
		w.block = append(b, 0)
		w.end()
	}
	return w.done()
}

func tableParseList(b []byte) (out []tableManifest, err error) {
	_, err = avRecords(b, func(r *avReader, t *avType) error {
		m := tableManifest{}
		for i := range t.fields {
			x := &t.fields[i]
			n := func() int64 { v, _ := r.num(x.typ); return v }
			switch x.id {
			case 500:
				m.path = string(r.data(x.typ))
			case 501:
				m.length = n()
			case 502:
				m.spec = int(n())
			case 517:
				m.content = int(n())
			case 515:
				m.seq = n()
			case 516:
				m.minSeq = n()
			case 503:
				m.snap = n()
			case 504:
				m.added = int(n())
			case 505:
				m.kept = int(n())
			case 506:
				m.gone = int(n())
			case 512:
				m.rAdded = n()
			case 513:
				m.rKept = n()
			case 514:
				m.rOut = n()
			case 507:
				a := r.pick(x.typ)
				if a == nil {
					continue
				}
				if a.kind != "array" || a.of[0].kind != "record" {
					return fmt.Errorf("%w: manifest list", errTableFile)
				}
				r.items(func() {
					s := tableSummary{nan: -1}
					for j := range a.of[0].fields {
						y := &a.of[0].fields[j]
						switch y.id {
						case 509:
							v, _ := r.num(y.typ)
							s.null = v != 0
						case 518:
							if v, ok := r.num(y.typ); ok {
								s.nan = int8(v)
							}
						case 510:
							s.lo = r.data(y.typ)
						case 511:
							s.hi = r.data(y.typ)
						default:
							r.skip(y.typ)
						}
					}
					m.sums = append(m.sums, s)
				})
			default:
				r.skip(x.typ)
			}
		}
		if out = append(out, m); m.path == "" && !r.bad {
			return fmt.Errorf("%w: manifest list", errTableFile)
		}
		return nil
	})
	return out, err
}

// ---- metadata ---------------------------------------------------------------------

// tableMetadata is a metadata file of format version 2. What grows comes before what always changes, so that the next file shares its chunks.
type tableMetadata struct {
	Version       int                 `json:"format-version"`
	UUID          string              `json:"table-uuid"`
	Location      string              `json:"location"`
	Schemas       []*iceSchema        `json:"schemas"`
	Specs         []*iceSpec          `json:"partition-specs"`
	SortOrders    json.RawMessage     `json:"sort-orders"`
	Properties    map[string]string   `json:"properties,omitempty"`
	Snapshots     []*tableSnapshot    `json:"snapshots,omitempty"`
	SnapshotLog   []tableLogEntry     `json:"snapshot-log,omitempty"`
	MetadataLog   []tableMetaLog      `json:"metadata-log,omitempty"`
	Refs          map[string]tableRef `json:"refs,omitempty"`
	LastSeq       int64               `json:"last-sequence-number"`
	LastUpdated   int64               `json:"last-updated-ms"`
	LastColumn    int                 `json:"last-column-id"`
	CurrentSchema int                 `json:"current-schema-id"`
	DefaultSpec   int                 `json:"default-spec-id"`
	LastPartition int                 `json:"last-partition-id"`
	DefaultSort   int                 `json:"default-sort-order-id"`
	Current       *int64              `json:"current-snapshot-id,omitempty"`
}

type tableSnapshot struct {
	ID       int64             `json:"snapshot-id"`
	Parent   *int64            `json:"parent-snapshot-id,omitempty"`
	Seq      int64             `json:"sequence-number"`
	Time     int64             `json:"timestamp-ms"`
	List     string            `json:"manifest-list"`
	Summary  map[string]string `json:"summary,omitempty"`
	SchemaID *int              `json:"schema-id,omitempty"`
}

type tableLogEntry struct {
	ID   int64 `json:"snapshot-id"`
	Time int64 `json:"timestamp-ms"`
}

type tableMetaLog struct {
	File string `json:"metadata-file"`
	Time int64  `json:"timestamp-ms"`
}

type tableRef struct {
	ID        int64  `json:"snapshot-id"`
	Type      string `json:"type"` // branch or tag
	MinKeep   *int   `json:"min-snapshots-to-keep,omitempty"`
	MaxAge    *int64 `json:"max-snapshot-age-ms,omitempty"`
	MaxRefAge *int64 `json:"max-ref-age-ms,omitempty"`
}

func parseTableMetadata(b []byte) (*tableMetadata, error) {
	if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
		z, err := gzip.NewReader(bytes.NewReader(b))
		if err == nil {
			b, err = io.ReadAll(io.LimitReader(z, tableMaxFile))
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", errTableFile, err)
		}
	}
	m := &tableMetadata{}
	if err := json.Unmarshal(b, m); err != nil {
		if errors.Is(err, errTable) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %v", errTableFile, err)
	}
	if m.Version != 2 {
		return nil, tableErr("format version %d; only version 2 is known", m.Version)
	}
	bad := func(what string) (*tableMetadata, error) {
		return nil, fmt.Errorf("%w: metadata without its %s", errTableFile, what)
	}
	if m.schema(m.CurrentSchema) == nil {
		return bad("current schema")
	}
	if m.spec(m.DefaultSpec) == nil {
		return bad("partition specification")
	}
	if m.Current != nil && (*m.Current == -1 || *m.Current == 0) {
		m.Current = nil
	}
	if m.Refs == nil {
		m.Refs = map[string]tableRef{}
	}
	if m.Properties == nil {
		m.Properties = map[string]string{}
	}
	if _, ok := m.Refs["main"]; !ok && m.Current != nil {
		m.Refs["main"] = tableRef{ID: *m.Current, Type: "branch"}
	}
	for _, r := range m.Refs {
		if m.snapshot(r.ID) == nil {
			return bad("snapshots")
		}
	}
	for _, s := range m.Specs {
		if _, err := m.partTypes(s); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func (m *tableMetadata) schema(id int) *iceSchema {
	if i := slices.IndexFunc(m.Schemas, func(s *iceSchema) bool { return s.id == id }); i >= 0 {
		return m.Schemas[i]
	}
	return nil
}

func (m *tableMetadata) spec(id int) *iceSpec {
	if i := slices.IndexFunc(m.Specs, func(s *iceSpec) bool { return s.ID == id }); i >= 0 {
		return m.Specs[i]
	}
	return nil
}

func (m *tableMetadata) snapshot(id int64) *tableSnapshot {
	if i := slices.IndexFunc(m.Snapshots, func(s *tableSnapshot) bool { return s.ID == id }); i >= 0 {
		return m.Snapshots[i]
	}
	return nil
}

// column finds a field, also one that the current schema has no more.
func (m *tableMetadata) column(id int) *iceField {
	if _, f := m.schema(m.CurrentSchema).byID(id); f != nil {
		return f
	}
	for _, s := range slices.Backward(m.Schemas) {
		if _, f := s.byID(id); f != nil {
			return f
		}
	}
	return nil
}

// partTypes returns the types of a specification's values.
func (m *tableMetadata) partTypes(s *iceSpec) (out []*iceType, err error) {
	for i := range s.Fields {
		f := m.column(s.Fields[i].Source)
		if f == nil {
			return nil, fmt.Errorf("%w: partition %s of no column", errTableFile, s.Fields[i].Name)
		}
		t, err := s.Fields[i].result(f.typ)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func (m *tableMetadata) clone() *tableMetadata { // of what a change edits; schemas, specifications and snapshots are replaced, not changed
	c := *m
	c.Schemas, c.Specs, c.Snapshots = slices.Clone(m.Schemas), slices.Clone(m.Specs), slices.Clone(m.Snapshots)
	c.SnapshotLog, c.MetadataLog = slices.Clone(m.SnapshotLog), slices.Clone(m.MetadataLog)
	c.Properties, c.Refs = map[string]string{}, map[string]tableRef{}
	for k, v := range m.Properties {
		c.Properties[k] = v
	}
	for k, v := range m.Refs {
		c.Refs[k] = v
	}
	return &c
}

// ---- a table in a generation of a tree ---------------------------------------------------

// tableWork is what a store keeps for its tables: whose turn it is, and decoded manifests.
type tableWork struct {
	mu    sync.Mutex
	turns map[string]*tableTurn

	cmu   sync.Mutex
	leafs map[[32]byte]*list.Element
	lru   list.List
	bytes int64
}

type tableTurn struct {
	mu sync.Mutex
	n  int
}

// turn waits until no other change of the table is being planned here.
func (w *tableWork) turn(id string) func() {
	w.mu.Lock()
	if w.turns == nil {
		w.turns = map[string]*tableTurn{}
	}
	t := w.turns[id]
	if t == nil {
		t = &tableTurn{}
		w.turns[id] = t
	}
	t.n++
	w.mu.Unlock()
	t.mu.Lock()
	return func() {
		t.mu.Unlock()
		w.mu.Lock()
		if t.n--; t.n == 0 {
			delete(w.turns, id)
		}
		w.mu.Unlock()
	}
}

type tableCached struct {
	key  [32]byte
	leaf *tableLeaf
}

func (w *tableWork) get(key [32]byte) *tableLeaf {
	w.cmu.Lock()
	defer w.cmu.Unlock()
	if e := w.leafs[key]; e != nil {
		w.lru.MoveToFront(e)
		return e.Value.(*tableCached).leaf
	}
	return nil
}

func (w *tableWork) put(key [32]byte, l *tableLeaf) {
	w.cmu.Lock()
	defer w.cmu.Unlock()
	if w.leafs == nil {
		w.leafs = map[[32]byte]*list.Element{}
	}
	if w.leafs[key] != nil {
		return
	}
	w.leafs[key] = w.lru.PushFront(&tableCached{key, l})
	for w.bytes += l.charge; w.bytes > tableCacheMax && w.lru.Len() > 1; {
		c := w.lru.Remove(w.lru.Back()).(*tableCached)
		delete(w.leafs, c.key)
		w.bytes -= c.leaf.charge
	}
}

func tableLocation(id string) string { return "s3://" + treeBucketPrefix + id }

// tableView is a table as one generation of its tree has it, or as a change is making it.
type tableView struct {
	s        *Store
	id       string
	rd       *FileTreeReader // nil: a table that is being made
	version  int
	meta     *tableMetadata
	metaTime int64
	fresh    map[string][]byte // files a change adds, by path in the tree
	free     func()
	far      func(at string) ([]byte, error) // another table, out of buckets: reads by address

	files, bytes atomicCount // metadata read
}

type atomicCount struct {
	mu sync.Mutex
	n  int64
}

func (c *atomicCount) add(n int64) { c.mu.Lock(); c.n += n; c.mu.Unlock() }
func (c *atomicCount) get() int64  { c.mu.Lock(); defer c.mu.Unlock(); return c.n }

func (s *Store) tableOpen(id string, gen uint64) (*tableView, error) {
	rd, err := s.FileTreeOpenReader(id, gen)
	if errors.Is(err, errNoSuchFileTree) {
		return nil, fmt.Errorf("%w: %s", errNoSuchTable, volKey(id, gen))
	} else if err != nil {
		return nil, err
	}
	v := &tableView{s: s, id: id, rd: rd}
	v.free = s.beginRead()
	if err := v.load(); err != nil {
		v.close()
		return nil, err
	}
	return v, nil
}

func (v *tableView) close() {
	if v.free != nil {
		v.free()
	}
	if v.rd != nil {
		v.rd.Close()
	}
}

func tableMetaPath(n int) string { return fmt.Sprintf("%sv%d.metadata.json", tableMeta, n) }

func (v *tableView) load() error {
	b, err := v.read(tableHint)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: tree %s has none", errNoSuchTable, v.id)
	} else if err != nil {
		return err
	}
	if v.version, err = strconv.Atoi(strings.TrimSpace(string(b))); err != nil || v.version < 1 {
		return fmt.Errorf("%w: %s", errTableFile, tableHint)
	}
	if b, err = v.read(tableMetaPath(v.version)); err == nil {
		if v.meta, err = parseTableMetadata(b); err == nil {
			v.metaTime = v.meta.LastUpdated
		}
	}
	return err
}

// read returns a file of the tree, whole.
func (v *tableView) read(p string) ([]byte, error) {
	if b, ok := v.fresh[p]; ok {
		return b, nil
	}
	if v.rd == nil {
		return nil, fs.ErrNotExist
	}
	f, err := v.rd.Open(p)
	if err != nil {
		return nil, err
	}
	if f.Info.Size > tableMaxFile {
		return nil, fmt.Errorf("%w: %s has %d bytes", errTableFile, p, f.Info.Size)
	}
	b := make([]byte, f.Info.Size)
	if n, err := f.ReadAt(b, 0); n < len(b) {
		return nil, cmpErr(err, io.ErrUnexpectedEOF)
	}
	v.files.add(1)
	v.bytes.add(int64(len(b)))
	return b, nil
}

// rel turns an address of the table's metadata into a path of its tree.
func (v *tableView) rel(at string) (string, error) {
	for _, loc := range []string{v.meta.Location, tableLocation(v.id)} {
		if p, ok := strings.CutPrefix(at, strings.TrimSuffix(loc, "/")+"/"); ok && p != "" && path.Clean(p) == p && p[0] != '.' {
			return p, nil
		}
	}
	return "", fmt.Errorf("%w: %s is outside of the table", errTableFile, at)
}

// file reads what the metadata names.
func (v *tableView) file(at string) ([]byte, error) {
	if v.far != nil {
		return v.far(at)
	}
	p, err := v.rel(at)
	if err != nil {
		return nil, err
	}
	return v.read(p)
}

func (v *tableView) manifests(s *tableSnapshot) ([]tableManifest, error) {
	if s == nil {
		return nil, nil
	}
	b, err := v.file(s.List)
	if err != nil {
		return nil, err
	}
	return tableParseList(b)
}

func (v *tableView) leaf(m *tableManifest) (*tableLeaf, error) {
	spec := v.meta.spec(m.spec)
	if spec == nil {
		return nil, fmt.Errorf("%w: %s has the unknown partition specification %d", errTableFile, m.path, m.spec)
	}
	types, err := v.meta.partTypes(spec)
	if err != nil {
		return nil, err
	}
	h, known := sha256.New(), false
	if v.far == nil { // which bytes it has, the tree's map says without reading them
		p, err := v.rel(m.path)
		if err != nil {
			return nil, err
		}
		if known, err = v.identify(h, p); err != nil {
			return nil, err
		}
	}
	// What it inherits from its row, and how partitions are read, is part of what it is.
	fmt.Fprint(h, m.spec, " ", m.content, " ", m.snap, " ", m.seq, types)
	key := [32]byte(h.Sum(nil))
	if known {
		if l := v.s.tables.get(key); l != nil {
			return l, nil
		}
	}
	b, err := v.file(m.path)
	if err != nil {
		return nil, err
	}
	l, err := tableParseLeaf(b, m, types)
	if err == nil && known {
		v.s.tables.put(key, l)
	}
	return l, err
}

// identify writes what a file of the generation consists of: digests of chunks, or its bytes if they are in the map.
func (v *tableView) identify(h io.Writer, p string) (bool, error) {
	if _, ok := v.fresh[p]; ok || v.rd == nil {
		return false, nil
	}
	i, err := v.rd.Stat(p)
	if err != nil {
		return false, err
	}
	ext, err := v.rd.st.view.extents(i.Ino, 0, i.Size)
	for j := range ext {
		fmt.Fprint(h, ext[j].end, " ")
		h.Write(ext[j].encode())
	}
	fmt.Fprint(h, i.Size, " ")
	return err == nil, err
}

// leaves reads manifests at once and gives them to fn in order.
func (v *tableView) leaves(l []*tableManifest, fn func(m *tableManifest, l *tableLeaf) error) error {
	const batch = 64
	for ; len(l) > 0; l = l[min(batch, len(l)):] {
		part := l[:min(batch, len(l))]
		got, errs := make([]*tableLeaf, len(part)), make([]error, len(part))
		parallelFor(len(part), min(8, maintWorkers()*2), 1, func(i int) { got[i], errs[i] = v.leaf(part[i]) })
		for i := range part {
			if errs[i] != nil {
				return errs[i]
			}
			if err := fn(part[i], got[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

func tablePointers(l []tableManifest, keep func(m *tableManifest) bool) (out []*tableManifest) {
	for i := range l {
		if keep == nil || keep(&l[i]) {
			out = append(out, &l[i])
		}
	}
	return out
}

// at finds the snapshot that a request names: by number, name of a branch or tag, or time; without any, the current one. nil: the table has none.
func (m *tableMetadata) at(snapshot int64, ref string, asOf string) (*tableSnapshot, error) {
	given := 0
	for _, x := range []bool{snapshot != 0, ref != "", asOf != ""} {
		if x {
			given++
		}
	}
	switch {
	case given > 1:
		return nil, tableErr("a state is named by a snapshot, a branch or tag, or a time")
	case snapshot != 0:
		if s := m.snapshot(snapshot); s != nil {
			return s, nil
		}
		return nil, fmt.Errorf("%w: snapshot %d", errNoSuchTable, snapshot)
	case asOf != "":
		t, err := time.Parse(time.RFC3339Nano, asOf)
		if err != nil {
			return nil, tableErr("a time is given as RFC 3339, not %q", asOf)
		}
		var id int64
		for _, e := range m.SnapshotLog {
			if e.Time <= t.UnixMilli() {
				id = e.ID
			}
		}
		if s := m.snapshot(id); s != nil {
			return s, nil
		}
		return nil, fmt.Errorf("%w: no snapshot of %s is there any more", errNoSuchTable, asOf)
	case ref != "" && ref != "main":
		r, ok := m.Refs[ref]
		if !ok {
			return nil, fmt.Errorf("%w: branch or tag %q", errNoSuchTable, ref)
		}
		return m.snapshot(r.ID), nil
	}
	if m.Current == nil {
		return nil, nil
	}
	return m.snapshot(*m.Current), nil
}
