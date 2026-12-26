package main

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// ---- a dataset, and what it should be ------------------------------------------------------------

type df214Col struct {
	name string
	phys int64 // 1, 2, 6
	str  bool
	id   int64 // 0: none
	lo   []byte
	hi   []byte
	null int64 // -1: not said
}

// df214File is a file with a real footer and noise for pages.
func df214File(r *rand.Rand, rows int64, cols ...df214Col) []byte {
	b := append([]byte("PAR1"), make([]byte, 100+r.IntN(400))...)
	for i := 4; i < len(b); i++ {
		b[i] = byte(r.Uint32())
	}
	schema := []*tcFields{{{4, tcBinary, []byte("root")}, {5, tcI32, int64(len(cols))}}}
	var chunks []*tcFields
	for _, c := range cols {
		e := tcFields{{1, tcI32, c.phys}, {3, tcI32, int64(1)}, {4, tcBinary, []byte(c.name)}}
		if c.str {
			e = append(e, tcField{6, tcI32, int64(0)})
		}
		if c.name == "t" { // no type
			e = append(e, tcField{10, tcStruct, &tcFields{{11, tcStruct, &tcFields{}}}})
		}
		if c.id > 0 {
			e = append(e, tcField{9, tcI32, c.id})
		}
		schema = append(schema, &e)
		st := tcFields{}
		if c.null >= 0 {
			st = append(st, tcField{3, tcI64, c.null})
		}
		if c.lo != nil {
			st = append(st, tcField{5, tcBinary, c.hi}, tcField{6, tcBinary, c.lo})
		}
		m := &tcFields{{1, tcI32, c.phys}, {2, tcListType, &tcList{t: tcI32, items: []any{int64(0)}}}, {3, tcListType, &tcList{t: tcBinary, items: []any{[]byte(c.name)}}}, {4, tcI32, int64(0)},
			{5, tcI64, rows}, {6, tcI64, int64(10)}, {7, tcI64, int64(10)}, {9, tcI64, int64(4)}, {12, tcStruct, &st}}
		chunks = append(chunks, &tcFields{{2, tcI64, int64(4)}, {3, tcStruct, m}})
	}
	group := &tcFields{{1, tcListType, tcListOf(chunks)}, {2, tcI64, int64(10)}, {3, tcI64, rows}}
	foot := tcAppendFields(nil, &tcFields{{1, tcI32, int64(2)}, {2, tcListType, tcListOf(schema)}, {3, tcI64, rows}, {4, tcListType, tcListOf([]*tcFields{group})}})
	return append(binary.LittleEndian.AppendUint32(append(b, foot...), uint32(len(foot))), "PAR1"...)
}

func df214Long(name string, lo, hi int64) df214Col {
	return df214Col{name: name, phys: 2, lo: binary.LittleEndian.AppendUint64(nil, uint64(lo)), hi: binary.LittleEndian.AppendUint64(nil, uint64(hi))}
}

func df214Int(name string, lo, hi int32) df214Col {
	return df214Col{name: name, phys: 1, lo: binary.LittleEndian.AppendUint32(nil, uint32(lo)), hi: binary.LittleEndian.AppendUint32(nil, uint32(hi))}
}

func df214Str(name, lo, hi string) df214Col {
	return df214Col{name: name, phys: 6, str: true, lo: []byte(lo), hi: []byte(hi)}
}

// df214Set makes the prefix of the bucket hold exactly the files.
func df214Set(t testing.TB, s *Store, bucket, prefix string, was, now map[string][]byte) {
	t.Helper()
	for k := range was {
		if _, ok := now[k]; !ok {
			if err := s.DeleteObject(bucket, prefix+k); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, k := range slices.Sorted(maps.Keys(now)) {
		if old, ok := was[k]; !ok || &old[0] != &now[k][0] {
			if _, err := s.PutObject(bucket, prefix+k, now[k], "", nil); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func df214Take(t testing.TB, s *Store, series, bucket, prefix string) *CaptureResult {
	t.Helper()
	req := CaptureRequest{Version: 1, Series: series, Operation: newUUIDv7()}
	if series == "" {
		req.Series, req.New, req.Name = newUUIDv7(), true, "set"
		req.Members = []CaptureMember{{Name: "data", Kind: "snapshot", Bucket: bucket, Prefix: strings.TrimSuffix(prefix, "/")}}
	}
	r, err := s.CaptureTake(req, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// ---- a reader of Iceberg tables that shares nothing with the engine ----------------------------------

type df214Avro struct {
	b     []byte
	names map[string]any
}

func (a *df214Avro) long() int64 {
	var v uint64
	for s := 0; ; s += 7 {
		c := a.b[0]
		a.b = a.b[1:]
		if v |= uint64(c&127) << s; c < 128 {
			return int64(v>>1) ^ -int64(v&1)
		}
	}
}

func (a *df214Avro) bytes() []byte {
	n := a.long()
	p := a.b[:n]
	a.b = a.b[n:]
	return p
}

// value decodes by a schema. Records are maps from field IDs, as readers of Iceberg find fields.
func (a *df214Avro) value(s any) any {
	switch s := s.(type) {
	case []any:
		return a.value(s[a.long()])
	case string:
		switch s {
		case "null":
			return nil
		case "int", "long":
			return a.long()
		case "string":
			return string(a.bytes())
		case "bytes":
			return a.bytes()
		case "boolean":
			c := a.b[0]
			a.b = a.b[1:]
			return c == 1
		}
		panic("type " + s)
	case map[string]any:
		switch s["type"] {
		case "record":
			out := map[int]any{}
			for _, f := range s["fields"].([]any) {
				f := f.(map[string]any)
				out[int(f["field-id"].(float64))] = a.value(f["type"])
			}
			return out
		case "array":
			var out []any
			for n := a.long(); n != 0; n = a.long() {
				for ; n > 0; n-- {
					out = append(out, a.value(s["items"]))
				}
			}
			return out
		}
		return a.value(s["type"])
	}
	panic(fmt.Sprint(s))
}

func df214Records(b []byte) (meta map[string]string, out []map[int]any) {
	if string(b[:4]) != "Obj\x01" {
		panic("magic")
	}
	a := &df214Avro{b: b[4:]}
	meta = map[string]string{}
	for n := a.long(); n != 0; n = a.long() {
		for ; n > 0; n-- {
			k := string(a.bytes())
			meta[k] = string(a.bytes())
		}
	}
	mark := a.b[:16]
	a.b = a.b[16:]
	var schema any
	if err := json.Unmarshal([]byte(meta["avro.schema"]), &schema); err != nil {
		panic(err)
	}
	for len(a.b) > 0 {
		n := a.long()
		p, err := io.ReadAll(flate.NewReader(bytes.NewReader(a.bytes())))
		if err != nil || !bytes.Equal(a.b[:16], mark) {
			panic("block")
		}
		a.b = a.b[16:]
		in := &df214Avro{b: p}
		for ; n > 0; n-- {
			out = append(out, in.value(schema).(map[int]any))
		}
		if len(in.b) != 0 {
			panic("rest")
		}
	}
	return meta, out
}

type df214Data struct {
	part    string
	sum     string
	records int64
	seq     int64
}

type df214Table struct {
	hint      int
	raw       []byte
	meta      map[string]any
	tags      map[string]map[string]int // tag: file (partition, content) and how often
	closure   map[string]bool           // keys below the location
	manifests int                       // of the current snapshot
}

// df214Load reads a table from its pointer, checks what the specification asks of it, and gives what every tag has.
func df214Load(t testing.TB, s *Store, bucket, prefix string) *df214Table {
	t.Helper()
	get := func(key string) []byte {
		_, b, err := s.GetObject(bucket, key)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return b
	}
	loc := "s3://" + bucket + "/" + prefix
	x := &df214Table{tags: map[string]map[string]int{}, closure: map[string]bool{"metadata/version-hint.text": true}}
	open := func(p any) []byte {
		rest, ok := strings.CutPrefix(p.(string), loc)
		if !ok {
			t.Fatalf("%v lies outside of %s", p, loc)
		}
		x.closure[rest] = true
		return get(prefix + rest)
	}
	var err error
	if x.hint, err = strconv.Atoi(string(get(prefix + "metadata/version-hint.text"))); err != nil {
		t.Fatal(err)
	}
	x.raw = open(fmt.Sprintf("%smetadata/v%d.metadata.json", loc, x.hint))
	d := json.NewDecoder(bytes.NewReader(x.raw))
	d.UseNumber()
	if err := d.Decode(&x.meta); err != nil {
		t.Fatal(err)
	}
	num := func(v any) int64 { n, _ := v.(json.Number).Int64(); return n }
	if num(x.meta["format-version"]) != 2 || x.meta["location"].(string)+"/" != loc {
		t.Fatalf("metadata: %s", x.raw)
	}
	for _, l := range x.meta["metadata-log"].([]any) {
		open(l.(map[string]any)["metadata-file"])
	}
	schemas := map[int64]bool{}
	for _, sc := range x.meta["schemas"].([]any) {
		sc := sc.(map[string]any)
		schemas[num(sc["schema-id"])] = true
		seen := map[int64]bool{}
		for _, f := range sc["fields"].([]any) {
			id := num(f.(map[string]any)["id"])
			if seen[id] || id > num(x.meta["last-column-id"]) {
				t.Fatalf("field ID %d", id)
			}
			seen[id] = true
		}
	}
	live := map[int64]map[string]df214Data{}
	parent, seq := int64(0), int64(0)
	for _, sn := range x.meta["snapshots"].([]any) {
		sn := sn.(map[string]any)
		id := num(sn["snapshot-id"])
		if !schemas[num(sn["schema-id"])] || num(sn["sequence-number"]) <= seq || num(sn["sequence-number"]) > num(x.meta["last-sequence-number"]) {
			t.Fatalf("snapshot %v", sn)
		}
		seq = num(sn["sequence-number"])
		if p, ok := sn["parent-snapshot-id"]; ok != (parent != 0) || ok && num(p) != parent {
			t.Fatalf("parent of %v, not %d", sn, parent)
		}
		files, added, gone := map[string]df214Data{}, map[string]bool{}, map[string]bool{}
		_, ms := df214Records(open(sn["manifest-list"]))
		x.manifests = len(ms)
		for _, m := range ms {
			b := open(m[500])
			if int64(len(b)) != m[501] {
				t.Fatalf("a manifest has %d bytes, its list says %d", len(b), m[501])
			}
			hdr, es := df214Records(b)
			if hdr["format-version"] != "2" || hdr["content"] != "data" || hdr["schema"] == "" || hdr["partition-spec"] == "" {
				t.Fatalf("manifest header %v", hdr)
			}
			n, rec := [3]int64{}, [3]int64{}
			least := int64(math.MaxInt64)
			for _, e := range es {
				f := e[2].(map[int]any)
				st := e[0].(int64)
				n[st]++
				rec[st] += f[103].(int64)
				p, ok := strings.CutPrefix(f[100].(string), loc)
				if !ok || f[134] != int64(0) || f[101] != "PARQUET" {
					t.Fatalf("file %v", f)
				}
				var part []string
				ids := slices.Sorted(maps.Keys(f[102].(map[int]any)))
				for i, k := range ids {
					v := f[102].(map[int]any)[k]
					sums := m[507].([]any)[i].(map[int]any)
					if v == nil {
						part = append(part, "null")
						if sums[509] != true {
							t.Fatal("a manifest does not say that it has nulls")
						}
						continue
					}
					part = append(part, fmt.Sprint(v))
					if str, ok := v.(string); ok && (str < string(sums[510].([]byte)) || str > string(sums[511].([]byte))) {
						t.Fatalf("%q is outside of the manifest's bounds", v)
					}
				}
				if e[1] == nil || e[3] == nil || e[4] == nil || e[3].(int64) > seq {
					t.Fatalf("entry %v", e)
				}
				if st == 2 {
					if e[1] == id {
						gone[p] = true
					}
					continue
				}
				least = min(least, e[3].(int64))
				if st == 1 && (e[1] == id) != (m[503] == id) || st == 1 && e[3] != m[515] {
					t.Fatalf("an added file of snapshot %v in a manifest of %v", e[1], m[503])
				}
				if e[1] == id {
					added[p] = true
				}
				if _, twice := files[p]; twice {
					t.Fatalf("%s is there twice", p)
				}
				data := open(f[100])
				if int64(len(data)) != f[104] {
					t.Fatalf("%s has %d bytes, not %v", p, len(data), f[104])
				}
				sum := sha256.Sum256(data)
				files[p] = df214Data{strings.Join(part, "|"), hex.EncodeToString(sum[:]), f[103].(int64), e[3].(int64)}
			}
			if n[0]+n[1] == 0 && m[503] != id {
				t.Fatal("a manifest without files stays in the list")
			}
			if n != [3]int64{m[505].(int64), m[504].(int64), m[506].(int64)} || rec != [3]int64{m[513].(int64), m[512].(int64), m[514].(int64)} || n[0]+n[1] > 0 && least != m[516] {
				t.Fatalf("a list says %v of a manifest with %v and %v", m, n, rec)
			}
		}
		// The snapshot is its parent, without what it says went, with what it says came.
		if was := live[parent]; was != nil {
			want := maps.Clone(was)
			for p := range gone {
				if _, ok := want[p]; !ok {
					t.Fatalf("%s went and was not there", p)
				}
				delete(want, p)
			}
			for p := range added {
				want[p] = files[p]
			}
			if !maps.Equal(want, files) {
				t.Fatalf("snapshot %d is not its parent and its changes: %d and %d files", id, len(files), len(want))
			}
		}
		su := sn["summary"].(map[string]any)
		var bytes, records int64
		for p, f := range files {
			records += f.records
			_, b, _ := s.GetObject(bucket, prefix+p)
			bytes += int64(len(b))
		}
		if su["total-data-files"] != fmt.Sprint(len(files)) || su["total-records"] != fmt.Sprint(records) || su["total-files-size"] != fmt.Sprint(bytes) || parent != 0 && su["added-data-files"] != fmt.Sprint(len(added)) ||
			parent != 0 && su["deleted-data-files"] != fmt.Sprint(len(gone)) {
			t.Fatalf("summary %v of %d files, %d records, %d bytes, %d added, %d gone", su, len(files), records, bytes, len(added), len(gone))
		}
		if op := su["operation"]; parent != 0 && op != map[[2]bool]string{{true, false}: "append", {false, true}: "delete", {true, true}: "overwrite"}[[2]bool{len(added) > 0, len(gone) > 0}] {
			t.Fatalf("%v with %d and %d", op, len(added), len(gone))
		}
		live[id], parent = files, id
	}
	if num(x.meta["current-snapshot-id"]) != parent {
		t.Fatal("the current snapshot is not the newest")
	}
	for name, ref := range x.meta["refs"].(map[string]any) {
		files := live[num(ref.(map[string]any)["snapshot-id"])]
		if files == nil {
			t.Fatalf("%s has no snapshot", name)
		}
		n := map[string]int{}
		for _, f := range files {
			n[f.part+" "+f.sum]++
		}
		x.tags[name] = n
	}
	return x
}

// keys lists what lies below the location.
func df214Keys(t testing.TB, s *Store, bucket, prefix string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	l, err := s.captureSnapshotEntries(bucket, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range l {
		if k, ok := strings.CutPrefix(e.Key, prefix); ok {
			out[k] = true
		}
	}
	return out
}

// df214Want is what a table should have of a version: files by partition values and content.
func df214Want(files map[string][]byte) map[string]int {
	out := map[string]int{}
	for p, b := range files {
		if path.Ext(p) != ".parquet" {
			continue
		}
		var part []string
		for _, d := range strings.Split(p, "/") {
			if _, v, ok := strings.Cut(d, "="); ok {
				if v == "__HIVE_DEFAULT_PARTITION__" {
					v = "null"
				} else {
					v = strings.ReplaceAll(v, "%2F", "/")
				}
				part = append(part, v)
			}
		}
		sum := sha256.Sum256(b)
		out[strings.Join(part, "|")+" "+hex.EncodeToString(sum[:])]++
	}
	return out
}

// df214Step changes a dataset at random.
func df214Step(r *rand.Rand, was map[string][]byte) map[string][]byte {
	now := maps.Clone(was)
	some := func() string {
		l := slices.DeleteFunc(slices.Sorted(maps.Keys(now)), func(k string) bool { return k == "_SUCCESS" })
		if len(l) == 0 {
			return ""
		}
		return l[r.IntN(len(l))]
	}
	name := func() string {
		return fmt.Sprintf("dt=2026-01-%02d/r=%s/f%d.parquet", 1+r.IntN(4), []string{"eu", "__HIVE_DEFAULT_PARTITION__", "a%2Fb"}[r.IntN(3)], r.IntN(6))
	}
	file := func() []byte {
		cols := []df214Col{df214Long("n", int64(r.IntN(50)), int64(50+r.IntN(50)))}
		if r.IntN(3) == 0 {
			cols = append(cols, df214Str(fmt.Sprintf("c%d", r.IntN(4)), "a", "b"))
		}
		return df214File(r, int64(r.IntN(100)), cols...)
	}
	for n := r.IntN(4); n > 0; n-- {
		switch k := some(); r.IntN(8) {
		case 0, 1, 2: // also in place
			now[name()] = file()
		case 3:
			delete(now, k)
		case 4: // rename, perhaps to another partition
			if b := now[k]; b != nil {
				delete(now, k)
				now[name()] = b
			}
		case 5: // the same content once more
			if b := now[k]; b != nil {
				now[name()] = b
			}
		case 6: // the same bytes stored again
			if b := now[k]; b != nil {
				now[k] = slices.Clone(b)
			}
		case 7:
			for range 5 {
				now[name()] = file()
			}
		}
	}
	if r.IntN(3) == 0 {
		now["_SUCCESS"] = []byte{byte(r.IntN(3))}
	}
	return now
}

// Every published snapshot is the capture that its tag names, whatever happened between: publications one by one or many at once, a base
// that was pruned, snapshots that expired. No file lies in the table that no snapshot has. The same steps make the same table.
func TestDF214Histories(t *testing.T) {
	defer func(a, b int) { dsManifestFiles, dsManifestMerge = a, b }(dsManifestFiles, dsManifestMerge)
	ctx := context.Background()
	for seed := range uint64(12) {
		r := rand.New(rand.NewPCG(seed, 214))
		dsManifestFiles, dsManifestMerge = 1+r.IntN(20), 1+r.IntN(4)
		s := df163Open(t, t.TempDir())
		mustOK(t, s.CreateBucket("lake"))
		mustOK(t, s.CreateBucket("tables"))
		now := map[string][]byte{"dt=2026-01-01/r=eu/first.parquet": df214File(r, 5, df214Long("n", 1, 2))}
		if seed%4 == 3 { // it begins without data
			now = map[string][]byte{"_SUCCESS": {1}}
		}
		was := map[string][]byte{}
		series := ""
		versions := map[string]map[string]int{}
		type step struct {
			gen  uint64
			keep int
		}
		var steps []step
		var last []byte
		pruned := false
		for v := uint64(1); v <= 14; v++ {
			df214Set(t, s, "lake", "x/", was, now)
			c := df214Take(t, s, series, "lake", "x/")
			series = c.Series
			versions[fmt.Sprintf("capture-%d", v)] = df214Want(now)
			was, now = now, df214Step(r, now)
			if r.IntN(3) > 0 && v < 14 {
				continue
			}
			keep := 0
			if r.IntN(3) == 0 {
				keep = 1 + r.IntN(4)
			}
			q := DatasetPublish{Version: 1, Series: series, To: "s3://tables/a/b", Keep: keep}
			plan := q
			plan.DryRun = true
			before := df214Keys(t, s, "tables", "")
			would, perr := s.DatasetPublish(ctx, plan)
			if !maps.Equal(before, df214Keys(t, s, "tables", "")) {
				t.Fatal("a plan changed something")
			}
			res, err := s.DatasetPublish(ctx, q)
			if len(df214Want(was)) == 0 && len(last) == 0 && err != nil && perr != nil {
				continue // still nothing
			}
			mustOK(t, err)
			mustOK(t, perr)
			if would.Snapshot != res.Snapshot || would.Version != res.Version || would.Files != res.Files || would.MetaBytes != res.MetaBytes {
				t.Fatalf("seed %d: planned %+v, done %+v", seed, would, res)
			}
			steps = append(steps, step{v, keep})
			x := df214Load(t, s, "tables", "a/b/")
			last = x.raw
			if x.hint != res.Version || x.tags[fmt.Sprintf("capture-%d", v)] == nil || !maps.Equal(x.tags["main"], versions[fmt.Sprintf("capture-%d", v)]) {
				t.Fatalf("seed %d: after %d the table is not the dataset", seed, v)
			}
			for tag, have := range x.tags {
				if want := versions[tag]; tag != "main" && !maps.Equal(have, want) {
					t.Fatalf("seed %d: %s has %d files, the capture %d", seed, tag, len(have), len(want))
				}
			}
			if n := len(x.meta["snapshots"].([]any)); keep > 0 && n > keep {
				t.Fatalf("%d snapshots, %d were to stay", n, keep)
			}
			if all := df214Keys(t, s, "tables", "a/b/"); !maps.Equal(all, x.closure) {
				for k := range all {
					if !x.closure[k] {
						t.Logf("nobody has %s", k)
					}
				}
				t.Fatalf("seed %d: the location has %d objects, the table %d", seed, len(all), len(x.closure))
			}
			if again, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, To: "s3://tables/a/b"}); err != nil || len(again.Snapshots) != 0 || again.Version != res.Version || again.ETag != res.ETag || again.Files != res.Files {
				t.Fatalf("again: %+v, %v", again, err)
			}
			if r.IntN(4) == 0 { // the base goes
				df214Set(t, s, "lake", "x/", was, now)
				df214Take(t, s, series, "lake", "x/")
				v++
				versions[fmt.Sprintf("capture-%d", v)] = df214Want(now)
				_, err := s.CapturePrune(series, 1)
				mustOK(t, err)
				was, now, pruned = now, df214Step(r, now), true
			}
		}
		if !pruned { // the same steps in the same place
			for k := range df214Keys(t, s, "tables", "") {
				mustOK(t, s.DeleteObject("tables", k))
			}
			for _, st := range steps {
				_, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, Generation: st.gen, To: "s3://tables/a/b", Keep: st.keep})
				mustOK(t, err)
			}
			if x := df214Load(t, s, "tables", "a/b/"); !bytes.Equal(x.raw, last) {
				t.Fatalf("seed %d: made again, the table is another one", seed)
			}
		}
		if seed%4 == 0 { // the table needs nothing of the dataset
			for k := range df214Keys(t, s, "lake", "") {
				mustOK(t, s.DeleteObject("lake", k))
			}
			_, err := s.CaptureDelete(series)
			mustOK(t, err)
			zero := 0
			gone, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "lake", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&gone))
			mustOK(t, df205Maintain(s))
			df214Load(t, s, "tables", "a/b/")
		}
	}
}

// ---- feeds ----------------------------------------------------------------------------------------

type df214Feed struct {
	head  DatasetHead
	lines []DatasetChange
	end   DatasetEnd
}

func df214Changes(t testing.TB, s *Store, q DatasetQuery) (*df214Feed, []byte, error) {
	t.Helper()
	var b bytes.Buffer
	if err := s.DatasetChanges(context.Background(), q, &b, nil); err != nil {
		if b.Len() > 0 {
			t.Fatal("a refused feed has begun")
		}
		return nil, nil, err
	}
	l := bytes.Split(bytes.TrimSuffix(b.Bytes(), []byte("\n")), []byte("\n"))
	f := &df214Feed{lines: make([]DatasetChange, len(l)-2)}
	mustOKTB(t, json.Unmarshal(l[0], &f.head))
	mustOKTB(t, json.Unmarshal(l[len(l)-1], &f.end))
	for i := range f.lines {
		mustOKTB(t, json.Unmarshal(l[i+1], &f.lines[i]))
	}
	return f, b.Bytes(), nil
}

func df214Sums(files map[string][]byte, keep func(string) bool) map[string]string {
	out := map[string]string{}
	for p, b := range files {
		if keep == nil || keep(p) {
			x := sha256.Sum256(b)
			out[p] = hex.EncodeToString(x[:])
		}
	}
	return out
}

// A feed applied to what the one version has gives the other one, for every pair of versions, both ways, with and without a selection.
func TestDF214Feeds(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("lake"))
	r := rand.New(rand.NewPCG(9, 214))
	odd := "dt=2026-01-03/r=eu/ü\n\"<&>//x"
	now := map[string][]byte{"dt=2026-01-01/r=eu/first.parquet": df214File(r, 5, df214Long("n", 1, 2)), odd: []byte("no parquet"), "dt=2026-01-02/r=eu/bad.parquet": []byte("neither")}
	var all []map[string][]byte
	was, series := map[string][]byte{}, ""
	for range 12 {
		df214Set(t, s, "lake", "x/", was, now)
		series = df214Take(t, s, series, "lake", "x/").Series
		all = append(all, now)
		was, now = now, df214Step(r, now)
	}
	kinds := map[string]int{}
	check := func(a, b int, where []string, keep func(string) bool) {
		t.Helper()
		q := DatasetQuery{Series: series, Generation: uint64(b), Since: fmt.Sprint(a), Where: where}
		have := map[string]string{}
		if a == 0 {
			q.Since = "none"
		} else {
			have = df214Sums(all[a-1], keep)
		}
		f, raw, err := df214Changes(t, s, q)
		mustOK(t, err)
		_, raw2, err := df214Changes(t, s, q)
		mustOK(t, err)
		if !bytes.Equal(raw, raw2) {
			t.Fatal("the same feed is another one")
		}
		unchanged := len(have)
		var added, removed DatasetSum
		last := ""
		for _, c := range f.lines {
			if c.Path <= last {
				t.Fatalf("%q after %q", c.Path, last)
			}
			last = c.Path
			kinds[c.Change]++
			old := c.Was
			if c.Change == "removed" {
				old = c.DatasetFile
			}
			if (old != nil) == (c.Change == "added") || c.Change == "replaced" && old.Path != c.Path || c.Change == "replaced" && old.SHA256 == c.SHA256 || c.Change == "renamed" && (old.SHA256 != c.SHA256 || old.Path == c.Path) {
				t.Fatalf("%+v", c)
			}
			if old != nil {
				if have[old.Path] != old.SHA256 {
					t.Fatalf("%q was not %s", old.Path, old.SHA256)
				}
				unchanged--
			}
			if c.Change != "renamed" && old != nil {
				removed.Files, removed.Bytes = removed.Files+1, removed.Bytes+old.Size
			}
			if c.Change == "added" || c.Change == "replaced" {
				added.Files, added.Bytes = added.Files+1, added.Bytes+c.Size
			}
		}
		for _, c := range f.lines { // two may have changed names, so all old ones go first
			if c.Was != nil {
				delete(have, c.Was.Path)
			} else if c.Change == "removed" {
				delete(have, c.Path)
			}
		}
		for _, c := range f.lines {
			if c.Change == "removed" {
				continue
			}
			have[c.Path] = c.SHA256
			b := all[b-1][c.Path]
			if int64(len(b)) != c.Size || c.Partition["dt"] == nil && c.Path != "_SUCCESS" {
				t.Fatalf("%+v", c)
			}
			if pq := strings.HasSuffix(c.Path, ".parquet"); pq != (c.Records != nil || c.Problem != "") || pq && c.Problem == "" && !slices.ContainsFunc(f.head.Schemas, func(x DatasetSchema) bool { return x.ID == c.Schema }) {
				t.Fatalf("%+v", c)
			}
		}
		if want := df214Sums(all[b-1], keep); !maps.Equal(have, want) {
			t.Fatalf("%d to %d: %d files, want %d", a, b, len(have), len(want))
		}
		added.Records, removed.Records = f.end.Added.Records, f.end.Removed.Records
		if !f.end.End || f.end.Unchanged != unchanged || f.end.Added != added || f.end.Removed != removed || f.end.Lines != len(f.lines) {
			t.Fatalf("%d to %d: %+v, counted %+v and %+v, %d unchanged", a, b, f.end, added, removed, unchanged)
		}
	}
	for a := 0; a <= len(all); a++ {
		for b := 1; b <= len(all); b++ {
			check(a, b, nil, nil)
			if a == b {
				if f, _, _ := df214Changes(t, s, DatasetQuery{Series: series, Generation: uint64(b), Since: fmt.Sprint(a)}); len(f.lines) != 0 {
					t.Fatal("a version differs from itself")
				}
			}
		}
	}
	for _, k := range []string{"added", "removed", "replaced", "renamed"} {
		if kinds[k] < 10 {
			t.Fatalf("%d %s", kinds[k], k)
		}
	}
	// One file went, two and an empty one came with its content: one of them is its new name.
	x := maps.Clone(now)
	src := df214File(r, 5, df214Long("n", 1, 2))
	for i := range 3 {
		if x["dt=9/s"] = src; i > 0 {
			delete(x, "dt=9/s")
			x["dt=9/a"], x["dt=9/b"], x["dt=9/e"] = src, src, []byte{}
		}
		if i == 2 {
			delete(x, "dt=9/e")
			x["dt=9/f"] = []byte{} // empty files are nobody's new name
		}
		for k := range df214Keys(t, s, "lake", "x/") {
			mustOK(t, s.DeleteObject("lake", "x/"+k))
		}
		for k, b := range x {
			_, err := s.PutObject("lake", "x/"+k, b, "", nil)
			mustOK(t, err)
		}
		df214Take(t, s, series, "", "")
		all = append(all, maps.Clone(x))
	}
	for b := len(all) - 1; b <= len(all); b++ {
		before := maps.Clone(kinds)
		check(b-1, b, nil, nil)
		if got := [3]int{kinds["renamed"] - before["renamed"], kinds["added"] - before["added"], kinds["removed"] - before["removed"]}; got != map[int][3]int{len(all) - 1: {1, 2, 0}, len(all): {0, 1, 1}}[b] {
			t.Fatalf("version %d: %v", b, got)
		}
	}
	all = all[:len(all)-3]
	// Selections. _SUCCESS has no partition and cannot be decided.
	for i := range all {
		delete(all[i], "_SUCCESS")
	}
	mustOK(t, s.DeleteObject("lake", "x/_SUCCESS"))
	series = ""
	was = map[string][]byte{}
	for k := range df214Keys(t, s, "lake", "x/") {
		mustOK(t, s.DeleteObject("lake", "x/"+k))
	}
	for i := range all {
		df214Set(t, s, "lake", "x/", was, all[i])
		was = all[i]
		series = df214Take(t, s, series, "lake", "x/").Series
	}
	for a := 0; a <= len(all); a++ {
		for b := 1; b <= len(all); b++ {
			check(a, b, []string{"dt=2026-01-01,2026-01-03", "r=eu"}, func(p string) bool {
				return strings.Contains(p, "/r=eu/") && (strings.Contains(p, "dt=2026-01-01") || strings.Contains(p, "dt=2026-01-03"))
			})
			check(a, b, []string{"r=a/b", "dt>=2026-01-02", "dt<2026-01-04"}, func(p string) bool {
				return strings.Contains(p, "/r=a%2Fb/") && p[:13] >= "dt=2026-01-02" && p[:13] < "dt=2026-01-04"
			})
		}
	}
	if _, _, err := df214Changes(t, s, DatasetQuery{Series: series, Since: "1", Where: []string{"zone=1"}}); !errors.Is(err, errVolumeArgument) {
		t.Fatal(err)
	}
}

// The base is exactly the one that is named, or there is no feed.
func TestDF214Base(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("lake"))
	r := rand.New(rand.NewPCG(1, 214))
	was, now, series := map[string][]byte{}, map[string][]byte{"a.parquet": df214File(r, 1, df214Long("n", 1, 2))}, ""
	var caps []*CaptureResult
	for i := range 5 {
		df214Set(t, s, "lake", "x/", was, now)
		c := df214Take(t, s, series, "lake", "x/")
		series, caps = c.Series, append(caps, c)
		was, now = now, maps.Clone(now)
		now[fmt.Sprintf("%d.parquet", i)] = df214File(r, 1, df214Long("n", 1, 2))
	}
	kept, err := s.CaptureTake(CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "kept", Of: series + "@2"}, nil)
	mustOK(t, err)
	_, want, err := df214Changes(t, s, DatasetQuery{Series: series, Since: "2", Commitment: caps[1].Commitment})
	mustOK(t, err)
	if _, _, err := df214Changes(t, s, DatasetQuery{Series: series, Since: "2", Commitment: caps[2].Commitment}); !errors.Is(err, errVolumeConflict) {
		t.Fatal(err)
	}
	_, err = s.CapturePrune(series, 2)
	mustOK(t, err)
	if _, _, err = df214Changes(t, s, DatasetQuery{Series: series, Since: "2"}); !errors.Is(err, errDatasetExpired) || !strings.Contains(err.Error(), "there: 4-5)") {
		t.Fatal(err)
	}
	f, got, err := df214Changes(t, s, DatasetQuery{Series: series, Since: kept.Series + "@1"})
	mustOK(t, err)
	if len(f.lines) != 3 || !bytes.Equal(bytes.SplitN(got, []byte("\n"), 2)[1], bytes.SplitN(want, []byte("\n"), 2)[1]) {
		t.Fatalf("from the capture that was kept: %s", got)
	}
	// The record is there, its snapshot is not.
	mustOK(t, s.deleteSnapshot(caps[3].Members[0].ID))
	if _, _, err = df214Changes(t, s, DatasetQuery{Series: series, Since: "4"}); !errors.Is(err, errDatasetExpired) {
		t.Fatal(err)
	}
	for _, q := range []DatasetQuery{{Series: series, Since: ""}, {Series: series, Since: "0"}, {Series: series, Since: "x@1"}, {Series: series, Since: "none", Commitment: "x"}, {Series: series, Since: "none", Member: "other"},
		{Series: series, Since: "none", Where: []string{"=x"}}, {Series: series, Since: "none", Where: []string{"x"}}} {
		if _, _, err := df214Changes(t, s, q); !errors.Is(err, errVolumeArgument) {
			t.Fatalf("%+v: %v", q, err)
		}
	}
	// Over HTTP: status codes, and a feed that breaks off is no feed.
	srv, _ := newTestServerAndSignerFor(t, s)
	h := httptest.NewServer(srv)
	defer h.Close()
	cfg := syncClientConfig{Endpoint: h.URL, Creds: srv.creds, Region: "us-east-1"}
	var b bytes.Buffer
	_, end, err := datasetFeed(cfg, DatasetQuery{Series: series, Since: kept.Series + "@1"}, &b, nil)
	if err != nil || !bytes.Equal(b.Bytes(), got) || end.Lines != 3 {
		t.Fatalf("%v: %s", err, b.Bytes())
	}
	var refused *peerRefusal
	if _, _, err := datasetFeed(cfg, DatasetQuery{Series: series, Since: "1"}, io.Discard, nil); !errors.As(err, &refused) || refused.status != http.StatusGone || refused.code != "VersionExpired" {
		t.Fatal(err)
	}
	for _, cut := range []int{0, 10, bytes.IndexByte(got, '\n') + 1, len(got) / 2, bytes.LastIndexByte(got[:len(got)-1], '\n') + 1, len(got) - 5} {
		cfg := cfg
		cfg.HTTPClient = &http.Client{Transport: df214Cut{http.DefaultTransport, cut}}
		if _, _, err := datasetFeed(cfg, DatasetQuery{Series: series, Since: kept.Series + "@1"}, io.Discard, nil); err == nil {
			t.Fatalf("a feed cut at %d of %d was taken", cut, len(got))
		}
	}
}

// df214Cut ends the bodies of feeds early.
type df214Cut struct {
	http.RoundTripper
	n int
}

func (c df214Cut) RoundTrip(r *http.Request) (*http.Response, error) {
	x, err := c.RoundTripper.RoundTrip(r)
	if err == nil && r.URL.Path == zeros3DatasetPath {
		b, _ := io.ReadAll(x.Body)
		x.Body.Close()
		x.Body = io.NopCloser(bytes.NewReader(b[:min(c.n, len(b))]))
	}
	return x, err
}

// ---- fetches ------------------------------------------------------------------------------------------

func TestDF214Fetch(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("lake"))
	r := rand.New(rand.NewPCG(2, 214))
	big := bytes.Repeat(df214File(r, 1, df214Long("n", 1, 2)), 70_000)
	a := map[string][]byte{"dt=1/a.parquet": df214File(r, 1, df214Long("n", 1, 2)), "dt=1/big.parquet": big, "dt=2/zero": {}, "dt=2/b.parquet": df214File(r, 1, df214Long("n", 1, 2))}
	put := func(files map[string][]byte) {
		for k, b := range files {
			_, err := s.PutObject("lake", "x/"+k, b, "", nil)
			mustOK(t, err)
		}
	}
	put(a)
	series := df214Take(t, s, "", "lake", "x/").Series
	b := map[string][]byte{"dt=3/c.parquet": df214File(r, 1, df214Long("n", 1, 2)), "dt=1/a.parquet": df214File(r, 3, df214Long("n", 1, 2))}
	put(b)
	df214Take(t, s, series, "lake", "x/")
	srv, _ := newTestServerAndSignerFor(t, s)
	fails := map[string]func(body []byte) []byte{}
	var mu sync.Mutex
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		mu.Lock()
		f := fails[q.URL.Path]
		mu.Unlock()
		if f == nil {
			srv.ServeHTTP(w, q)
			return
		}
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, q)
		out := f(rec.Body.Bytes())
		if out == nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Write(out)
	}))
	defer h.Close()
	cfg := syncClientConfig{Endpoint: h.URL, Creds: srv.creds, Region: "us-east-1"}
	read := func(dir string) map[string][]byte {
		out := map[string][]byte{}
		mustOK(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				rel, _ := filepath.Rel(dir, p)
				out[rel], err = os.ReadFile(p)
			}
			return err
		}))
		return out
	}
	same := func(got, want map[string][]byte) {
		t.Helper()
		feed := got[dsFeedFile]
		delete(got, dsFeedFile)
		if len(feed) == 0 || len(got) != len(want) {
			t.Fatalf("%d files, want %d", len(got), len(want))
		}
		for k, b := range want {
			if x, ok := got["files/"+k]; !ok || !bytes.Equal(x, b) {
				t.Fatalf("%s differs", k)
			}
		}
	}
	dir := t.TempDir()
	res, err := datasetFetch(cfg, DatasetQuery{Series: series, Generation: 1, Since: "none"}, dir+"/one", 3)
	mustOK(t, err)
	same(read(dir+"/one"), a)
	if res.Files != 4 || res.Fetched != res.Bytes {
		t.Fatalf("%+v", res)
	}
	_, err = datasetFetch(cfg, DatasetQuery{Series: series, Since: "1"}, dir+"/two", 3)
	mustOK(t, err)
	same(read(dir+"/two"), b)
	_, err = datasetFetch(cfg, DatasetQuery{Series: series, Since: "1", Where: []string{"dt=3"}}, dir+"/three", 1)
	mustOK(t, err)
	same(read(dir+"/three"), map[string][]byte{"dt=3/c.parquet": b["dt=3/c.parquet"]})
	if _, err := datasetFetch(cfg, DatasetQuery{Series: series, Since: "1"}, dir+"/two", 3); err == nil {
		t.Fatal("over a directory that is there")
	}
	// A connection that breaks, and bytes that are not the content.
	n := 0
	fails[zeros3ViewReadPath] = func(p []byte) []byte {
		mu.Lock()
		defer mu.Unlock()
		if n++; n > 3 {
			return nil
		}
		return p
	}
	if _, err := datasetFetch(cfg, DatasetQuery{Series: series, Generation: 1, Since: "none"}, dir+"/four", 1); err == nil {
		t.Fatal("it ended well")
	}
	if _, err := os.Stat(dir + "/four"); err == nil {
		t.Fatal("half a fetch has its name")
	}
	n = 0
	fails[zeros3ViewReadPath] = func(p []byte) []byte { p = slices.Clone(p); p[len(p)-20]++; return p }
	if _, err := datasetFetch(cfg, DatasetQuery{Series: series, Generation: 1, Since: "none"}, dir+"/four", 1); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatal(err)
	}
	delete(fails, zeros3ViewReadPath)
	stages, _ := filepath.Glob(dir + "/four.fetching-*")
	if len(stages) != 1 {
		t.Fatal(stages)
	}
	mustOK(t, os.WriteFile(stages[0]+"/files/dt=1/a.parquet", []byte("something else"), 0o644))
	res, err = datasetFetch(cfg, DatasetQuery{Series: series, Generation: 1, Since: "none"}, dir+"/four", 1)
	mustOK(t, err)
	same(read(dir+"/four"), a)
	if res.Fetched >= res.Bytes {
		t.Fatalf("nothing was taken over: %+v", res)
	}
	if l := s.Views(nil); len(l) != 0 {
		t.Fatalf("%d views are left", len(l))
	}
	// Keys that are no files.
	for _, k := range []string{"../up", "dt=1/a.parquet/below", "a//b", "/abs"} {
		_, err := s.PutObject("lake", "x/"+k, []byte("1"), "", nil)
		mustOK(t, err)
		df214Take(t, s, series, "lake", "x/")
		if _, err := datasetFetch(cfg, DatasetQuery{Series: series, Since: "none"}, dir+"/five", 1); err == nil {
			t.Fatalf("%q was written", k)
		}
		mustOK(t, s.DeleteObject("lake", "x/"+k))
	}
	if l, _ := filepath.Glob(dir + "/*five*"); len(l) != 0 {
		t.Fatal(l)
	}
}

// ---- what is refused, races, crashes --------------------------------------------------------------------

func TestDF214Refused(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("lake"))
	r := rand.New(rand.NewPCG(3, 214))
	ctx := context.Background()
	n := df214Long("n", 1, 2)
	try := func(files map[string][]byte, partition string) (*DatasetPublished, error) {
		t.Helper()
		for k := range df214Keys(t, s, "lake", "x/") {
			mustOK(t, s.DeleteObject("lake", "x/"+k))
		}
		for k, b := range files {
			_, err := s.PutObject("lake", "x/"+k, b, "", nil)
			mustOK(t, err)
		}
		c := df214Take(t, s, "", "lake", "x/")
		return s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: c.Series, To: "s3://tables/" + c.Series, Partition: partition})
	}
	f := func(cols ...df214Col) []byte { return df214File(r, 7, cols...) }
	id := func(c df214Col, id int64) df214Col { c.id = id; return c }
	for what, x := range map[string]struct {
		files     map[string][]byte
		partition string
		want      string // "": it is made
	}{
		"nothing but nulls":    {map[string][]byte{"a.parquet": f(n, df214Col{name: "t", phys: 1, null: 7})}, "", ""},
		"plain":                {map[string][]byte{"a.parquet": f(n), "sub/dir/b.parquet": f(n)}, "", ""},
		"another file":         {map[string][]byte{"a.parquet": f(n), "a.csv": []byte("1")}, "", "a.csv"},
		"hidden files":         {map[string][]byte{"a.parquet": f(n), "_x/a.csv": []byte("1"), ".a.crc": []byte("1"), "p/": []byte("")}, "", ""},
		"no files":             {map[string][]byte{"_SUCCESS": []byte("1")}, "", "no version"},
		"damaged":              {map[string][]byte{"a.parquet": f(n)[:50]}, "", "not a Parquet file"},
		"partitions differ":    {map[string][]byte{"p=1/a.parquet": f(n), "q=1/a.parquet": f(n)}, "", "partition columns"},
		"partitions lack":      {map[string][]byte{"p=1/a.parquet": f(n), "z.parquet": f(n)}, "", "partition columns"},
		"int partition":        {map[string][]byte{"p=1/a.parquet": f(n), "p=-20/a.parquet": f(n), "p=__HIVE_DEFAULT_PARTITION__/b.parquet": f(n)}, "p:int", ""},
		"int that is none":     {map[string][]byte{"p=1/a.parquet": f(n), "p=01/a.parquet": f(n)}, "p:int", "p=01 is no int"},
		"int too large":        {map[string][]byte{"p=3000000000/a.parquet": f(n)}, "p:int", "is no int"},
		"long":                 {map[string][]byte{"p=3000000000/a.parquet": f(n)}, "p:long", ""},
		"date":                 {map[string][]byte{"p=2026-02-28/a.parquet": f(n)}, "p:date", ""},
		"no date":              {map[string][]byte{"p=2026-02-30/a.parquet": f(n)}, "p:date", "is no date"},
		"unknown column":       {map[string][]byte{"p=1/a.parquet": f(n)}, "q:int", "no directory is called q"},
		"unknown type":         {map[string][]byte{"p=1/a.parquet": f(n)}, "p:float", "COLUMN:TYPE"},
		"column in both":       {map[string][]byte{"n=5/a.parquet": f(df214Long("n", 5, 5)), "n=6/a.parquet": f(df214Long("n", 6, 6))}, "", ""},
		"column contradicts":   {map[string][]byte{"n=5/a.parquet": f(n)}, "", "is not shown by statistics"},
		"column may be null":   {map[string][]byte{"n=5/a.parquet": f(df214Col{name: "n", phys: 2, lo: df214Long("", 5, 5).lo, hi: df214Long("", 5, 5).hi, null: 1})}, "", "is not shown by statistics"},
		"column says nothing":  {map[string][]byte{"n=5/a.parquet": f(df214Col{name: "n", phys: 2, null: -1})}, "", "is not shown by statistics"},
		"text in both":         {map[string][]byte{"s=v/a.parquet": f(df214Str("s", "v", "v"))}, "", ""},
		"text as int":          {map[string][]byte{"s=5/a.parquet": f(df214Str("s", "5", "5"))}, "s:int", "is not shown by statistics"},
		"int becomes long":     {map[string][]byte{"a.parquet": f(df214Int("n", 1, 2)), "b.parquet": f(n)}, "", ""},
		"long and text":        {map[string][]byte{"a.parquet": f(n), "b.parquet": f(df214Str("n", "a", "b"))}, "", "was long and is string"},
		"field IDs":            {map[string][]byte{"a.parquet": f(id(n, 40), id(df214Str("s", "a", "b"), 7))}, "", ""},
		"some field IDs":       {map[string][]byte{"a.parquet": f(id(n, 40), df214Str("s", "a", "b"))}, "", "others have none"},
		"field IDs contradict": {map[string][]byte{"a.parquet": f(id(n, 40)), "b.parquet": f(id(n, 41))}, "", "field ID 41 in the file and 40"},
		"field ID taken":       {map[string][]byte{"a.parquet": f(id(n, 40)), "b.parquet": f(id(df214Str("s", "a", "b"), 40))}, "", "field ID 40 of another"},
	} {
		res, err := try(x.files, x.partition)
		if x.want == "" {
			if err != nil {
				t.Fatalf("%s: %v", what, err)
			}
			tab := df214Load(t, s, "tables", strings.TrimPrefix(res.Location, "s3://tables/")+"/")
			if tab.tags["main"] == nil || (tab.meta["properties"].(map[string]any)["read.parquet.vectorization.enabled"] == "false") != (what == "nothing but nulls") {
				t.Fatal(what)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), x.want) || !errors.Is(err, errVolumeArgument) {
			t.Fatalf("%s: %v", what, err)
		}
	}

	// Places.
	files := map[string][]byte{"a.parquet": f(n)}
	first, err := try(files, "")
	mustOK(t, err)
	series, _, _ := strings.Cut(first.Capture, "@")
	publish := func(to string) error {
		_, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, To: to})
		return err
	}
	for _, to := range []string{"s3://lake/x/table", "s3://lake/x", "s3://lake", "s3://lake/", "s3://lake/a//b", "/tmp/x", "s3://stage-x/t", "s3://work-x/t"} {
		if err := publish(to); !errors.Is(err, errVolumeArgument) {
			t.Fatalf("%s: %v", to, err)
		}
	}
	mustOK(t, publish("s3://lake/xtable")) // beside the dataset
	_, err = s.PutObject("lake", "taken/x", []byte("1"), "", nil)
	mustOK(t, err)
	if err := publish("s3://lake/taken"); !errors.Is(err, errDatasetTable) {
		t.Fatal(err)
	}
	other := df214Take(t, s, "", "lake", "x/")
	if _, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: other.Series, To: first.Location}); !errors.Is(err, errDatasetTable) {
		t.Fatal(err)
	}
	other = df214Take(t, s, other.Series, "", "")
	_, err = s.CapturePrune(other.Series, 1)
	mustOK(t, err)
	if _, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: other.Series, To: first.Location}); !errors.Is(err, errDatasetTable) || !strings.Contains(err.Error(), "has the versions of") {
		t.Fatal(err)
	}
	// Another program's commits, by any sign of them.
	key := strings.TrimPrefix(first.Location, "s3://tables/") + "/metadata/"
	_, err = s.PutObject("lake", "x/b.parquet", f(n), "", nil)
	mustOK(t, err)
	df214Take(t, s, series, "lake", "x/")
	for _, name := range []string{"v2.metadata.json", "00002-aaaa.metadata.json", "x.gz.metadata.json", "v9.metadata.json.gz"} {
		_, err := s.PutObject("tables", key+name, []byte("{}"), "", nil)
		mustOK(t, err)
		if err := publish(first.Location); !errors.Is(err, errDatasetTable) || !strings.Contains(err.Error(), "another program") {
			t.Fatalf("%s: %v", name, err)
		}
		mustOK(t, s.DeleteObject("tables", key+name))
	}
	_, raw, err := s.GetObject("tables", key+"v1.metadata.json")
	mustOK(t, err)
	for _, b := range [][]byte{[]byte("{}"), bytes.Replace(raw, []byte(`"format-version":2`), []byte(`"format-version":2,"next-row-id":3`), 1), raw[:len(raw)-1]} {
		_, err = s.PutObject("tables", key+"v1.metadata.json", b, "", nil)
		mustOK(t, err)
		if err := publish(first.Location); !errors.Is(err, errDatasetTable) {
			t.Fatal(err)
		}
	}
	_, err = s.PutObject("tables", key+"v1.metadata.json", raw, "", nil)
	mustOK(t, err)
	mustOK(t, publish(first.Location))
	if x := df214Load(t, s, "tables", strings.TrimSuffix(key, "metadata/")); len(x.tags["main"]) != 2 {
		t.Fatal(x.tags)
	}
	// Names that are taken by other content.
	mustOK(t, s.CreateBucket("odd"))
	res, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, Generation: 1, To: "s3://odd/t"})
	mustOK(t, err)
	_, b, err := s.GetObject("lake", "x/b.parquet")
	mustOK(t, err)
	sum := sha256.Sum256(b)
	_, err = s.PutObject("odd", "t/data/"+hex.EncodeToString(sum[:])+".parquet", []byte("not that"), "", nil)
	mustOK(t, err)
	if _, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, To: "s3://odd/t"}); !errors.Is(err, errDatasetTable) || !strings.Contains(err.Error(), "other content") {
		t.Fatal(err)
	}
	if y := df214Load(t, s, "odd", "t/"); y.hint != res.Version {
		t.Fatal("a refused publication changed the pointer")
	}
	// A version that no table can have is in the way of the next ones, unless they are taken alone.
	_, err = s.PutObject("lake", "x/c.parquet", f(df214Str("n", "a", "b")), "", nil)
	mustOK(t, err)
	df214Take(t, s, series, "lake", "x/")
	_, err = s.PutObject("lake", "x/c.parquet", f(n), "", nil)
	mustOK(t, err)
	df214Take(t, s, series, "lake", "x/")
	if err := publish(first.Location); !errors.Is(err, errVolumeArgument) || !strings.Contains(err.Error(), "@3: ") {
		t.Fatal(err)
	}
	alone, err := s.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, To: first.Location, Only: true})
	mustOK(t, err)
	if x := df214Load(t, s, "tables", strings.TrimSuffix(key, "metadata/")); len(alone.Snapshots) != 1 || len(x.tags["capture-4"]) != 3 || x.tags["capture-3"] != nil || len(x.tags) != 4 {
		t.Fatalf("%+v, %v", alone, x.tags)
	}
}

// Publications at the same time: one wins each version, none is lost or mixed.
func TestDF214Race(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("lake"))
	r := rand.New(rand.NewPCG(4, 214))
	was, now, series := map[string][]byte{}, map[string][]byte{"p=1/a.parquet": df214File(r, 1, df214Long("n", 1, 2))}, ""
	want := map[string]map[string]int{}
	for i := range 12 {
		df214Set(t, s, "lake", "x/", was, now)
		series = df214Take(t, s, series, "lake", "x/").Series
		want[fmt.Sprintf("capture-%d", i+1)] = df214Want(now)
		was, now = now, maps.Clone(now)
		now[fmt.Sprintf("p=%d/%d.parquet", i%3, i)] = df214File(r, 1, df214Long("n", 1, 2))
		if i%4 == 3 {
			delete(now, "p=1/a.parquet")
		}
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	won, lost, made := 0, 0, map[int]string{}
	for g := range 6 {
		wg.Go(func() {
			for v := 1 + g%3; v <= 12; v += 3 {
				res, err := s.DatasetPublish(context.Background(), DatasetPublish{Version: 1, Series: series, Generation: uint64(v), To: "s3://tables/t"})
				mu.Lock()
				if err == nil {
					if won++; len(res.Snapshots) > 0 {
						if made[res.Version] != "" {
							t.Errorf("version %d was made twice, of %s and of %s", res.Version, made[res.Version], res.Capture)
						}
						made[res.Version] = res.Capture
					}
				} else if lost++; !errors.Is(err, errDatasetTable) && !errors.Is(err, errVolumeConflict) {
					t.Error(err)
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	_, err := s.DatasetPublish(context.Background(), DatasetPublish{Version: 1, Series: series, To: "s3://tables/t"})
	mustOK(t, err)
	x := df214Load(t, s, "tables", "t/")
	delete(x.tags, "main")
	if len(x.tags) != 12 || won == 0 {
		t.Fatalf("%d tags, %d won, %d lost", len(x.tags), won, lost)
	}
	for tag, have := range x.tags {
		if !maps.Equal(have, want[tag]) {
			t.Fatal(tag)
		}
	}
	if all := df214Keys(t, s, "tables", "t/"); !maps.Equal(all, x.closure) {
		t.Fatalf("%d objects, %d are the table's", len(all), len(x.closure))
	}
}

// A store that stops at any point has the table before or after, and the same request brings it on.
func TestDF214Crash(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("lake"))
	r := rand.New(rand.NewPCG(5, 214))
	a := map[string][]byte{"p=1/a.parquet": df214File(r, 1, df214Long("n", 1, 2)), "p=1/b.parquet": df214File(r, 1, df214Long("n", 1, 2))}
	df214Set(t, s, "lake", "x/", nil, a)
	series := df214Take(t, s, "", "lake", "x/").Series
	b := maps.Clone(a)
	delete(b, "p=1/a.parquet")
	b["p=2/c.parquet"] = df214File(r, 1, df214Str("s", "a", "b"))
	points := map[string]int{}
	for v := uint64(1); v <= 2; v++ {
		if v == 2 {
			df214Set(t, s, "lake", "x/", a, b)
			df214Take(t, s, series, "lake", "x/")
		}
		q := DatasetPublish{Version: 1, Series: series, To: "s3://tables/t", Keep: 1}
		var copies []string
		var mu sync.Mutex // metadata files are stored side by side
		testHook = func(p string) {
			mu.Lock()
			defer mu.Unlock()
			if points[fmt.Sprint(v, p)]++; points[fmt.Sprint(v, p)] <= 2 {
				copies = append(copies, df122Copy(t, dir))
			}
		}
		_, err := s.DatasetPublish(context.Background(), q)
		testHook = nil
		mustOK(t, err)
		copies = append(copies, df122Copy(t, dir))
		if len(copies) < 5 {
			t.Fatalf("%d steps", len(copies))
		}
		seen := map[int]bool{}
		for _, c := range copies {
			x, err := OpenStore(c)
			mustOK(t, err)
			n := 0
			if keys, err := x.captureSnapshotEntries("tables", ""); err == nil && len(keys) > 0 {
				tab := df214Load(t, x, "tables", "t/")
				n = tab.hint
				if !maps.Equal(tab.tags["main"], df214Want(map[int]map[string][]byte{1: a, 2: b}[n])) || !maps.Equal(tab.closure, df214Keys(t, x, "tables", "t/")) {
					t.Fatalf("version %d is not whole", n)
				}
			}
			seen[n] = true
			if n != int(v) && n != int(v)-1 {
				t.Fatalf("version %d while %d is published", n, v)
			}
			_, err = x.DatasetPublish(context.Background(), q)
			mustOK(t, err)
			if tab := df214Load(t, x, "tables", "t/"); tab.hint != int(v) || !maps.Equal(tab.closure, df214Keys(t, x, "tables", "t/")) {
				t.Fatalf("version %d after the same request", tab.hint)
			}
			mustOK(t, x.Close())
		}
		if len(seen) != 2 {
			t.Fatalf("only versions %v were seen", seen)
		}
	}
	mustOK(t, s.Close())
}

// ---- types and bounds ---------------------------------------------------------------------------------------

// Files that pyarrow, Polars and DuckDB wrote. types.json has what they are, and their least and greatest values, from pyarrow (code/fixtures.py).
func TestDF214Written(t *testing.T) {
	raw, err := os.ReadFile("testdata/df214/types.json")
	mustOK(t, err)
	var want map[string]struct {
		Records int64             `json:"records"`
		Types   map[string]string `json:"types"`
		Bad     []string          `json:"bad"`
		Bounds  map[string]struct {
			Lo, Hi string // as Iceberg stores them, hexadecimal
		} `json:"bounds"`
	}
	mustOK(t, json.Unmarshal(raw, &want))
	if len(want) < 6 {
		t.Fatal(len(want))
	}
	for name, w := range want {
		b, err := os.ReadFile("testdata/df214/" + name)
		mustOK(t, err)
		p, err := pqDescribe(int64(len(b)), func(off, n int64) ([]byte, error) { return b[off : off+n], nil })
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		types, bad := map[string]string{}, []string{}
		for _, f := range p.root.sub {
			types[f.name] = f.typ.String()
			if newIceColumns().refuses(f) {
				bad = append(bad, f.name)
			}
			if x, ok := w.Bounds[f.name]; ok {
				c := &p.cols[f.typ.leaf]
				lo, hi := c.bound(f.typ.name, false), c.bound(f.typ.name, true)
				if hex.EncodeToString(lo) != x.Lo || hex.EncodeToString(hi) != x.Hi {
					t.Errorf("%s, %s: bounds %x to %x, want %s to %s", name, f.name, lo, hi, x.Lo, x.Hi)
				}
			} else if len(f.typ.sub) == 0 && p.cols[f.typ.leaf].bound(f.typ.name, false) != nil {
				t.Errorf("%s, %s: a bound that nobody expects", name, f.name)
			}
		}
		slices.Sort(bad)
		if p.records != w.Records || !maps.Equal(types, w.Types) || !slices.Equal(bad, w.Bad) {
			t.Errorf("%s: %d records, %v, bad %v; want %+v", name, p.records, types, bad, w)
		}
	}
}

func (c *dsIceColumns) refuses(f dsField) bool {
	_, err := c.add(&dsType{name: "struct", sub: []dsField{f}})
	return err != nil
}

func TestDF214Bounds(t *testing.T) {
	r := rand.New(rand.NewPCG(6, 214))
	pool := []rune{'a', 'b', 'ü', 0x7ff, 0x800, 0xd7ff, 0xe000, 0xffff, 0x10000, 0x10ffff, 0}
	for range 20000 {
		mk := func() string {
			l := make([]rune, r.IntN(20))
			for i := range l {
				l[i] = pool[r.IntN(len(pool))]
			}
			if len(l) > 16 && r.IntN(2) == 0 {
				for i := range 16 {
					l[i] = utf8Max
				}
			}
			return string(l)
		}
		x := mk()
		lo, hi := dsCutString(x, false), dsCutString(x, true)
		if string(lo) > x || hi != nil && string(hi) < x || len([]rune(string(lo))) > 16 || hi == nil && len([]rune(x)) <= 16 {
			t.Fatalf("%q: %q to %q", x, lo, hi)
		}
	}
	for _, n := range []int64{0, 1, -1, 127, 128, -128, -129, 255, 256, 32767, 32768, -32768, -32769, math.MaxInt64, math.MinInt64} {
		b := dsMinimalInt(n)
		got := int64(int8(b[0]))
		for _, c := range b[1:] {
			got = got<<8 | int64(c)
		}
		if got != n || len(b) > 1 && (b[0] == 0 && b[1] < 128 || b[0] == 255 && b[1] > 127) {
			t.Fatalf("%d: %x", n, b)
		}
	}
	// Bounds of several row groups, nulls in one, and of a column that was widened.
	c := &pqStat{typ: &dsType{name: "int", phys: 1}}
	le := func(n int32) []byte { return binary.LittleEndian.AppendUint32(nil, uint32(n)) }
	c.add(&tcFields{{5, tcI64, int64(3)}, {12, tcStruct, &tcFields{{3, tcI64, int64(0)}, {5, tcBinary, le(5)}, {6, tcBinary, le(-7)}}}})
	c.add(&tcFields{{5, tcI64, int64(3)}, {12, tcStruct, &tcFields{{3, tcI64, int64(3)}}}})
	c.add(&tcFields{{5, tcI64, int64(3)}, {12, tcStruct, &tcFields{{3, tcI64, int64(1)}, {5, tcBinary, le(256)}, {6, tcBinary, le(2)}}}})
	if lo, hi := c.bound("long", false), c.bound("long", true); int64(binary.LittleEndian.Uint64(lo)) != -7 || int64(binary.LittleEndian.Uint64(hi)) != 256 || c.nulls != 4 || c.values != 9 {
		t.Fatalf("%x %x", lo, hi)
	}
	c.add(&tcFields{{5, tcI64, int64(3)}})
	if c.bound("int", false) != nil || !c.noNulls {
		t.Fatal("bounds although a row group has none")
	}
	if c := (&pqStat{typ: &dsType{name: "timestamp", phys: 2, scale: 1000}, min: make([]byte, 8), max: binary.LittleEndian.AppendUint64(nil, math.MaxInt64/2)}); c.bound("timestamp", true) != nil {
		t.Fatal("milliseconds overflow")
	}
	if dsRanges([]uint64{1, 2, 3, 5, 7, 8}) != "1-3, 5, 7-8" || dsRanges(nil) != "none" {
		t.Fatal(dsRanges([]uint64{1, 2, 3, 5, 7, 8}))
	}
}

const utf8Max = 0x10ffff

// A column keeps its ID in every later schema, and a schema's file is the engine's own, read back, byte for byte.
func TestDF214Schemas(t *testing.T) {
	c := newIceColumns()
	in := func(fields ...dsField) *dsType { return &dsType{name: "struct", sub: fields} }
	leaf := func(name, typ string) dsField { return dsField{name: name, id: -1, typ: &dsType{name: typ}} }
	list := func(name string, e dsField) dsField {
		e.name = "element"
		return dsField{name: name, id: -1, typ: &dsType{name: "list", sub: []dsField{e}}}
	}
	add := func(x *dsType, want bool) {
		t.Helper()
		if more, err := c.add(x); err != nil || more != want {
			t.Fatalf("%v, %v", more, err)
		}
	}
	add(in(leaf("a", "int"), list("l", dsField{id: -1, typ: in(leaf("x", "float"))})), true)
	add(in(leaf("a", "int")), false)
	add(in(leaf("b", "string"), leaf("a", "long"), list("l", dsField{id: -1, typ: in(leaf("y", "date"), leaf("x", "double"))})), true)
	add(in(leaf("a", "int"), leaf("d", "decimal(5, 2)")), true)
	add(in(leaf("d", "decimal(9, 2)")), true)
	if _, err := c.add(in(leaf("d", "decimal(9, 3)"))); err == nil {
		t.Fatal("another scale")
	}
	raw, err := c.schema(3)
	mustOK(t, err)
	if want := `{"type":"struct","schema-id":3,"fields":[{"id":1,"name":"a","required":false,"type":"long"},{"id":2,"name":"l","required":false,"type":{"type":"list","element-id":3,"element-required":false,"element":` +
		`{"type":"struct","fields":[{"id":4,"name":"x","required":false,"type":"double"},{"id":6,"name":"y","required":false,"type":"date"}]}}},{"id":5,"name":"b","required":false,"type":"string"},{"id":7,"name":"d","required":false,"type":"decimal(9, 2)"}]}`; string(raw) != want {
		t.Fatalf("%s", raw)
	}
	// Columns without a type have an ID and a name, and keep it when they get one.
	add(in(leaf("t", "null"), dsField{name: "n", id: -1, typ: in(leaf("x", "null"))}, dsField{name: "w", id: -1, typ: in(leaf("x", "null"), leaf("y.z", "int"))}, list("e", leaf("", "null"))), true)
	add(in(leaf("t", "null"), leaf("a", "null")), false)
	want := []dsIceMapping{{13, []string{"e"}, nil}, {9, []string{"n"}, nil}, {8, []string{"t"}, nil}}
	names := func(c *dsIceColumns) string { b, _ := json.Marshal(c.mapping(c.root, "")); return string(b) }
	if m := c.mapping(c.root, ""); fmt.Sprint(m[len(m)-3:]) != fmt.Sprint(want) || fmt.Sprint(m[4]) != fmt.Sprint(dsIceMapping{10, []string{"w"}, []dsIceMapping{{12, []string{"y.z"}, nil}, {11, []string{"x"}, nil}}}) {
		t.Fatal(names(c), c.untyped)
	}
	raw, err = c.schema(3)
	mustOK(t, err)
	d := newIceColumns()
	d.root, err = d.parse(raw)
	mustOK(t, err)
	d.unmapped(c.mapping(c.root, ""), "")
	if names(d) != names(c) || d.last != 13 {
		t.Fatal(names(d), names(c))
	}
	for _, c := range []*dsIceColumns{c, d} {
		if more, err := c.add(in(leaf("t", "string"), dsField{name: "n", id: -1, typ: in(leaf("x", "int"))}, list("e", leaf("", "date")))); err != nil || !more || len(c.untyped) != 1 {
			t.Fatal(more, err, c.untyped)
		}
		if k := slices.IndexFunc(c.root.sub, func(f dsField) bool { return f.name == "t" }); c.root.sub[k].id != 8 {
			t.Fatal(names(c))
		}
	}
	if names(d) != names(c) {
		t.Fatal(names(d), names(c))
	}
	raw = nil
	c = newIceColumns()
	add(in(leaf("a", "int")), true)
	raw, err = c.schema(3)
	mustOK(t, err)
	d = newIceColumns()
	d.root, err = d.parse(raw)
	mustOK(t, err)
	again, err := d.schema(3)
	mustOK(t, err)
	if !bytes.Equal(raw, again) || d.last != 1 || len(d.given) != 1 {
		t.Fatalf("%s", again)
	}
}

// ---- the commands' requests ---------------------------------------------------------------------------------

// The way from one server to another: the series is sent, and the same dataset is published there; both tables have the same snapshots but for
// their place. Unknown fields and owners' addresses are refused.
func TestDF214Surfaces(t *testing.T) {
	s, d := newTestStore(t), newTestStore(t)
	mustOK(t, s.CreateBucket("lake"))
	r := rand.New(rand.NewPCG(7, 214))
	was, now, series := map[string][]byte{}, map[string][]byte{"p=1/a.parquet": df214File(r, 9, df214Long("n", 1, 2))}, ""
	for range 4 {
		df214Set(t, s, "lake", "x/", was, now)
		series = df214Take(t, s, series, "lake", "x/").Series
		was, now = now, maps.Clone(now)
		now[fmt.Sprintf("p=%d/z.parquet", len(now))] = df214File(r, 9, df214Long("n", 1, 2))
	}
	for g := uint64(1); g <= 4; g++ {
		df211Send(t, s, d, series, g)
	}
	var tags [2]map[string]map[string]int
	for i, x := range []*Store{s, d} {
		cfg := x.viewClient()
		body, _ := json.Marshal(DatasetPublish{Version: 1, Series: series, To: "s3://t/t", Partition: "p:int"})
		var res DatasetPublished
		mustOK(t, viewSend(cfg, http.MethodPost, zeros3DatasetPath, body, &res))
		if len(res.Snapshots) != 4 || res.Files.Records != 36 || res.Files.Files != 4 {
			t.Fatalf("%+v", res)
		}
		tags[i] = df214Load(t, x, "t", "t/").tags
	}
	if fmt.Sprint(tags[0]) != fmt.Sprint(tags[1]) || len(tags[0]) != 5 {
		t.Fatal("the tables differ")
	}
	_, a, err := s.GetObject("t", "t/metadata/v1.metadata.json")
	mustOK(t, err)
	_, b, err := d.GetObject("t", "t/metadata/v1.metadata.json")
	mustOK(t, err)
	if !bytes.Equal(a, b) {
		t.Fatal("the same captures made different tables")
	}
	cfg := s.viewClient()
	for body, want := range map[string]string{`{"version":1,"series":"` + series + `","to":"s3://t/u","x":1}`: "InvalidArgument", `{"version":2,"series":"` + series + `","to":"s3://t/u"}`: "InvalidArgument",
		`{"version":1,"series":"` + newUUIDv7() + `","to":"s3://t/u"}`: "NoSuchTree", `{"version":1,"series":"` + series + `","generation":9,"to":"s3://t/u"}`: "VersionExpired"} {
		var refused *peerRefusal
		if err := viewSend(cfg, http.MethodPost, zeros3DatasetPath, []byte(body), nil); !errors.As(err, &refused) || refused.code != want {
			t.Fatalf("%s: %v", body, err)
		}
	}
	resp, _, err := cfg.signAndDo(context.Background(), http.MethodGet, zeros3DatasetPath+"?"+url.Values{"series": {series}, "since": {"none"}, "frm": {"1"}}.Encode(), nil, nil)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatal(resp, err)
	}
	if ownerOps["GET "+zeros3DatasetPath] || ownerOps["POST "+zeros3DatasetPath] {
		t.Fatal("owners are not told apart here")
	}
}

// ---- damaged input -----------------------------------------------------------------------------------------

func FuzzDF214Footer(f *testing.F) {
	r := rand.New(rand.NewPCG(8, 214))
	f.Add(df214File(r, 5, df214Long("n", 1, 2), df214Str("s", "a", "b")))
	for _, name := range []string{"arrow.parquet", "duckdb.parquet", "polars.parquet"} {
		if b, err := os.ReadFile("testdata/df214/" + name); err == nil {
			f.Add(b)
		}
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := pqDescribe(int64(len(b)), func(off, n int64) ([]byte, error) { return b[off : off+n], nil })
		if err != nil {
			return
		}
		c := newIceColumns()
		if _, err := c.add(p.root); err != nil {
			return
		}
		x := &dsFile{pq: p}
		x.metrics(c.root)
		raw, err := c.schema(0)
		if err != nil {
			t.Fatal(err)
		}
		d := newIceColumns()
		if d.root, err = d.parse(raw); err != nil {
			t.Fatal(err)
		}
		if again, _ := d.schema(0); !bytes.Equal(raw, again) {
			t.Fatalf("%s\n%s", raw, again)
		}
	})
}

func FuzzDF214Manifest(f *testing.F) {
	parts := []dsIcePart{{"p", "string"}, {"q", "int"}}
	l := []dsIceFile{{1, 5, 1, 1, "s3://a/b", []any{"x", int64(4)}, 5, 6, []byte{0, 0, 0, 0, 0}}, {2, 5, 1, 1, "s3://a/c", []any{nil, nil}, 5, 6, []byte{2, 2, 4, 6, 0, 0, 0, 0, 0}}}
	var b []byte
	for i := range l {
		b = l[i].append(b, parts)
	}
	m := avroFile(dsIceManifestSchema(parts), map[string]string{"a": "b"}, 2, b)
	f.Add(m)
	f.Add(dsIceListFile([]dsIceManifest{{path: "s3://a/m", size: 5, parts: []dsIceSummary{{true, nil, nil}, {false, []byte("a"), []byte("b")}}}}, 1, 0, 1))
	got, err := dsIceReadManifest(m, parts)
	if err != nil || fmt.Sprint(got) != fmt.Sprint(l) {
		f.Fatalf("%v, %v", got, err)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if l, err := dsIceReadManifest(b, parts); err == nil {
			for i := range l {
				l[i].append(nil, parts)
			}
		}
		dsIceReadList(b)
	})
}
