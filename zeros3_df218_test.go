package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// ---- a model of what a corpus holds, sharing nothing with the engine --------------------------------

type df218Sample struct {
	id    string
	key   string
	parts map[string][]byte
	at    string // the least path of its files
	split string
}

func df218ID(parts map[string][]byte) string {
	h := sha256.New()
	h.Write([]byte("zeros3-sample 1\n"))
	for _, n := range slices.Sorted(maps.Keys(parts)) {
		fmt.Fprintf(h, "%s\n%d\n", n, len(parts[n]))
		h.Write(parts[n])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// df218Want lists the samples of a set of files in canonical order, as the format says, by WebDataset's rules.
func df218Want(t testing.TB, files map[string][]byte, prefix string) []df218Sample {
	var out []df218Sample
	groups := map[string]*df218Sample{}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		b := files[p]
		dp := prefix + p
		switch ext := strings.ToLower(path.Ext(p)); {
		case ext == ".tar":
			tr := tar.NewReader(bytes.NewReader(b))
			var cur *df218Sample
			for {
				h, err := tr.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				data, _ := io.ReadAll(tr)
				dir, base := path.Split(h.Name)
				i := strings.IndexByte(base, '.')
				if h.Typeflag != tar.TypeReg || i <= 0 || i == len(base)-1 || strings.Contains(h.Name, "__") {
					continue
				}
				k, e := dir+base[:i], strings.ToLower(base[i+1:])
				if cur == nil || cur.key != k {
					if cur != nil {
						out = append(out, *cur)
					}
					cur = &df218Sample{key: k, parts: map[string][]byte{}, at: dp}
				}
				cur.parts[e] = data
			}
			if cur != nil {
				out = append(out, *cur)
			}
		case ext == ".jsonl":
			n := 0
			for _, line := range strings.SplitAfter(string(b), "\n") {
				n++
				body := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
				if body != "" {
					out = append(out, df218Sample{key: fmt.Sprintf("%s/%d", strings.TrimSuffix(dp, ".jsonl"), n), parts: map[string][]byte{"json": []byte(body)}, at: dp})
				}
			}
		default:
			dir, base := path.Split(dp)
			k, e := dp, "bin"
			if i := strings.IndexByte(base, '.'); i > 0 && i < len(base)-1 {
				k, e = dir+base[:i], strings.ToLower(base[i+1:])
			}
			g := groups[k]
			if g == nil {
				g = &df218Sample{key: k, parts: map[string][]byte{}, at: dp}
				groups[k] = g
				out = append(out, df218Sample{key: "\x00" + k}) // a place holder, filled below
			}
			g.parts[e] = b
			g.at = min(g.at, dp)
		}
	}
	for i := range out {
		if k, ok := strings.CutPrefix(out[i].key, "\x00"); ok {
			out[i] = *groups[k]
		}
		out[i].id = df218ID(out[i].parts)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].at < out[j].at })
	return out
}

func df218Tar(r *rand.Rand, samples int, exts ...string) []byte {
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	for i := range samples {
		k := fmt.Sprintf("s%06d", r.IntN(1000000))
		if r.IntN(10) == 0 {
			k = fmt.Sprintf("dir/s%06d", i)
		}
		for _, e := range exts {
			data := make([]byte, r.IntN(300))
			for j := range data {
				data[j] = byte(r.IntN(4)) // duplicates come by chance
			}
			tw.WriteHeader(&tar.Header{Name: k + "." + e, Mode: 0o644, Size: int64(len(data))})
			tw.Write(data)
		}
		if r.IntN(20) == 0 {
			tw.WriteHeader(&tar.Header{Name: "__meta__", Mode: 0o644, Size: 1})
			tw.Write([]byte{1})
		}
	}
	tw.Close()
	return b.Bytes()
}

func df218Lines(r *rand.Rand, n int) []byte {
	b := bytes.NewBufferString("\n")
	for range n {
		if r.IntN(8) == 0 {
			b.WriteString("\n")
			continue
		}
		fmt.Fprintf(b, `{"t":%d}`+"\n", r.IntN(50))
	}
	return b.Bytes()
}

// df218Step changes some files of a version: shards come, go, are rewritten or renamed, parts of samples of files come and go.
func df218Step(r *rand.Rand, was map[string][]byte) map[string][]byte {
	now := maps.Clone(was)
	keys := slices.Sorted(maps.Keys(now))
	for range 1 + r.IntN(4) {
		switch x := r.IntN(7); {
		case x == 0 || len(keys) == 0:
			now[fmt.Sprintf("shards/%03d.tar", r.IntN(1000))] = df218Tar(r, r.IntN(40), "jpg", "cls")
		case x == 1:
			now[fmt.Sprintf("text/%c/%d.jsonl", 'a'+r.IntN(3), r.IntN(100))] = df218Lines(r, r.IntN(60))
		case x == 2:
			k := fmt.Sprintf("img/%c/%05d", 'a'+r.IntN(3), r.IntN(200))
			for _, e := range []string{"png", "json"}[:1+r.IntN(2)] {
				now[k+"."+e] = []byte(fmt.Sprintf("%s %d", k, r.IntN(3)))
			}
		case x == 3:
			delete(now, keys[r.IntN(len(keys))])
		case x == 4: // renamed
			k := keys[r.IntN(len(keys))]
			if strings.HasSuffix(k, ".tar") {
				now[fmt.Sprintf("shards/%03d.tar", r.IntN(1000))] = now[k]
				delete(now, k)
			}
		case x == 5: // the same bytes again
			k := keys[r.IntN(len(keys))]
			now[k] = slices.Clone(now[k])
		default:
			now["noext/"+fmt.Sprint(r.IntN(20))] = []byte{byte(r.IntN(3))}
		}
	}
	return now
}

func df218Build(t testing.TB, s *Store, q CorpusBuild) *CorpusBuilt {
	t.Helper()
	q.Version = corpusAPI
	res, err := s.CorpusBuild(context.Background(), q)
	if err != nil {
		t.Fatalf("build %+v: %v", q, err)
	}
	return res
}

func df218Index(t testing.TB, s *Store, tree string, gen uint64, plan CorpusPlan, from, count int64) (CorpusIndexHead, []CorpusIndexLine) {
	t.Helper()
	var b bytes.Buffer
	if err := s.CorpusStream(context.Background(), CorpusQuery{Tree: tree, Generation: gen, Plan: plan, From: from, Count: count, Format: "index"}, &b, nil); err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(&b)
	sc.Buffer(nil, 1<<24)
	var h CorpusIndexHead
	var l []CorpusIndexLine
	for first := true; sc.Scan(); first = false {
		if first {
			mustOKTB(t, json.Unmarshal(sc.Bytes(), &h))
			continue
		}
		var x CorpusIndexLine
		mustOKTB(t, json.Unmarshal(sc.Bytes(), &x))
		l = append(l, x)
	}
	return h, l
}

// df218Order is a plan's order, computed from the model.
func df218Order(want []df218Sample, plan CorpusPlan, pages []CorpusPage) []df218Sample {
	key := func(id string) uint64 {
		h := sha256.Sum256([]byte(fmt.Sprintf("zeros3-order 1\x00%s\x00%d\x00%s", plan.Seed, plan.Epoch, id)))
		return binary.BigEndian.Uint64(h[:8])
	}
	var l []df218Sample
	for _, x := range want {
		if plan.Split == "" || x.split == plan.Split {
			l = append(l, x)
		}
	}
	switch plan.Shuffle {
	case "global":
		sort.SliceStable(l, func(i, j int) bool { return key(l[i].id) < key(l[j].id) })
	case "window":
		// pages of the whole sequence, by their first IDs; the model cuts as the format says.
		var out []df218Sample
		type pg struct {
			k   uint64
			at  int
			got []df218Sample
		}
		var ps []pg
		at := 0
		for i, p := range pages {
			var got []df218Sample
			for _, x := range want[at : at+p.Samples] {
				if plan.Split == "" || x.split == plan.Split {
					got = append(got, x)
				}
			}
			at += p.Samples
			ps = append(ps, pg{key("page\x00" + p.FirstID), i, got})
		}
		sort.SliceStable(ps, func(i, j int) bool { return ps[i].k < ps[j].k })
		w := max(plan.Window, 1)
		for i := 0; i < len(ps); i += w {
			var win []df218Sample
			for _, p := range ps[i:min(i+w, len(ps))] {
				win = append(win, p.got...)
			}
			sort.SliceStable(win, func(i, j int) bool { return key(win[i].id) < key(win[j].id) })
			out = append(out, win...)
		}
		l = out
	}
	if plan.World > 1 {
		var mine []df218Sample
		for i := plan.Rank; i < len(l); i += plan.World {
			mine = append(mine, l[i])
		}
		l = mine
	}
	return l
}

func TestDF218Histories(t *testing.T) {
	defer func(a uint64, b int) { cpPageTarget, cpPageMax = a, b }(cpPageTarget, cpPageMax)
	ctx := context.Background()
	for seed := range uint64(6) {
		r := rand.New(rand.NewPCG(seed, 218))
		cpPageTarget, cpPageMax = uint64(2+r.IntN(16)), 3+r.IntN(40)
		s := df163Open(t, t.TempDir())
		mustOK(t, s.CreateBucket("lake"))
		now := map[string][]byte{"shards/000.tar": df218Tar(r, 30, "jpg", "cls", "json")}
		for i := range 40 + r.IntN(30) { // a catalog from 32 objects on
			now[fmt.Sprintf("img/%c/%05d.png", 'a'+i%3, i)] = []byte(fmt.Sprint(i, seed))
		}
		catalogs := 0
		was := map[string][]byte{}
		series, tree := "", newUUIDv7()
		split := &CorpusSplit{By: "hash", Seed: "s", Parts: []CorpusShare{{"train", 8}, {"val", 2}}}
		for v := 1; v <= 10; v++ {
			df218Set(t, s, "lake", "x/", was, now)
			c := df214Take(t, s, series, "lake", "x/")
			series = c.Series
			src := []CorpusSource{{Capture: fmt.Sprintf("%s@%d", c.Series, c.Generation)}}
			q := CorpusBuild{Tree: tree, Sources: src, Create: v == 1}
			if v == 1 {
				q.Split = split
			}
			inc := df218Build(t, s, q)
			fresh := df218Build(t, s, CorpusBuild{Tree: newUUIDv7(), Create: true, Sources: src, Split: split})
			if inc.Root != fresh.Root || inc.Samples != fresh.Samples || inc.Items != fresh.Items {
				t.Fatalf("seed %d version %d: an incremental build is not a fresh one:\n%+v\n%+v", seed, v, inc, fresh)
			}
			if v > 1 && inc.Compared != "catalog" && len(now) >= snapCatMin && len(was) >= snapCatMin {
				t.Fatalf("version %d was compared by %s", v, inc.Compared)
			}
			if inc.Compared == "catalog" {
				catalogs++
			}
			if testing.Verbose() {
				t.Logf("seed %d v %d: %d files, %+v", seed, v, len(now), *inc)
			}
			want := df218Want(t, now, "")
			g, err := s.cpOpen(tree, 0)
			mustOK(t, err)
			for i := range want {
				want[i].split = split.of(&cpRec{id: [32]byte(mustHex(t, want[i].id))}, nil)
			}
			pages := g.head.Pages
			g.close()
			if int64(len(want)) != inc.Samples {
				t.Fatalf("seed %d version %d: %d samples, the model has %d", seed, v, inc.Samples, len(want))
			}
			ver, err := s.CorpusVerify(ctx, tree, 0)
			mustOK(t, err)
			if !ver.OK {
				t.Fatalf("seed %d version %d: %v", seed, v, ver.Problems)
			}
			for _, plan := range []CorpusPlan{{}, {Shuffle: "global", Seed: "a", Epoch: 3}, {Shuffle: "window", Seed: "b", Epoch: 1, Window: 2},
				{Split: "val", Shuffle: "window", Seed: "c", Window: 3, Rank: 1, World: 3}, {Split: "train", Shuffle: "global", Rank: 0, World: 2}} {
				exp := df218Order(want, plan, pages)
				_, got := df218Index(t, s, tree, 0, plan, 0, -1)
				if len(got) != len(exp) {
					t.Fatalf("seed %d version %d plan %+v: %d samples, want %d", seed, v, plan, len(got), len(exp))
				}
				for i := range got {
					if got[i].ID != exp[i].id || got[i].Key != exp[i].key || got[i].Position != int64(i) {
						t.Fatalf("seed %d version %d plan %+v: sample %d is %s %s, want %s %s", seed, v, plan, i, got[i].Key, got[i].ID[:8], exp[i].key, exp[i].id[:8])
					}
				}
				// Resumed anywhere, the rest is the same.
				if len(got) > 2 {
					k := r.IntN(len(got))
					_, rest := df218Index(t, s, tree, 0, plan, int64(k), int64(1+r.IntN(5)))
					for i := range rest {
						if a, b := rest[i], got[k+i]; a.ID != b.ID || a.Key != b.Key || a.Position != b.Position || !slices.Equal(a.Parts, b.Parts) {
							t.Fatalf("resumed at %d: %+v, want %+v", k, rest[i], got[k+i])
						}
					}
				}
			}
			// The tar stream is WebDataset's: members key.part in order, the bytes of the model.
			var b bytes.Buffer
			mustOK(t, s.CorpusStream(ctx, CorpusQuery{Tree: tree, Plan: CorpusPlan{Shuffle: "global", Seed: "t"}, Count: -1}, &b, nil))
			exp := df218Order(want, CorpusPlan{Shuffle: "global", Seed: "t"}, pages)
			tr := tar.NewReader(&b)
			last := ""
			for i := 0; ; {
				h, err := tr.Next()
				if err == io.EOF {
					if last != "" {
						i++
					}
					if i != len(exp) {
						t.Fatalf("the tar has %d samples, want %d", i, len(exp))
					}
					break
				}
				mustOK(t, err)
				data, _ := io.ReadAll(tr)
				k, part, _ := strings.Cut(path.Base(h.Name), ".")
				k = path.Join(path.Dir(h.Name), k)
				if k != last {
					if last != "" {
						i++
					}
					last = k
				}
				if i >= len(exp) || !strings.HasPrefix(k, exp[i].key) || !bytes.Equal(exp[i].parts[part], data) {
					t.Fatalf("member %s is not part %s of sample %d", h.Name, part, i)
				}
			}
			was, now = now, df218Step(r, now)
		}
		if catalogs < 5 {
			t.Fatalf("seed %d: %d builds compared catalogs", seed, catalogs)
		}
	}
}

func mustHex(t testing.TB, x string) []byte {
	b, err := hex.DecodeString(x)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func df218Set(t testing.TB, s *Store, bucket, prefix string, was, now map[string][]byte) {
	t.Helper()
	for k := range was {
		if _, ok := now[k]; !ok {
			mustOKTB(t, s.DeleteObject(bucket, prefix+k))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(now)) {
		if old, ok := was[k]; !ok || len(old) == 0 || len(now[k]) == 0 || &old[0] != &now[k][0] {
			if _, err := s.PutObject(bucket, prefix+k, now[k], "", nil); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// TestDF218Feeds: a feed of two catalogs, made from the rows that differ, is the feed of both lists, byte for byte.
func TestDF218Feeds(t *testing.T) {
	defer func() { dsFeedSlow = false }()
	ctx := context.Background()
	for seed := range uint64(4) {
		r := rand.New(rand.NewPCG(seed, 2181))
		s := df163Open(t, t.TempDir())
		mustOK(t, s.CreateBucket("lake"))
		now := map[string][]byte{}
		for i := range 60 + r.IntN(200) {
			now[fmt.Sprintf("dt=%d/r=%c/%04d.parquet", i%7, 'a'+r.IntN(3), i)] = df214File(r, 5, df214Long("n", 1, 2))
		}
		was := map[string][]byte{}
		series := ""
		var gens []uint64
		fast := 0
		for v := 1; v <= 8; v++ {
			df218Set(t, s, "lake", "x/", was, now)
			c := df214Take(t, s, series, "lake", "x/")
			series = c.Series
			gens = append(gens, c.Generation)
			for _, since := range gens[:len(gens)-1] {
				q := DatasetQuery{Series: series, Generation: c.Generation, Since: fmt.Sprint(since)}
				var a, b bytes.Buffer
				dsFeedSlow = false
				x, err := s.dsFeedFast(ctx, q, nil)
				mustOK(t, err)
				if x != nil {
					fast++
					x.close()
				}
				mustOK(t, s.DatasetChanges(ctx, q, &a, nil))
				dsFeedSlow = true
				mustOK(t, s.DatasetChanges(ctx, q, &b, nil))
				if !bytes.Equal(a.Bytes(), b.Bytes()) {
					t.Fatalf("seed %d: %d since %d: the feeds differ:\n%s\n%s", seed, c.Generation, since, a.Bytes(), b.Bytes())
				}
			}
			was, now = now, maps.Clone(now)
			keys := slices.Sorted(maps.Keys(now))
			for range 1 + r.IntN(6) {
				k := keys[r.IntN(len(keys))]
				switch r.IntN(5) {
				case 0:
					delete(now, k)
				case 1:
					now[k] = df214File(r, 7, df214Long("n", 1, 9))
				case 2: // renamed
					now[strings.Replace(k, ".parquet", "-moved.parquet", 1)] = now[k]
					delete(now, k)
				case 3:
					now[k] = slices.Clone(now[k]) // stored again
				default:
					now[fmt.Sprintf("dt=9/r=z/%d.parquet", r.IntN(1000))] = df214File(r, 3, df214Long("n", 1, 2))
				}
			}
		}
		if fast == 0 {
			t.Fatalf("seed %d: no feed was made from catalogs", seed)
		}
	}
}

// TestDF218Renamed: a selection of a table finds a renamed column in files that have its old name, shows it under its new one, and
// keeps every row group where DuckDB found a row with the condition written in the new names.
func TestDF218Renamed(t *testing.T) {
	files, expect := df213Fixtures(t)
	const a, b, d = "part=old/a-nostats.parquet", "part=old/b-delta.parquet", "part=new/d-duckdb.parquet"
	ctx := context.Background()
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("in"))
	for _, p := range []string{a, b, d} {
		_, err := s.PutObject("in", p, files[p], "", nil)
		mustOK(t, err)
	}
	add := func(p string) TableAdd { return TableAdd{From: ComposeSource{Bucket: "in", Key: p}, Path: "data/" + p} }
	made, err := s.TableChange(ctx, TableChange{Create: true, Add: []TableAdd{add(a), add(d)}, MergeSchema: true, AllowUnmapped: true})
	mustOK(t, err)
	_, err = s.TableChange(ctx, TableChange{Table: made.Table, Evolve: []TableEvolve{{Op: "rename", Path: "trip_distance", To: "miles"}, {Op: "rename", Path: "PULocationID", To: "pickup"}, {Op: "drop", Path: "VendorID"}}})
	mustOK(t, err)
	// A file written later, with the old names: the table's mapping says which fields they are.
	_, err = s.TableChange(ctx, TableChange{Table: made.Table, Add: []TableAdd{add(b)}, MergeSchema: true, AllowUnmapped: true})
	mustOK(t, err)
	pick := func(q TableSelect) (*ViewResult, error) {
		return s.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), Members: []ViewMember{{Name: "t", Kind: "tree", ID: made.Table}}, Select: map[string]TableSelect{"t": q}}, nil)
	}
	word := func(n string) *regexp.Regexp { return regexp.MustCompile(`"?\b` + n + `\b"?`) }
	asked, kept, with := 0, 0, 0
	for _, q := range expect.Conditions {
		w := q.Where
		ok := word("trip_distance").MatchString(w) || word("PULocationID").MatchString(w)
		w = word("trip_distance").ReplaceAllString(w, `"miles"`)
		w = word("PULocationID").ReplaceAllString(w, `"pickup"`)
		for _, c := range []string{"zone", "d", "VendorID", "u64", "u32", "nan", "long", "dec", "dec30", "f", "ms", "ehail_fee", "yes", "fare_amount"} {
			ok = ok && !regexp.MustCompile(`"`+c+`"|(^|[ (])`+c+`[ )]`).MatchString(w)
		}
		if !ok {
			continue
		}
		v, err := pick(TableSelect{Columns: []string{"miles", "pickup"}, Where: w})
		if err != nil {
			t.Fatalf("%s: %v", w, err)
		}
		plan := df213Plan(t, s.viewClient(), v.View, "t")
		if len(plan) != 3 {
			t.Fatalf("%s: %d files of 3", w, len(plan))
		}
		asked++
		for _, p := range []string{a, b, d} {
			f, ok := plan["data/"+p]
			if !ok {
				t.Fatalf("%s: %s is not in the plan: %v", w, p, maps.Keys(plan))
			}
			for _, g := range q.Groups[p] {
				with++
				if !slices.Contains(f.Groups, g) {
					t.Fatalf("%s: row group %d of %s has a row and is left out: %+v", w, g, p, f)
				}
			}
			kept += len(f.Groups)
			if f.State == "rows" || f.State == "empty" {
				m := df213Meta(t, df218ViewFile(t, s, v.View, "t/data/"+p, cmp.Or(f.ShownSize, f.Size)))
				if !slices.Equal(m.names, []string{"pickup", "miles"}) && !slices.Equal(m.names, []string{"miles", "pickup"}) {
					t.Fatalf("%s: %s shows %v", w, p, m.names)
				}
			}
		}
		mustOK(t, s.ViewEnd(v.View, nil))
	}
	if asked < 10 {
		t.Fatalf("only %d conditions", asked)
	}
	t.Logf("%d conditions, %d row groups kept, %d with a row", asked, kept, with)
	// The old names are no columns of the table any more, and the dropped one is not shown.
	for _, q := range []TableSelect{{Where: `trip_distance > 3`}, {Columns: []string{"VendorID"}}} {
		if _, err := pick(q); err == nil || !strings.Contains(err.Error(), "has the column") {
			t.Fatalf("%+v: %v", q, err)
		}
	}
	v, err := pick(TableSelect{Where: `miles > 3`})
	mustOK(t, err)
	f := df213Plan(t, s.viewClient(), v.View, "t")["data/"+a]
	m := df213Meta(t, df218ViewFile(t, s, v.View, "t/data/"+a, cmp.Or(f.ShownSize, f.Size)))
	if slices.Contains(m.names, "VendorID") || slices.Contains(m.names, "trip_distance") || !slices.Contains(m.names, "miles") {
		t.Fatalf("a selection of all columns shows %v", m.names)
	}
}

// df218ViewFile reads a whole file of a view.
func df218ViewFile(t *testing.T, s *Store, view, p string, n int64) []byte {
	t.Helper()
	var out []byte
	mustOK(t, viewReads(s.viewClient(), view, []ViewRead{{Path: p, Length: n}}, func(i int, r ViewReadResult, b []byte) error {
		out = append(out, b...)
		return nil
	}))
	return out
}
