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
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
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
		var prev []df218Sample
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
			// Added and removed are of membership, as the model counts them.
			count := map[string]int{}
			for _, x := range prev {
				count[x.id]++
			}
			var added, removed int64
			for _, x := range want {
				if count[x.id] > 0 {
					count[x.id]--
				} else {
					added++
				}
			}
			for _, n := range count {
				removed += int64(n)
			}
			if inc.SamplesAdded != added || inc.SamplesGone != removed {
				t.Fatalf("seed %d version %d: %d added and %d removed, the model has %d and %d", seed, v, inc.SamplesAdded, inc.SamplesGone, added, removed)
			}
			prev = want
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

// df218Store has a bucket of WebDataset shards, text and files, and a capture of it.
func df218Store(t *testing.T, r *rand.Rand) (*Store, map[string][]byte, *CaptureResult) {
	t.Helper()
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("lake"))
	files := map[string][]byte{"train/000.tar": df218Tar(r, 40, "jpg", "cls"), "train/001.tar": df218Tar(r, 30, "jpg", "cls"), "val/000.tar": df218Tar(r, 20, "jpg", "cls"),
		"text/a.jsonl": df218Lines(r, 50)}
	for i := range 10 {
		files[fmt.Sprintf("img/%02d.png", i)] = []byte{byte(i), 1}
		files[fmt.Sprintf("img/%02d.json", i)] = []byte(fmt.Sprint(i))
	}
	df218Set(t, s, "lake", "x/", nil, files)
	return s, files, df214Take(t, s, "", "lake", "x/")
}

// TestDF218Sources: a tree as source, several named sources, a corpus derived from another by its splits, and lineage.
func TestDF218Sources(t *testing.T) {
	ctx := context.Background()
	r := rand.New(rand.NewPCG(5, 218))
	s, files, c := df218Store(t, r)
	capture := fmt.Sprintf("%s@%d", c.Series, c.Generation)
	// The same files as a tree: generation by generation, compared by versions; equal to the capture's corpus.
	tr, err := s.FileTreeCreate()
	mustOK(t, err)
	var ops []FileTreeOp
	for _, p := range slices.Sorted(maps.Keys(files)) {
		ops = append(ops, FileTreeOp{Op: "mkdir", Path: path.Dir("in/" + p), All: true}, FileTreeOp{Op: "put", Path: "in/" + p, Data: files[p]})
	}
	apply := func(ops []FileTreeOp) uint64 {
		res, err := s.FileTreeApply(tr.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				op := ops[i]
				if err := fn(i+1, &op); err != nil {
					return err
				}
			}
			return nil
		})
		mustOK(t, err)
		return res.Root.Gen
	}
	g1 := apply(ops)
	split := &CorpusSplit{By: "dir"}
	a := df218Build(t, s, CorpusBuild{Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Capture: capture}}, Split: split})
	ct := newUUIDv7()
	b := df218Build(t, s, CorpusBuild{Tree: ct, Create: true, Sources: []CorpusSource{{Tree: tr.Tree, Gen: g1, Prefix: "in"}}, Split: split})
	if a.Root != b.Root || a.Samples != int64(len(df218Want(t, files, ""))) {
		t.Fatalf("a capture and a tree of the same files: %+v %+v", a, b)
	}
	g2 := apply([]FileTreeOp{{Op: "remove", Path: "in/img/03.png"}, {Op: "put", Path: "in/train/002.tar", Data: df218Tar(r, 9, "jpg")}})
	inc := df218Build(t, s, CorpusBuild{Tree: ct, Sources: []CorpusSource{{Tree: tr.Tree, Gen: g2, Prefix: "in"}}})
	delete(files, "img/03.png")
	fresh := df218Build(t, s, CorpusBuild{Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: tr.Tree, Gen: g2, Prefix: "in"}}, Split: split})
	if inc.Root != fresh.Root || inc.Compared != "versions" || inc.ItemsIndexed != 1 || inc.ItemsGone != 1 {
		t.Fatalf("tree generations: %+v %+v", inc, fresh)
	}
	// Two sources under names.
	two := df218Build(t, s, CorpusBuild{Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Name: "web", Capture: capture}, {Name: "own", Tree: tr.Tree, Gen: g2, Prefix: "in/train"}}, Split: split})
	sh, err := s.CorpusShow(two.Tree, 0, true)
	mustOK(t, err)
	if sh.Splits["train"] == 0 || sh.Splits["val"] == 0 || two.Items != a.Items+3 {
		t.Fatalf("two sources: %+v %+v", sh.Splits, two)
	}
	// Derived: the train split of a, by reference; its samples are the same IDs, its data costs no bytes.
	before := df218Disk(t, s)
	d := df218Build(t, s, CorpusBuild{Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Corpus: a.Tree, Splits: []string{"train"}}}, Derivation: map[string]string{"why": "train only"}})
	grown := df218Disk(t, s) - before
	g, err := s.cpOpen(d.Tree, 0)
	mustOK(t, err)
	if len(g.head.Parents) != 1 || g.head.Parents[0].Root != a.Root || g.head.Parents[0].Relation != "derived" || g.head.Derivation["why"] != "train only" {
		t.Fatalf("lineage: %+v", g.head)
	}
	g.close()
	_, ids := df218Index(t, s, d.Tree, 0, CorpusPlan{}, 0, -1)
	_, want := df218Index(t, s, a.Tree, 0, CorpusPlan{Split: "train"}, 0, -1)
	if len(ids) != len(want) || len(ids) == 0 {
		t.Fatalf("derived %d samples, the split has %d", len(ids), len(want))
	}
	for i := range ids {
		if ids[i].ID != want[i].ID {
			t.Fatalf("derived sample %d is %s, not %s", i, ids[i].ID, want[i].ID)
		}
	}
	if grown > 1<<20 {
		t.Fatalf("a derived corpus took %d bytes", grown)
	}
	// A declared parent is checked against its root.
	if _, err := s.CorpusBuild(ctx, CorpusBuild{Version: 1, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Capture: capture}}, Parents: []CorpusRef{{Tree: a.Tree, Generation: 1, Root: b.Root[:10]}}}); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("a parent with another root: %v", err)
	}
	ok := df218Build(t, s, CorpusBuild{Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Capture: capture}}, Parents: []CorpusRef{{Tree: a.Tree, Generation: 1}}})
	g, err = s.cpOpen(ok.Tree, 0)
	mustOK(t, err)
	if len(g.head.Parents) != 1 || g.head.Parents[0].Relation != "declared" || g.head.Parents[0].Root != a.Root {
		t.Fatalf("declared: %+v", g.head.Parents)
	}
	g.close()
	diff, err := s.CorpusDiff(CorpusRef{Tree: a.Tree}, CorpusRef{Tree: d.Tree}, 1000)
	mustOK(t, err)
	if diff.Added != 0 || diff.Removed != a.Samples-d.Samples {
		t.Fatalf("diff: %+v", diff)
	}
}

func df218Disk(t *testing.T, s *Store) (n int64) {
	t.Helper()
	mustOK(t, filepath.Walk(s.root, func(_ string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() {
			n += i.Size()
		}
		return err
	}))
	return n
}

// TestDF218Refused: what a build, a plan or a damaged generation cannot be.
func TestDF218Refused(t *testing.T) {
	ctx := context.Background()
	r := rand.New(rand.NewPCG(6, 218))
	s, _, c := df218Store(t, r)
	capture := fmt.Sprintf("%s@%d", c.Series, c.Generation)
	tree := newUUIDv7()
	for _, q := range []CorpusBuild{
		{Tree: tree, Create: true},
		{Tree: tree, Create: true, Sources: []CorpusSource{{Capture: capture, Tree: tree}}},
		{Tree: tree, Create: true, Sources: []CorpusSource{{Capture: capture}, {Capture: capture}}},
		{Tree: tree, Create: true, Sources: []CorpusSource{{Name: "a", Capture: capture}, {Name: "a", Capture: capture}}},
		{Tree: tree, Create: true, Sources: []CorpusSource{{Capture: capture}}, Split: &CorpusSplit{By: "hash"}},
		{Tree: tree, Create: true, Sources: []CorpusSource{{Capture: capture}}, Split: &CorpusSplit{By: "hash", Parts: []CorpusShare{{"a", 0}}}},
		{Tree: tree, Create: true, Sources: []CorpusSource{{Capture: capture}}, Samples: "rows"},
		{Tree: tree, Create: true, Sources: []CorpusSource{{Capture: c.Series + "@9"}}},
		{Tree: "x", Create: true, Sources: []CorpusSource{{Capture: capture}}},
	} {
		q.Version = 1
		if _, err := s.CorpusBuild(ctx, q); err == nil {
			t.Fatalf("%+v was built", q)
		}
	}
	if gens, _ := s.FileTreeGenerations(tree); len(gens) > 0 {
		t.Fatalf("a refused build made %v", gens)
	}
	plan := df218Build(t, s, CorpusBuild{Tree: tree, Create: true, Sources: []CorpusSource{{Capture: capture}}, DryRun: true})
	if plan.Status != "planned" || s.treeExists(tree) {
		t.Fatalf("a plan made something: %+v", plan)
	}
	x := df218Build(t, s, CorpusBuild{Tree: tree, Create: true, Sources: []CorpusSource{{Capture: capture}}})
	if _, err := s.CorpusBuild(ctx, CorpusBuild{Version: 1, Tree: tree, Expect: x.Generation + 1, Sources: []CorpusSource{{Capture: capture}}}); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("expect: %v", err)
	}
	if again := df218Build(t, s, CorpusBuild{Tree: tree, Sources: []CorpusSource{{Capture: capture}}}); again.Root != x.Root || again.PagesWritten != 0 || again.ItemsIndexed != 0 {
		t.Fatalf("the same build again: %+v", again)
	}
	for _, p := range []CorpusPlan{{Shuffle: "random"}, {Rank: 2, World: 2}, {Window: corpusWindowMax + 1, Shuffle: "window"}} {
		if err := s.CorpusStream(ctx, CorpusQuery{Tree: tree, Plan: p, Count: -1}, io.Discard, nil); err == nil {
			t.Fatalf("plan %+v", p)
		}
	}
	// A tar that has a part twice.
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	for range 2 {
		tw.WriteHeader(&tar.Header{Name: "k.jpg", Mode: 0o644, Size: 1})
		tw.Write([]byte{1})
	}
	tw.Close()
	if _, err := cpIndexTar(&cpItem{Path: "t.tar"}, &b); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Fatalf("a part twice: %v", err)
	}
	// Damage: a page, an item, the head; each is found, and a stream of a sample with other bytes stops.
	g, err := s.cpOpen(tree, 0)
	mustOK(t, err)
	page, item := g.head.Pages[0].path(), corpusData+"x/"
	l, err := g.page(0)
	mustOK(t, err)
	item = corpusData + l[0].parts[0].item.Path
	g.close()
	edit := func(ops ...FileTreeOp) {
		_, err := s.FileTreeApply(tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				if err := fn(i+1, &ops[i]); err != nil {
					return err
				}
			}
			return nil
		})
		mustOK(t, err)
	}
	flip := func(p string) {
		rd, err := s.FileTreeOpenReader(tree, 0)
		mustOK(t, err)
		bb, err := treeReadAll(rd, p, 1<<30)
		rd.Close()
		mustOK(t, err)
		bb[len(bb)/2] ^= 1
		edit(FileTreeOp{Op: "put", Path: p, Data: bb})
	}
	flip(item)
	v, err := s.CorpusVerify(ctx, tree, 0)
	mustOK(t, err)
	if v.OK || len(v.Problems) == 0 {
		t.Fatalf("a flipped item: %+v", v)
	}
	if err := s.CorpusStream(ctx, CorpusQuery{Tree: tree, Count: -1}, io.Discard, nil); err == nil || !strings.Contains(err.Error(), "other bytes") {
		t.Fatalf("a stream of a damaged sample: %v", err)
	}
	flip(page)
	if err := s.CorpusStream(ctx, CorpusQuery{Tree: tree, Count: -1}, io.Discard, nil); err == nil || !strings.Contains(err.Error(), "other bytes") {
		t.Fatalf("a stream of a damaged page: %v", err)
	}
	flip(corpusHead)
	if _, err := s.CorpusShow(tree, 0, false); err == nil {
		t.Fatal("a damaged head was shown")
	}
}

// TestDF218Elsewhere: a generation that went to another store as a bundle is proven and read there alike, and resumes where it was.
func TestDF218Elsewhere(t *testing.T) {
	ctx := context.Background()
	r := rand.New(rand.NewPCG(7, 218))
	s, _, c := df218Store(t, r)
	x := df218Build(t, s, CorpusBuild{Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Capture: fmt.Sprintf("%s@%d", c.Series, c.Generation)}}, Split: &CorpusSplit{By: "hash", Seed: "q", Parts: []CorpusShare{{"a", 1}, {"b", 1}}}})
	var bundle bytes.Buffer
	_, err := s.FileTreeBundleExport(x.Tree, 0, 0, &bundle)
	mustOK(t, err)
	o := df163Open(t, t.TempDir())
	_, err = o.FileTreeBundleImport(bytes.NewReader(bundle.Bytes()), false)
	mustOK(t, err)
	v, err := o.CorpusVerify(ctx, x.Tree, 0)
	mustOK(t, err)
	if !v.OK || v.Root != x.Root {
		t.Fatalf("elsewhere: %+v", v)
	}
	plan := CorpusPlan{Split: "a", Shuffle: "window", Seed: "e", Epoch: 4, Window: 2, Rank: 1, World: 2}
	var here, there bytes.Buffer
	mustOK(t, s.CorpusStream(ctx, CorpusQuery{Tree: x.Tree, Plan: plan, Count: -1, Meta: true}, &here, nil))
	mustOK(t, o.CorpusStream(ctx, CorpusQuery{Tree: x.Tree, Plan: plan, Count: -1, Meta: true}, &there, nil))
	if here.Len() == 0 || !bytes.Equal(here.Bytes(), there.Bytes()) {
		t.Fatalf("the same plan read %d and %d bytes", here.Len(), there.Len())
	}
	// The source can go: the corpus holds its data.
	_, err = s.CaptureDelete(c.Series)
	mustOK(t, err)
	for _, k := range []string{"train/000.tar", "train/001.tar", "val/000.tar"} {
		mustOK(t, s.DeleteObject("lake", "x/"+k))
	}
	mustOK(t, df205Maintain(s))
	v, err = s.CorpusVerify(ctx, x.Tree, 0)
	mustOK(t, err)
	if !v.OK {
		t.Fatalf("without its source: %+v", v)
	}
	// Proof of one sample, by place in a plan, read back as the plan reads it.
	_, l := df218Index(t, s, x.Tree, 0, plan, 0, -1)
	p, err := s.CorpusSample(ctx, x.Tree, 0, "", &plan, 3, true, nil)
	mustOK(t, err)
	if p.Sample.ID != l[3].ID || !strings.Contains(p.PageText, p.Sample.ID) || !strings.Contains(p.HeadText, x.Root) {
		t.Fatalf("proof: %+v", p.Sample)
	}
	q, err := s.CorpusSample(ctx, x.Tree, 0, l[5].ID, nil, 0, false, nil)
	mustOK(t, err)
	if q.Sample.Key != l[5].Key {
		t.Fatalf("by ID: %+v", q.Sample)
	}
}

// FuzzDF218Page: any bytes decode as a page or are refused; a page that decodes encodes to bytes that decode to the same page.
func FuzzDF218Page(f *testing.F) {
	it := &cpItem{Path: "a/b.tar", SHA256: strings.Repeat("ab", 32), Size: 100}
	r := &cpRec{key: `k&<\u0026"`, parts: []cpPart{{"jpg", it, 0, 10}, {"txt", it, 10, 90}}}
	r.id = sha256.Sum256([]byte("x"))
	f.Add(cpEncodePage([]*cpRec{r, r}))
	f.Add([]byte("{\"items\":[]}\n"))
	f.Add([]byte("{\"items\":[{\"path\":\"p\",\"sha256\":\"" + strings.Repeat("0", 64) + "\",\"size\":9223372036854775807}]}\n{\"id\":\"" + strings.Repeat("1", 64) + "\",\"key\":\"k\",\"parts\":[[\"a\",0,9223372036854775807,9223372036854775807]]}\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		recs, err := cpDecodePage(b, map[cpItem]*cpItem{})
		if err != nil {
			return
		}
		for _, r := range recs {
			for _, p := range r.parts {
				if p.off < 0 || p.n < 0 || p.off+p.n > p.item.Size {
					t.Fatalf("part outside its item: %+v", p)
				}
			}
		}
		e := cpEncodePage(recs)
		again, err := cpDecodePage(e, map[cpItem]*cpItem{})
		if err != nil || !bytes.Equal(cpEncodePage(again), e) || len(again) != len(recs) {
			t.Fatalf("a page does not read back: %v\n%q", err, e)
		}
	})
}

// FuzzDF218Tar: any bytes index as a tar or are refused; every part names exactly the bytes of its member, and the sample's ID is of those bytes.
func FuzzDF218Tar(f *testing.F) {
	r := rand.New(rand.NewPCG(1, 2))
	f.Add(df218Tar(r, 3, "jpg"))
	f.Add(df218Tar(r, 1, "png"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		it := &cpItem{Path: "x.tar", Size: int64(len(b))}
		recs, err := cpIndexTar(it, bytes.NewReader(b))
		if err != nil {
			return
		}
		for _, r := range recs {
			var names []string
			var data [][]byte
			for _, p := range r.parts {
				if p.off < 0 || p.n < 0 || p.off+p.n > int64(len(b)) || p.item != it {
					t.Fatalf("part outside the tar: %+v", p)
				}
				names, data = append(names, p.name), append(data, b[p.off:p.off+p.n])
			}
			if !slices.IsSorted(names) || cpSampleID(names, data) != r.id {
				t.Fatalf("sample %q: parts %v do not give its ID", r.key, names)
			}
		}
	})
}

// TestDF218Race: while new captures come in, two builders race for each next generation of one corpus and readers
// verify and stream whatever generation is the head. One builder wins each round, the other is refused as a conflict,
// and every generation a reader sees verifies.
func TestDF218Race(t *testing.T) {
	ctx := context.Background()
	r := rand.New(rand.NewPCG(9, 218))
	s, files, c := df218Store(t, r)
	ct := newUUIDv7()
	df218Build(t, s, CorpusBuild{Tree: ct, Create: true, Sources: []CorpusSource{{Capture: fmt.Sprintf("%s@%d", c.Series, c.Generation)}}})
	stop := make(chan struct{})
	var readers sync.WaitGroup
	var seen atomic.Int64
	for i := range 3 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				v, err := s.CorpusVerify(ctx, ct, 0)
				if err != nil || !v.OK {
					t.Errorf("reader %d: %v %+v", i, err, v)
					return
				}
				var b bytes.Buffer
				if err := s.CorpusStream(ctx, CorpusQuery{Tree: ct, Generation: v.Generation, Plan: CorpusPlan{Shuffle: "global", Seed: "r", World: 1}, Count: -1}, &b, nil); err != nil {
					t.Errorf("reader %d: generation %d: %v", i, v.Generation, err)
					return
				}
				seen.Add(1)
			}
		}()
	}
	wins := 0
	for round := range 6 {
		k := fmt.Sprintf("train/%03d.tar", 2+round)
		files[k] = df218Tar(r, 5+round, "jpg", "cls")
		df218Set(t, s, "lake", "x/", nil, map[string][]byte{k: files[k]})
		cr := df214Take(t, s, c.Series, "lake", "x/")
		var builders sync.WaitGroup
		var ok, refused atomic.Int64
		for range 2 {
			builders.Add(1)
			go func() {
				defer builders.Done()
				_, err := s.CorpusBuild(ctx, CorpusBuild{Version: corpusAPI, Tree: ct, Sources: []CorpusSource{{Capture: fmt.Sprintf("%s@%d", cr.Series, cr.Generation)}}})
				switch {
				case err == nil:
					ok.Add(1)
				case errors.Is(err, errVolumeConflict):
					refused.Add(1)
				default:
					t.Errorf("round %d: %v", round, err)
				}
			}()
		}
		builders.Wait()
		if ok.Load() < 1 || ok.Load()+refused.Load() != 2 {
			t.Fatalf("round %d: %d built, %d refused", round, ok.Load(), refused.Load())
		}
		wins += int(ok.Load())
	}
	close(stop)
	readers.Wait()
	v, err := s.CorpusVerify(ctx, ct, 0)
	mustOK(t, err)
	if want := df218Want(t, files, ""); !v.OK || v.Samples != int64(len(want)) || v.Generation != uint64(1+wins) || seen.Load() == 0 {
		t.Fatalf("head after the races: %+v, want %d samples; %d reads", v, len(want), seen.Load())
	}
	t.Logf("%d generations built in 6 rounds, %d reads by 3 readers", wins, seen.Load())
}

// TestDF218Files: samples of files in many directories. A later build takes the way samples came from the base, and a build
// that makes all anew over a base (fresh) replaces its data before it adds; both count the samples of membership only.
func TestDF218Files(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("lake"))
	files := map[string][]byte{}
	for i := range 300 {
		files[fmt.Sprintf("d%02d/f%05d.bin", i%50, i)] = []byte{byte(i), 9}
		files[fmt.Sprintf("d%02d/f%05d.txt", i%50, i)] = []byte(fmt.Sprint(i))
	}
	df218Set(t, s, "lake", "x/", nil, files)
	c := df214Take(t, s, "", "lake", "x/")
	tree := newUUIDv7()
	df218Build(t, s, CorpusBuild{Tree: tree, Create: true, Samples: "files", Sources: []CorpusSource{{Capture: fmt.Sprintf("%s@%d", c.Series, c.Generation)}}})
	was := maps.Clone(files)
	files["d07/f00007.bin"] = []byte("changed")
	df218Set(t, s, "lake", "x/", was, files)
	c = df214Take(t, s, c.Series, "lake", "x/")
	src := []CorpusSource{{Capture: fmt.Sprintf("%s@%d", c.Series, c.Generation)}}
	inc := df218Build(t, s, CorpusBuild{Tree: tree, Sources: src})
	if inc.Compared == "none" || inc.ItemsIndexed != 1 || inc.SamplesAdded != 1 || inc.SamplesGone != 1 {
		t.Fatalf("a change of one file: %+v", inc)
	}
	again := df218Build(t, s, CorpusBuild{Tree: tree, Sources: src, Fresh: true})
	if again.Root != inc.Root || again.Compared != "none" || again.SamplesAdded != 0 || again.SamplesGone != 0 {
		t.Fatalf("made anew over its base: %+v", again)
	}
	v, err := s.CorpusVerify(context.Background(), tree, 0)
	mustOK(t, err)
	if !v.OK || v.Samples != 300 || v.Items != 600 {
		t.Fatalf("%+v", v)
	}
}
