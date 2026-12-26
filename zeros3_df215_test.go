package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// The files in testdata/df215 are exports of tables that pyiceberg 0.11 and Spark 3.5 with Iceberg 1.10 wrote (code/fixtures.py).

const df215Green = "s3://lake/wh/ns/green"

func df215File(name string) string { return filepath.Join("testdata/df215", name+".tar") }

func df215Store(t *testing.T, buckets ...string) *Store {
	t.Helper()
	s := newTestStore(t)
	for _, b := range buckets {
		mustOK(t, s.CreateBucket(b))
	}
	return s
}

func df215Import(s *Store, name, to string) (*IcebergResult, error) {
	return bergImport(rootTransferConfig{Dest: s.viewClient(), Workers: 2}, df215File(name), to)
}

// df215Objects are all objects below a location, by what follows it.
func df215Objects(t *testing.T, s *Store, location string) map[string][]byte {
	t.Helper()
	bucket, prefix, err := bergName(location + "/")
	mustOK(t, err)
	out := map[string][]byte{}
	for _, f := range must2(bergListed(s.viewClient(), bucket, prefix)) {
		_, b, err := s.GetObject(bucket, f.Path[len("s3://"+bucket+"/"):])
		mustOK(t, err)
		out[f.Path[len(location)+1:]] = b
	}
	return out
}

func df215Index(t *testing.T, file string) *IcebergExport {
	t.Helper()
	x, _, done, err := readBergExport(file)
	mustOK(t, err)
	mustOK(t, done())
	return x
}

func df215Healthy(t *testing.T, s *Store, uri string) *IcebergCheck {
	t.Helper()
	c := must2(bergVerify(s.viewClient(), uri, true))
	if len(c.Problems) > 0 {
		t.Fatalf("%s: %v", uri, c.Problems)
	}
	return c
}

// df215Avro is a reader of the container alone, apart from the one that it checks: the decoded blocks.
func df215Avro(t *testing.T, b []byte) []byte {
	t.Helper()
	p := b[4:]
	long := func() int {
		v, n := binary.Varint(p)
		p = p[n:]
		return int(v)
	}
	codec := "null"
	for n := long(); n != 0; n = long() {
		for range n {
			k := long()
			key := string(p[:k])
			p = p[k:]
			v := long()
			if key == "avro.codec" {
				codec = string(p[:v])
			}
			p = p[v:]
		}
	}
	mark := p[:16]
	var out []byte
	for p = p[16:]; len(p) > 0; p = p[16:] {
		long()
		n := long()
		x := p[:n]
		if codec == "deflate" {
			x = must2(io.ReadAll(flate.NewReader(bytes.NewReader(x))))
		}
		out, p = append(out, x...), p[n:]
		if !bytes.Equal(p[:16], mark) {
			t.Fatal("sync marker")
		}
	}
	return out
}

var df215Name = regexp.MustCompile(`s3://[A-Za-z0-9_./=-]+`)

// All objects come back byte for byte, in two steps, and a second time nothing happens.
func TestDF215Exact(t *testing.T) {
	s := df215Store(t, "lake")
	if _, err := df215Import(s, "green2", ""); !errors.Is(err, errBergBase) || !strings.Contains(err.Error(), "has no table") {
		t.Fatal(err)
	}
	if n := len(df215Objects(t, s, df215Green)); n != 0 {
		t.Fatal(n)
	}
	first, second := df215Index(t, df215File("green1")), df215Index(t, df215File("green2"))
	r := must2(df215Import(s, "green1", ""))
	if r.Metadata != first.Metadata || r.Rewritten != 0 || r.Present || r.Files != len(first.Files) {
		t.Fatalf("%+v", r)
	}
	if _, err := df215Import(s, "v2", df215Green); !errors.Is(err, errBergBase) {
		t.Fatal(err)
	}
	r = must2(df215Import(s, "green2", ""))
	if r.Metadata != second.Metadata || r.Snapshots != 3 || r.UUID != first.UUID {
		t.Fatalf("%+v", r)
	}
	have := df215Objects(t, s, df215Green)
	if string(have[bergHint])+".metadata.json" != path.Base(second.Metadata) {
		t.Fatalf("%q", have[bergHint])
	}
	delete(have, bergHint)
	for _, f := range second.Files {
		name, _ := bergBelow(df215Green, f.Path)
		sum := sha256.Sum256(have[name])
		if hex.EncodeToString(sum[:]) != f.SHA256 {
			t.Fatalf("%s is another", name)
		}
		delete(have, name)
	}
	if len(have) != 0 {
		t.Fatalf("more than the table: %v", slices.Collect(maps.Keys(have)))
	}
	if c := df215Healthy(t, s, df215Green); c.State != second.State || c.Footers == 0 || c.Read != c.Bytes {
		t.Fatalf("%+v", c)
	}
	for range 2 {
		if r = must2(df215Import(s, "green2", "")); !r.Present {
			t.Fatalf("%+v", r)
		}
	}
	if _, err := df215Import(s, "green1", ""); !errors.Is(err, errBergBase) { // it went on
		t.Fatal(err)
	}
	// The same table exported here is the same export, but for its time.
	out := t.TempDir() + "/x.tar"
	x := must2(bergExport(s.viewClient(), second.Metadata, out, df215File("green1"), "off"))
	again := df215Index(t, out)
	inBase := func(f IcebergFile) bool { return f.Base }
	if again.State != second.State || again.Base != first.State || x.Carried != len(slices.DeleteFunc(again.Files, inBase)) || x.Carried != 1+len(slices.DeleteFunc(slices.Clone(second.Files), inBase)) { // and the hint
		t.Fatalf("%+v", x)
	}
	if l := must2(listSnapshotsRemote(s.viewClient())); len(l) != 0 {
		t.Fatalf("snapshots left: %+v", l)
	}
	for _, b := range s.ListBuckets() {
		if id := stageOf(b.name); id != "" && must2(s.stageLoad(id)).State != stageCommitted {
			t.Fatalf("a stage is left: %s", b.name)
		}
	}
}

// At another location all names lead there; and back at the first one, the tables' files say what they said, but for the order of JSON.
func TestDF215Elsewhere(t *testing.T) {
	const to = "s3://other/a b/t"
	for _, name := range []string{"green1", "outside", "v2", "v3"} {
		s, back := df215Store(t, "other"), df215Store(t, "lake")
		in := df215Index(t, df215File(name))
		r := must2(df215Import(s, name, to+"/"))
		steps := []string{name}
		if name == "green1" {
			r = must2(df215Import(s, "green2", to))
			in = df215Index(t, df215File("green2"))
			steps = append(steps, "green2")
		}
		if r.Table != to || r.UUID != in.UUID {
			t.Fatalf("%+v", r)
		}
		c := df215Healthy(t, s, to)
		if c.Outside != 0 {
			t.Fatalf("%+v", c)
		}
		objects := df215Objects(t, s, to)
		if len(objects) != r.Files+1+b2i(name == "green1") { // the hint, and the first metadata file
			t.Fatalf("%d objects, %d files", len(objects), r.Files)
		}
		// What was carried, by reference and byte for byte.
		seen := map[string]int{}
		for _, f := range in.Files {
			rest, below := bergBelow(in.Table, f.Path)
			if !below {
				rest = "data/_from/" + strings.TrimPrefix(f.Path, "s3://")
			}
			seen[f.Role]++
			switch b := objects[rest]; {
			case f.Role == roleOld:
			case b == nil:
				t.Fatalf("%s: %s is not there", name, rest)
			case !bergRewritten(f.Role):
				if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != f.SHA256 {
					t.Fatalf("%s: %s is another", name, rest)
				}
			case f.Role == roleList || f.Role == roleManifest:
				if x := df215Avro(t, b); bytes.Contains(x, []byte("s3://lake")) || bytes.Contains(x, []byte("s3://inbox")) || !bytes.Contains(x, []byte(to)) {
					t.Fatalf("%s: %s has old names", name, rest)
				}
			default:
				if bytes.Contains(b, []byte("s3://lake")) || f.Role != rolePositions && !bytes.Contains(b, []byte(to)) {
					t.Fatalf("%s: %s has old names", name, rest)
				}
			}
		}
		if want := map[string]string{"v2": rolePositions, "v3": roleVectors, "outside": roleData, "green1": roleData}[name]; seen[want] == 0 {
			t.Fatalf("%s has no %s", name, want)
		}
		if name == "outside" {
			continue // its files are gathered: the way back is not the same
		}
		out := t.TempDir() + "/x.tar"
		must2(bergExport(s.viewClient(), to, out, "", "off"))
		r = must2(bergImport(rootTransferConfig{Dest: back.viewClient(), Workers: 2}, out, in.Table))
		df215Healthy(t, back, in.Table)
		first := df215Store(t, "lake")
		for _, x := range steps {
			must2(df215Import(first, x, ""))
		}
		was, is := df215Objects(t, first, in.Table), df215Objects(t, back, in.Table)
		for _, f := range in.Files {
			rest, _ := bergBelow(in.Table, f.Path)
			switch f.Role {
			case roleManifest:
				if f.Path == "" || seen[rolePositions]+seen[roleVectors] > 0 && !bytes.Equal(df215Avro(t, was[rest]), df215Avro(t, is[rest])) {
					// A manifest of deletes has lost bounds and has other lengths: names are what is compared.
					a, b := df215Name.FindAllString(string(df215Avro(t, was[rest])), -1), df215Name.FindAllString(string(df215Avro(t, is[rest])), -1)
					slices.Sort(a)
					slices.Sort(b)
					if a, b = slices.Compact(a), slices.Compact(b); !slices.Equal(a, b) {
						t.Fatalf("%s: %s\n%q\n%q", name, rest, a, b)
					}
				} else if !bytes.Equal(df215Avro(t, was[rest]), df215Avro(t, is[rest])) {
					t.Fatalf("%s: %s says something else", name, rest)
				}
			case roleList:
				a, b := df215Name.FindAllString(string(df215Avro(t, was[rest])), -1), df215Name.FindAllString(string(df215Avro(t, is[rest])), -1)
				if len(a) == 0 || !slices.Equal(a, b) {
					t.Fatalf("%s: %s\n%q\n%q", name, rest, a, b)
				}
			case roleMetadata:
				var a, b map[string]any
				mustOK(t, bergJSON(was[rest], &a))
				mustOK(t, bergJSON(is[rest], &b))
				a["metadata-log"] = b["metadata-log"] // of the first place only
				if x, y := string(must2(bergEncode(a))), string(must2(bergEncode(b))); x != y {
					t.Fatalf("%s:\n%s\n%s", name, x, y)
				}
			}
		}
	}
}

// A clone shares content, and nothing else: whatever becomes of one table, the other one stays.
func TestDF215Clone(t *testing.T) {
	s := df215Store(t, "lake")
	cfg := s.viewClient()
	must2(df215Import(s, "green1", ""))
	r := must2(df215Import(s, "green2", ""))
	c := must2(bergClone(cfg, r.Metadata, "s3://lake/copy/", ""))
	if c.UUID == r.UUID || c.Snapshots != 3 || c.Shared == 0 || *c.Current != *r.Current {
		t.Fatalf("%+v", c)
	}
	md := must2(bergShow(cfg, r.Metadata))
	tag := must2(bergClone(cfg, r.Metadata, "s3://lake/tag", "nov"))
	if tag.Snapshots != 1 || *tag.Current != md.Refs["nov"].Snapshot || tag.Files >= c.Files {
		t.Fatalf("%+v", tag)
	}
	if n := len(df215Objects(t, s, "s3://lake/tag")); n != tag.Files+1 { // and the hint
		t.Fatalf("%d objects for %d files", n, tag.Files)
	}
	if x := must2(bergClone(cfg, r.Metadata, "s3://lake/one", fmt.Sprint(*r.Current))); x.Snapshots != 1 || *x.Current != *r.Current {
		t.Fatalf("%+v", x)
	}
	for _, x := range []struct{ uri, to, pick, says string }{
		{r.Metadata, "s3://lake/x", "none", "no branch"}, {r.Metadata, "s3://lake/x", "7", "no snapshot 7"}, {r.Metadata, "s3://lake/tag", "", "not empty"},
		{r.Metadata, df215Green, "", "is there"}, {"s3://lake/x", "s3://lake/y", "", "no metadata file"}, {r.Metadata, "s3://none/x", "", "NoSuchBucket"},
		{r.Metadata, "/x", "", "s3://BUCKET"},
	} {
		if _, err := bergClone(cfg, x.uri, x.to, x.pick); err == nil || !strings.Contains(err.Error(), x.says) {
			t.Fatalf("%+v: %v", x, err)
		}
	}
	for _, f := range must2(bergListed(cfg, "lake", "wh/")) {
		mustOK(t, s.DeleteObject("lake", strings.TrimPrefix(f.Path, "s3://lake/")))
	}
	for _, x := range []string{"s3://lake/copy", "s3://lake/tag", "s3://lake/one"} {
		df215Healthy(t, s, x)
	}
}

// A crash between any two durable steps leaves no table or all of it, and the same command then completes it. What somebody
// puts there meanwhile refuses the commit.
func TestDF215Cut(t *testing.T) {
	defer func() { testHook = nil }()
	base := t.TempDir()
	s := df215Store(t, "lake", "other")
	must2(df215Import(s, "green1", ""))
	must2(df215Import(s, "green1", "s3://other/t"))
	for _, op := range []struct {
		name, at string
		run      func(s *Store) error
	}{
		{"import", "s3://other/t", func(s *Store) error { _, err := df215Import(s, "green2", "s3://other/t"); return err }},
		{"clone", "s3://other/c", func(s *Store) error {
			_, err := bergClone(s.viewClient(), df215Green, "s3://other/c", "")
			return err
		}},
	} {
		before := df215Objects(t, s, op.at)
		var copies []string
		testHook = func(point string) {
			if point == hookIcebergStep || point == hookStageStep || point == hookTransactionPlanned {
				dir := filepath.Join(base, fmt.Sprintf("%s-%d", op.name, len(copies)))
				copyStoreLive(t, s.root, dir)
				copies = append(copies, dir)
			}
		}
		mustOK(t, op.run(s))
		testHook = nil
		after := df215Objects(t, s, op.at)
		if len(copies) < 6 || len(after) <= len(before) {
			t.Fatalf("%s: %d steps", op.name, len(copies))
		}
		done := false
		for i, dir := range copies {
			c := must2(OpenStore(dir))
			if n := len(df215Objects(t, c, op.at)); n != len(before) && n != len(after) || done && n != len(after) {
				t.Fatalf("%s, step %d: %d objects, neither %d nor all", op.name, i, n, len(before))
			} else if n == len(after) {
				done = true
				mustOK(t, c.Close())
				continue
			}
			if i%3 == 0 {
				mustOK(t, op.run(c))
				df215Healthy(t, c, op.at)
				if n := len(df215Objects(t, c, op.at)); n != len(after) {
					t.Fatalf("%s, step %d: %d objects, want %d", op.name, i, n, len(after))
				}
			}
			mustOK(t, c.Close())
		}
	}
	// Another writer, at each step of the client.
	for step := range 3 {
		n, to := 0, fmt.Sprintf("s3://other/w%d", step)
		testHook = func(point string) {
			if point == hookIcebergStep {
				if n == step {
					must2(s.PutObject("other", fmt.Sprintf("w%d/metadata/00009-x.metadata.json", step), []byte("{}"), "", nil))
				}
				n++
			}
		}
		_, err := df215Import(s, "green1", to)
		testHook = nil
		if n <= step {
			break
		}
		if err == nil || len(df215Objects(t, s, to)) != 1 {
			t.Fatalf("step %d: %v", step, err)
		}
	}
	// A commit by another engine: the next increment does not go over it.
	must2(df215Import(s, "green1", "s3://other/z"))
	must2(s.PutObject("other", "z/metadata/00099-x.metadata.json", []byte("{}"), "", nil))
	if _, err := df215Import(s, "green2", "s3://other/z"); err == nil || !strings.Contains(err.Error(), "was changed") {
		t.Fatal(err)
	}
}

// An export that lies or lacks something, and a destination whose base is not what it was, are refused, and nothing appears.
func TestDF215Damaged(t *testing.T) {
	s, work := df215Store(t, "lake"), df215Store(t, "x")
	from := must2(openBundles([]string{df215File("green1")}, false))
	defer closeBundles(from)
	v := must2(from.SnapshotOpenView(must2(from.archiveRoots())[0].ID))
	dir := t.TempDir()
	pack := func(name string, edit func(x *IcebergExport, o map[string][]byte)) error {
		o := map[string][]byte{}
		for _, e := range v.d.Entries {
			o[e.Key] = must2(v.object(e.Key))
		}
		x := &IcebergExport{}
		mustOK(t, json.Unmarshal(o[bergIndexKey], x))
		edit(x, o)
		if o[bergIndexKey] != nil {
			o[bergIndexKey] = must2(json.Marshal(x))
		}
		for _, f := range must2(bergListed(work.viewClient(), "x", "")) {
			mustOK(t, work.DeleteObject("x", strings.TrimPrefix(f.Path, "s3://x/")))
		}
		for k, b := range o {
			must2(work.PutObject("x", k, b, "", nil))
		}
		id := newUUIDv7()
		must2(createSnapshotRemoteID(work.viewClient(), "x", "table", id))
		must2(fetchArchive(work.viewClient(), url.Values{"snapshot": {id}, "compression": {"off"}}, dir+"/"+name))
		for _, to := range []string{"", "s3://lake/moved"} {
			if _, err := bergImport(rootTransferConfig{Dest: s.viewClient(), Workers: 2}, dir+"/"+name, to); err == nil {
				return nil
			} else if errors.Is(err, errBergBase) {
				return fmt.Errorf("refused for its base: %w", err)
			}
		}
		if n := len(must2(bergListed(s.viewClient(), "lake", ""))); n > 0 {
			t.Fatalf("%s: %d objects appeared", name, n)
		}
		return errBerg
	}
	pick := func(x *IcebergExport, role string) *IcebergFile {
		return &x.Files[slices.IndexFunc(x.Files, func(f IcebergFile) bool { return f.Role == role })]
	}
	inner := func(x *IcebergExport, role string) string { return must2(bergInner(x.Table, pick(x, role))) }
	rehash := func(x *IcebergExport) { // the lie is consistent
		m := map[string]*IcebergFile{}
		for i := range x.Files {
			m[x.Files[i].Path] = &x.Files[i]
		}
		x.State = (&bergState{path: x.Metadata, files: m}).digest()
	}
	set := func(x *IcebergExport, o map[string][]byte, role string, b []byte) {
		sum := sha256.Sum256(b)
		f := pick(x, role)
		o[inner(x, role)], f.SHA256, f.Size = b, hex.EncodeToString(sum[:]), int64(len(b))
		rehash(x)
	}
	for name, edit := range map[string]func(x *IcebergExport, o map[string][]byte){
		"no-index":   func(x *IcebergExport, o map[string][]byte) { delete(o, bergIndexKey) },
		"other-data": func(x *IcebergExport, o map[string][]byte) { o[inner(x, roleData)][100] ^= 1 },
		"no-data":    func(x *IcebergExport, o map[string][]byte) { delete(o, inner(x, roleData)) },
		"no-data-said": func(x *IcebergExport, o map[string][]byte) {
			delete(o, inner(x, roleData))
			x.Files = slices.DeleteFunc(x.Files, func(f IcebergFile) bool { return f.Path == pick(x, roleData).Path })
			rehash(x)
		},
		"more": func(x *IcebergExport, o map[string][]byte) { o["table/data/data/more"] = []byte("x") },
		"in-base": func(x *IcebergExport, o map[string][]byte) {
			delete(o, inner(x, roleData))
			pick(x, roleData).Base = true
		},
		"state":   func(x *IcebergExport, o map[string][]byte) { x.State = strings.Repeat("0", 64) },
		"uuid":    func(x *IcebergExport, o map[string][]byte) { x.UUID = newUUIDv7() },
		"version": func(x *IcebergExport, o map[string][]byte) { x.Version = 2 },
		"manifest": func(x *IcebergExport, o map[string][]byte) {
			b := o[inner(x, roleManifest)]
			set(x, o, roleManifest, b[:len(b)-20])
		},
		"list": func(x *IcebergExport, o map[string][]byte) {
			b := slices.Clone(o[inner(x, roleList)])
			b[len(b)-3] ^= 1
			set(x, o, roleList, b)
		},
		"encrypted": func(x *IcebergExport, o map[string][]byte) {
			set(x, o, roleMetadata, bytes.Replace(o[inner(x, roleMetadata)], []byte(`{`), []byte(`{"encryption-keys":[{"key-id":"a"}],`), 1))
		},
		"v4": func(x *IcebergExport, o map[string][]byte) {
			set(x, o, roleMetadata, bytes.Replace(o[inner(x, roleMetadata)], []byte(`"format-version":2`), []byte(`"format-version":4`), 1))
		},
	} {
		if err := pack(name, edit); err == nil {
			t.Errorf("%s was taken", name)
		} else if err != errBerg {
			t.Errorf("%s: %v", name, err)
		}
	}
	// The file itself.
	raw := must2(os.ReadFile(df215File("green1")))
	for i := range 24 {
		b := slices.Clone(raw)
		b[(2*i+1)*len(b)/48] ^= 0x10
		mustOK(t, os.WriteFile(dir+"/flip", b, 0o600))
		r, err := bergImport(rootTransferConfig{Dest: s.viewClient(), Workers: 2}, dir+"/flip", "")
		if n := len(must2(bergListed(s.viewClient(), "lake", ""))); err != nil && n > 0 {
			t.Fatalf("%d objects of %v", n, err)
		} else if err == nil { // the damage was in the text or the padding
			if x := df215Healthy(t, s, df215Green); x.State != r.State {
				t.Fatalf("%+v", x)
			}
			s = df215Store(t, "lake")
		}
	}
	// The base at the destination.
	for _, to := range []string{df215Green, "s3://lake/moved"} {
		s := df215Store(t, "lake")
		must2(df215Import(s, "green1", to))
		_, prefix, _ := bergName(to + "/")
		for name, b := range df215Objects(t, s, to) {
			if name == bergHint || strings.HasSuffix(name, ".json") && to != df215Green && !strings.Contains(name, "metadata") {
				continue
			}
			f := must2(bergAt{cfg: s.viewClient()}.stat(to+"/"+name, true))
			other := slices.Clone(b)
			other[len(b)/2] ^= 1
			must2(s.PutObject("lake", prefix+name, other, "", nil))
			if isBergMetadata(name) {
				if to != df215Green { // the old metadata file is of no use for the next state
					must2(s.PutObject("lake", prefix+name, b, "", map[string]string{bergOrigin: f.origin}))
					continue
				}
			}
			if _, err := df215Import(s, "green2", to); !errors.Is(err, errBergBase) {
				t.Fatalf("%s/%s: %v", to, name, err)
			}
			must2(s.PutObject("lake", prefix+name, b, "", map[string]string{bergOrigin: f.origin}))
		}
		must2(df215Import(s, "green2", to))
		df215Healthy(t, s, to)
	}
}

// verify compares the levels with each other.
func TestDF215Verify(t *testing.T) {
	s := df215Store(t, "lake")
	cfg := s.viewClient()
	r := must2(df215Import(s, "v2", ""))
	df215Healthy(t, s, r.Table)
	st := must2(bergWalk(bergAt{cfg: cfg}, r.Metadata, false))
	put := func(name string, b []byte) { _, k, _ := bergName(name); must2(s.PutObject("lake", k, b, "", nil)) }
	try := func(name, says string, edit func(b []byte) []byte) {
		t.Helper()
		_, k, _ := bergName(name)
		_, b, err := s.GetObject("lake", k)
		mustOK(t, err)
		put(name, edit(slices.Clone(b)))
		c, err := bergVerify(cfg, r.Metadata, false)
		if err == nil {
			err = errors.New(strings.Join(c.Problems, "\n"))
		}
		if !strings.Contains(err.Error(), says) {
			t.Fatalf("%s: %v, not %q", name, err, says)
		}
		put(name, b)
	}
	manifest := ""
	for _, p := range st.names(roleManifest) {
		if st.count[p][roleData][0] > 0 {
			manifest = p
		}
	}
	// Another number of rows, with lengths that agree.
	at := bergAt{cfg: cfg}
	var w bytes.Buffer
	mustOK(t, bergEntries(must2(at.read(manifest)), &w, func(e *bergEntry, f *bergAvroRecord) error {
		f.setLong(103, "record_count", e.records+1)
		return nil
	}))
	was := map[string][]byte{manifest: must2(at.read(manifest))}
	put(manifest, w.Bytes())
	for _, l := range st.names(roleList) {
		was[l] = must2(at.read(l))
		var x bytes.Buffer
		mustOK(t, bergList(was[l], &x, func(m *bergManifest, r *bergAvroRecord) error {
			if m.path == manifest {
				r.setLong(501, "manifest_length", int64(w.Len()))
			}
			return nil
		}))
		put(l, x.Bytes())
	}
	if c := must2(bergVerify(cfg, r.Metadata, false)); !strings.Contains(strings.Join(c.Problems, "\n"), "its manifest says") {
		t.Fatalf("%q", c.Problems)
	}
	for name, b := range was {
		put(name, b)
	}
	df215Healthy(t, s, r.Table)
	try(r.Metadata, "which the table has not", func(b []byte) []byte {
		return bytes.Replace(b, []byte(`"spec-id":0,`), []byte(`"spec-id":9,`), 1)
	})
	try(r.Metadata, "which is not there", func(b []byte) []byte {
		return bytes.Replace(b, []byte(`"refs":{`), []byte(`"refs":{"gone":{"snapshot-id":1,"type":"tag"},`), 1)
	})
	try(r.Metadata, "its manifests have", func(b []byte) []byte {
		return bytes.Replace(b, []byte(`"total-records":"3`), []byte(`"total-records":"4`), 1)
	})
	try(r.Metadata, "which no schema", func(b []byte) []byte {
		return bytes.ReplaceAll(b, []byte(`"id":7,`), []byte(`"id":77,`))
	})
	try(manifest, "damaged", func(b []byte) []byte { return append(b, 0) })
	data := st.names(roleData)[0]
	try(data, "bytes, and the table says", func(b []byte) []byte { return b[1:] })
	try(data, "Parquet", func(b []byte) []byte { b[len(b)-1] ^= 1; return b })
	_, k, _ := bergName(data)
	mustOK(t, s.DeleteObject("lake", k))
	if _, err := bergVerify(cfg, r.Metadata, false); !errors.Is(err, errBergMissing) {
		t.Fatal(err)
	}
}

func TestDF215Clean(t *testing.T) {
	s := df215Store(t, "lake")
	cfg := s.viewClient()
	must2(df215Import(s, "green1", ""))
	r := must2(df215Import(s, "green2", ""))
	n := len(df215Objects(t, s, df215Green))
	for _, k := range []string{"data/lost.parquet", "metadata/lost-m0.avro", "metadata/00001-x.metadata.json"} {
		must2(s.PutObject("lake", "wh/ns/green/"+k, []byte("x"), "", nil))
	}
	must2(s.PutObject("lake", "wh/ns/green2/data/x", []byte("x"), "", nil)) // a neighbour
	if _, err := bergClean(cfg, df215Green, 0, true); err == nil {
		t.Fatal("cleaned without the catalog's word")
	}
	if x := must2(bergClean(cfg, r.Metadata, time.Hour, true)); x.Young != 3 || x.Removed != 0 {
		t.Fatalf("%+v", x)
	}
	if x := must2(bergClean(cfg, r.Metadata, 0, false)); len(x.Unnamed) != 3 || x.Removed != 0 || len(df215Objects(t, s, df215Green)) != n+3 {
		t.Fatalf("%+v", x)
	}
	if x := must2(bergClean(cfg, r.Metadata, 0, true)); x.Removed != 3 || len(df215Objects(t, s, df215Green)) != n {
		t.Fatalf("%+v", x)
	}
	df215Healthy(t, s, r.Metadata)
	if _, _, err := s.GetObject("lake", "wh/ns/green2/data/x"); err != nil {
		t.Fatal(err)
	}
	old := df215Index(t, df215File("green1")).Metadata
	if _, err := bergClean(cfg, old, 0, true); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatal(err)
	}
}

// Which metadata file is the current one.
func TestDF215Newest(t *testing.T) {
	s := df215Store(t, "b")
	cfg := s.viewClient()
	put := func(names ...string) {
		for _, n := range names {
			must2(s.PutObject("b", "t/metadata/"+n, []byte("x"), "", nil))
		}
	}
	want := func(name, says string) {
		t.Helper()
		got, err := bergNewest(cfg, "s3://b/t")
		if name != "" {
			name = "s3://b/t/metadata/" + name
		}
		if got != name || says == "" && err != nil || says != "" && (err == nil || !strings.Contains(err.Error(), says)) {
			t.Fatalf("%q, %v", got, err)
		}
	}
	want("", "")
	put("snap-9.avro", "x.metadata.json", "sub/00099-a.metadata.json")
	want("", "")
	put("00009-a.metadata.json", "00010-b.metadata.json", "v3.metadata.json")
	want("00010-b.metadata.json", "")
	put("v11.gz.metadata.json")
	want("v11.gz.metadata.json", "")
	put("00011-c.metadata.json")
	want("", "only the table's catalog knows")
}

// df215Rows makes position delete files by hand: a dictionary, plain pages or both, in each codec, of data pages of both versions.
func df215Rows(codec int64, v2, dict bool, names []string) (file []byte, pos []byte) {
	text := func(l []string) (b []byte) {
		for _, s := range l {
			b = append(binary.LittleEndian.AppendUint32(b, uint32(len(s))), s...)
		}
		return b
	}
	var dir []string
	page := func(typ int64, enc int64, n int, body []byte) []byte {
		packed := must2(pqPack(codec, body))
		h := &tcFields{{1, tcI32, typ}, {2, tcI32, int64(len(body))}, {3, tcI32, int64(len(packed))}}
		x := &tcFields{{1, tcI32, int64(n)}, {2, tcI32, enc}}
		at := int16(7)
		if typ == 0 {
			*x, at = append(*x, tcField{3, tcI32, int64(3)}, tcField{4, tcI32, int64(3)}), 5
		} else if typ == 3 {
			x, at = &tcFields{{1, tcI32, int64(n)}, {2, tcI32, int64(0)}, {3, tcI32, int64(n)}, {4, tcI32, enc}, {5, tcI32, int64(0)}, {6, tcI32, int64(0)}, {7, tcTrue, true}}, 8
		}
		*h = append(*h, tcField{at, tcStruct, x})
		return append(tcAppendFields(nil, h), packed...)
	}
	data := int64(0)
	if v2 {
		data = 3
	}
	file = []byte("PAR1")
	start, first := int64(len(file)), int64(len(file))
	half := len(names)
	if dict {
		half /= 2
		var picks []byte
		for _, s := range names[:half] {
			i := slices.Index(dir, s)
			if i < 0 {
				i, dir = len(dir), append(dir, s)
			}
			picks = append(picks, 2, byte(i)) // runs of one
		}
		file = append(file, page(2, 0, len(dir), text(dir))...)
		first = int64(len(file))
		file = append(file, page(data, 8, half, append([]byte{8}, picks...))...)
	}
	file = append(file, page(data, 0, len(names)-len(names[:half])*b2i(dict), text(names[half*b2i(dict):]))...)
	end := int64(len(file))
	var nums []byte
	for i := range names {
		nums = binary.LittleEndian.AppendUint64(nums, uint64(i))
	}
	pos = page(data, 0, len(names), nums)
	file = append(file, pos...)
	chunk := func(name string, typ, from, data, to int64, dict bool) *tcFields {
		md := &tcFields{{1, tcI32, typ}, {2, tcListType, &tcList{t: tcI32, items: []any{int64(0)}}}, {3, tcListType, &tcList{t: tcBinary, items: []any{[]byte(name)}}},
			{4, tcI32, codec}, {5, tcI64, int64(len(names))}, {6, tcI64, to - from}, {7, tcI64, to - from}, {9, tcI64, data}}
		if dict {
			*md = append(*md, tcField{11, tcI64, from})
		}
		return &tcFields{{2, tcI64, int64(0)}, {3, tcStruct, md}}
	}
	foot := &tcFields{{1, tcI32, int64(2)}, {2, tcListType, tcListOf([]*tcFields{
		{{4, tcBinary, []byte("schema")}, {5, tcI32, int64(2)}},
		{{1, tcI32, int64(6)}, {3, tcI32, int64(0)}, {4, tcBinary, []byte("file_path")}, {6, tcI32, int64(0)}, {9, tcI32, int64(bergDeletePath)}},
		{{1, tcI32, int64(2)}, {3, tcI32, int64(0)}, {4, tcBinary, []byte("pos")}, {9, tcI32, int64(bergDeletePath - 1)}}})},
		{3, tcI64, int64(len(names))}, {4, tcListType, tcListOf([]*tcFields{{{1, tcListType, tcListOf([]*tcFields{
			chunk("file_path", 6, start, first, end, dict), chunk("pos", 2, end, end, int64(len(file)), false)})}, {2, tcI64, int64(len(file)) - 4}, {3, tcI64, int64(len(names))}}})}}
	js := tcAppendFields(nil, foot)
	file = append(file, js...)
	return append(binary.LittleEndian.AppendUint32(file, uint32(len(js))), "PAR1"...), pos
}

// The names in a position delete file, whatever its pages are like, and nothing else of it.
func TestDF215Positions(t *testing.T) {
	out := os.Getenv("DF215_OUT") // for pyarrow: code/positions.py
	names := []string{"s3://lake/t/data/a", "s3://lake/t/data/a", "s3://lake/t/data/b", "s3://lake/t/data/c", "s3://lake/t/data/c", "s3://lake/t/data/d"}
	for _, codec := range []int64{0, 1, 2, 6} {
		for i := range 4 {
			file, pos := df215Rows(codec, i&1 > 0, i&2 > 0, names)
			m := &bergMove{from: "s3://lake/t", to: "s3://elsewhere/a/long/way/t"}
			got, err := m.positions(file)
			if err != nil {
				t.Fatalf("codec %d, %d: %v", codec, i, err)
			}
			if !bytes.Contains(got, pos) || bytes.Contains(got, []byte("s3://lake")) && codec == 0 {
				t.Fatalf("codec %d, %d: the other column changed", codec, i)
			}
			foot := must2(pqFoot(int64(len(got)), func(off, n int64) ([]byte, error) { return got[off : off+n], nil }))
			groups, _ := tcGet[*tcList](foot, 4)
			chunks, _ := tcGet[*tcList](groups.items[0].(*tcFields), 1)
			for k, want := range []string{"", string(pos)} { // both chunks are where the footer says
				md, _ := tcGet[*tcFields](chunks.items[k].(*tcFields), 3)
				at, _ := tcGet[int64](md, 9)
				n, _ := tcGet[int64](md, 7)
				if h := (&tcReader{b: got[at:]}); k == 0 {
					if typ, _ := tcGet[int64](h.fields(0), 1); typ == 2 || h.err != nil {
						t.Fatalf("codec %d, %d: no data page at %d", codec, i, at)
					}
				} else if string(got[at:at+n]) != want {
					t.Fatalf("codec %d, %d: the other column is not at %d", codec, i, at)
				}
			}
			back := &bergMove{from: m.to, to: m.from}
			var rows []string
			if _, err := pqMapText(got, "file_path", func(s string) (string, error) { return back.move(s), nil }, func(s string) error { rows = append(rows, s); return nil }); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(slices.Compact(rows), slices.Compact(slices.Clone(names))) {
				t.Fatalf("codec %d, %d: %q", codec, i, rows)
			}
			if out != "" {
				mustOK(t, os.WriteFile(fmt.Sprintf("%s/%d-%d.parquet", out, codec, i), got, 0o600))
			}
			mixed, _ := df215Rows(codec, i&1 > 0, i&2 > 0, []string{"s3://lake/a", "s3://lake/a", "s3://lake/t/b", "s3://lake/t/b"}) // the first goes below data/_from
			if _, err := (&bergMove{from: "s3://lake/t", to: "s3://z/t"}).positions(mixed); err == nil || !strings.Contains(err.Error(), "in order") {
				t.Fatalf("out of order: %v", err)
			}
			for at := 0; at < len(file); at += 3 { // no damage panics
				b := slices.Clone(file)
				b[at] ^= 0x55
				m.positions(b)
				m.positions(b[:at])
			}
		}
	}
}

// A manifest by hand: what is replaced, corrected and left out, and that a field nobody here knows stays.
func TestDF215Manifest(t *testing.T) {
	const schema = `{"type":"record","name":"manifest_entry","fields":[{"name":"status","type":"int","field-id":0},{"name":"data_file","field-id":2,"type":{"type":"record","name":"r2","fields":[
		{"name":"content","type":"int","field-id":134},{"name":"file_path","type":"string","field-id":100},{"name":"file_format","type":"string","field-id":101},
		{"name":"new_in_v9","type":["null",{"type":"map","values":"long"}],"field-id":999},{"name":"record_count","type":"long","field-id":103},{"name":"file_size_in_bytes","type":"long","field-id":104},
		{"name":"lower_bounds","field-id":125,"type":["null",{"type":"array","logicalType":"map","items":{"type":"record","name":"k125","fields":[{"name":"key","type":"int","field-id":126},{"name":"value","type":"bytes","field-id":127}]}}]},
		{"name":"split_offsets","field-id":132,"type":["null",{"type":"array","items":"long","element-id":133}]}]}}]}`
	str := func(b []byte, s string) []byte { return append(binary.AppendVarint(b, int64(len(s))), s...) }
	n := func(b []byte, v ...int64) []byte {
		for _, x := range v {
			b = binary.AppendVarint(b, x)
		}
		return b
	}
	entry := func(content int64, file string, size int64, bounds []string, splits []int64) []byte {
		b := str(str(n(nil, 1, content), file), "PARQUET")
		b = append(str(n(b, 1, 1), "k"), n(nil, 7, 0)...) // the map with one key
		b = n(b, 5, size, 1)
		for i := 0; i < len(bounds); i += 2 {
			var k int64
			fmt.Sscan(bounds[i], &k)
			b = str(n(b, 1, k), bounds[i+1]) // blocks of one
		}
		b = n(b, 0)
		if splits == nil {
			return n(b, 0)
		}
		return n(append(n(b, 1, int64(len(splits))), n(nil, splits...)...), 0)
	}
	file := func(rows ...[]byte) []byte {
		b := str(str(str([]byte("Obj\x01\x04"), "avro.schema"), schema), "x")
		b = append(str(b, "y"), 0)
		mark := "0123456789abcdef"
		body := bytes.Join(rows, nil)
		return append(append(n(append(b, mark...), int64(len(rows)), int64(len(body))), body...), mark...)
	}
	path := fmt.Sprint(bergDeletePath)
	in := file(entry(0, "s3://a/t/data/x", 100, []string{"1", "s3://a/t"}, []int64{4}), entry(1, "s3://a/t/data/d", 200, []string{path, "s3://a/t/data/x", "2147483545", "zz"}, []int64{4}),
		entry(1, "s3://q/d2", 300, []string{path, "s3://a/t/data/x"}, []int64{4, 9}))
	m := &bergMove{from: "s3://a/t", to: "s3://b/u", size: func(name string) (int64, bool) { return 222, name == "s3://a/t/data/d" }}
	got := df215Avro(t, must2(m.manifest(in)))
	want := bytes.Join([][]byte{entry(0, "s3://b/u/data/x", 100, []string{"1", "s3://a/t"}, []int64{4}), // a bound of a column is data
		entry(1, "s3://b/u/data/d", 222, []string{"2147483545", "zz"}, nil), entry(1, "s3://b/u/data/_from/q/d2", 300, nil, []int64{4, 9})}, nil)
	if !bytes.Equal(got, want) {
		t.Fatalf("\n%q\n%q", got, want)
	}
}

func FuzzDF215Avro(f *testing.F) {
	from := must2(openBundles([]string{df215File("v2")}, false))
	v := must2(from.SnapshotOpenView(must2(from.archiveRoots())[0].ID))
	for _, e := range v.d.Entries {
		if strings.HasSuffix(e.Key, ".avro") {
			f.Add(must2(v.object(e.Key)))
		}
	}
	closeBundles(from)
	f.Fuzz(func(t *testing.T, b []byte) {
		m := &bergMove{from: "s3://lake/wh/ns/v2", to: "s3://lake/wh/ns/v2", size: func(string) (int64, bool) { return 1, true }}
		for _, fn := range []func([]byte) ([]byte, error){m.list, m.manifest, m.vectors, m.positions} {
			if out, err := fn(b); err == nil {
				if again, err := fn(out); err != nil || !bytes.Equal(out, again) {
					t.Fatalf("written again, it is another: %v", err)
				}
			}
		}
	})
}
