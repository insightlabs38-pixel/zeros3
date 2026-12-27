package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// df219Corpus writes shards of a corpus into a tree: WebDataset tars, lines of JSON and a plain file, and returns every
// sample's bytes by shard and key, in the order of their shards' names.
type df219Sample struct {
	shard, key string
	b          []byte
}

func df219Tar(t *testing.T, keys []string, rng *rand.Rand) ([]byte, []df219Sample) {
	t.Helper()
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	var out []df219Sample
	for _, k := range keys {
		start := b.Len()
		for _, ext := range []string{"txt", "cls", "npy"} {
			body := make([]byte, 1+rng.IntN(1500))
			for i := range body {
				body[i] = byte(rng.Uint32())
			}
			mustOK(t, w.WriteHeader(&tar.Header{Name: k + "." + ext, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}))
			must2(w.Write(body))
		}
		mustOK(t, w.Flush())
		out = append(out, df219Sample{key: k, b: slices.Clone(b.Bytes()[start:])})
	}
	mustOK(t, w.Close())
	return b.Bytes(), out
}

func df219Lines(n int, tag string) ([]byte, []df219Sample) {
	var b bytes.Buffer
	var out []df219Sample
	for i, at := 0, 0; i < n; i, at = i+1, at+1 {
		line := fmt.Appendf(nil, `{"id": %d, "text": "%s-%d"}`+"\n", i, tag, i)
		out = append(out, df219Sample{key: fmt.Sprint(at), b: line})
		b.Write(line)
		if i%7 == 3 {
			b.WriteString("\n") // empty lines are no samples, but count as lines
			at++
		}
	}
	return b.Bytes(), out
}

func df219Put(t *testing.T, w *FileTree, name string, b []byte) {
	t.Helper()
	mustOK(t, w.MkdirAll(filepath.Dir(name), 0o755))
	df150Put(t, w, name, b)
}

// df219Fixture is an application of a run: a checkpoint, a corpus and arrays, each a tree.
type df219Fixture struct {
	s                    *Store
	host                 string
	state                df162State
	ckpt                 string
	corpus, arrays       *FileTree
	samples              map[string][]df219Sample // by shard
	rng                  *rand.Rand
	tarShards, lineShard int
}

func df219New(t *testing.T, dir string) *df219Fixture {
	t.Helper()
	x := &df219Fixture{s: df163Open(t, dir), host: t.TempDir(), rng: rand.New(rand.NewPCG(219, 1)), samples: map[string][]df219Sample{}}
	x.state = df162Make(x.rng)
	res, err := x.s.CheckpointSave(x.state.layout(t, x.host, 1), "", 0, nil, false, false)
	mustOK(t, err)
	x.ckpt = res.Root.Tree
	x.corpus, x.arrays = df150New(t, x.s), df150New(t, x.s)
	for i := range 3 {
		x.shard(t, i)
	}
	b, l := df219Lines(40, "a")
	df219Put(t, x.corpus, "text/part-0.jsonl", b)
	x.samples["text/part-0.jsonl"] = l
	df219Put(t, x.corpus, "extra/readme.md", []byte("a file is one sample\n"))
	x.samples["extra/readme.md"] = []df219Sample{{key: "", b: []byte("a file is one sample\n")}}
	df150Commit(t, x.corpus)
	// a Zarr v3 array of 2 x 3 chunks, and a v2 array inside the same hierarchy
	df219Put(t, x.arrays, "grid/zarr.json", []byte(`{"zarr_format":3,"node_type":"group"}`))
	df219Put(t, x.arrays, "grid/temp/zarr.json", []byte(`{"zarr_format":3,"node_type":"array","shape":[4,6],"data_type":"float32",
"chunk_grid":{"name":"regular","configuration":{"chunk_shape":[2,2]}},"chunk_key_encoding":{"name":"default"},"fill_value":0,"codecs":[{"name":"bytes","configuration":{"endian":"little"}}]}`))
	for r := range 2 {
		for c := range 3 {
			df219Put(t, x.arrays, fmt.Sprintf("grid/temp/c/%d/%d", r, c), x.bytes(16))
		}
	}
	df219Put(t, x.arrays, "old/.zarray", []byte(`{"zarr_format":2,"shape":[8],"chunks":[4],"dtype":"<i4","compressor":null,"fill_value":0,"order":"C","filters":null}`))
	df219Put(t, x.arrays, "old/0", x.bytes(16))
	df219Put(t, x.arrays, "old/1", x.bytes(16))
	df150Commit(t, x.arrays)
	t.Cleanup(func() { x.corpus.Close(); x.arrays.Close() })
	return x
}

func (x *df219Fixture) bytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(x.rng.Uint32())
	}
	return b
}

func (x *df219Fixture) shard(t *testing.T, i int) {
	t.Helper()
	var keys []string
	for k := range 5 + i {
		keys = append(keys, fmt.Sprintf("s%02d/%05d", i, k))
	}
	b, l := df219Tar(t, keys, x.rng)
	name := fmt.Sprintf("shards/shard-%04d.tar", i)
	for j := range l {
		l[j].shard = name
	}
	df219Put(t, x.corpus, name, b)
	x.samples[name] = l
}

func (x *df219Fixture) members() []CaptureMember {
	return []CaptureMember{{Name: "ckpt", Kind: "tree", ID: x.ckpt}, {Name: "data", Kind: "tree", ID: x.corpus.id}, {Name: "grid", Kind: "tree", ID: x.arrays.id}}
}

func df219Seed(n int64) *int64 { return &n }

func (x *df219Fixture) take(t *testing.T, series, parent string) *ExperimentResult {
	t.Helper()
	req := CaptureRequest{Version: 1, Series: series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{Parent: parent}}
	if series == "" {
		req.Series, req.New, req.Name, req.Members = newUUIDv7(), true, "run", x.members()
		req.Experiment.Roles = []ExperimentRole{{Member: "ckpt", Role: "checkpoint"}, {Member: "data", Role: "corpus", Seed: df219Seed(7)}, {Member: "grid", Role: "array"}}
	}
	must2(x.s.CaptureTake(req, nil))
	r, err := x.s.ExperimentAt(req.Series, 0)
	mustOK(t, err)
	return r
}

func df219Part(t *testing.T, r *ExperimentResult, member string) *ExperimentPart {
	t.Helper()
	i := slices.IndexFunc(r.Parts, func(p ExperimentPart) bool { return p.Member == member })
	if i < 0 {
		t.Fatalf("no part %s", member)
	}
	return &r.Parts[i]
}

// The sequence of an epoch, read sample by sample, is what was written, in the order the seed gives; the tensors are those of the state.
func df219Sequence(t *testing.T, x *df219Fixture, r *ExperimentResult, epoch uint64) []string {
	t.Helper()
	p := df219Part(t, r, "data")
	b, err := x.s.expList(&r.ExperimentRecord, "data", ".samples")
	mustOK(t, err)
	l, err := expParseSamples(b)
	mustOK(t, err)
	rd := must2(x.s.FileTreeOpenReader(p.Tree, p.Generation))
	defer rd.Close()
	sel := expSelect(l, p.Corpus.Seed, epoch, 0, -1)
	var keys []string
	var got bytes.Buffer
	mustOK(t, expRead(sel, func(shard string, off, n int64) ([]byte, error) {
		h, err := rd.Open(shard)
		if err != nil {
			return nil, err
		}
		b := make([]byte, n)
		_, err = h.ReadAt(b, off)
		return b, err
	}, &got))
	at := 0
	for _, s := range sel {
		i := slices.IndexFunc(x.samples[s.Shard], func(w df219Sample) bool { return w.key == s.Key })
		if i < 0 || !bytes.Equal(x.samples[s.Shard][i].b, got.Bytes()[at:at+int(s.Length)]) {
			t.Fatalf("sample %d (%s %q) is not what was written", s.Position, s.Shard, s.Key)
		}
		at += int(s.Length)
		keys = append(keys, s.Shard+"|"+s.Key)
	}
	return keys
}

func TestDF219Capsule(t *testing.T) {
	x := df219New(t, t.TempDir())
	s := x.s
	a := x.take(t, "", "")
	ck, data, grid := df219Part(t, a, "ckpt"), df219Part(t, a, "data"), df219Part(t, a, "grid")
	if len(ck.Checkpoint.Tensors) != len(x.state) || len(ck.Checkpoint.Files) != 3 {
		t.Fatalf("checkpoint: %+v", ck.Checkpoint)
	}
	for _, tn := range ck.Checkpoint.Tensors {
		i := slices.IndexFunc(x.state, func(w *df162Tensor) bool { return w.name == tn.Name })
		if i < 0 || fmt.Sprintf("%x", sha256.Sum256(x.state[i].data)) != tn.SHA256 || tn.Bytes != int64(len(x.state[i].data)) {
			t.Fatalf("tensor %s: %+v", tn.Name, tn)
		}
	}
	want := 5 + 6 + 7 + 40 + 1
	if data.Corpus.Samples != int64(want) || data.Corpus.Shards != 5 {
		t.Fatalf("corpus: %+v", data.Corpus)
	}
	if len(grid.Arrays) != 2 || grid.Arrays[0].ChunkFiles != 6 || grid.Arrays[1].ChunkFiles != 2 || grid.Arrays[0].Format != "zarr3" || !slices.Equal(grid.Arrays[0].Chunks, []int64{2, 2}) {
		t.Fatalf("arrays: %+v", grid.Arrays)
	}
	// elements in C order, as DF217's arrays decode them, from the chunks the fixture wrote
	rd := must2(s.FileTreeOpenReader(grid.Tree, grid.Generation))
	var elems []byte
	for r := range 4 {
		for c := range 6 {
			h := must2(rd.Open(fmt.Sprintf("grid/temp/c/%d/%d", r/2, c/2)))
			b := make([]byte, 4)
			must2(h.ReadAt(b, int64((r%2*2+c%2)*4)))
			elems = append(elems, b...)
		}
	}
	rd.Close()
	if grid.Arrays[0].Elements != fmt.Sprintf("%x", sha256.Sum256(elems)) || grid.Arrays[1].Elements != "" {
		t.Fatalf("elements: %+v", grid.Arrays)
	}
	e0, e1 := df219Sequence(t, x, a, 0), df219Sequence(t, x, a, 1)
	if len(e0) != want || slices.Equal(e0, e1) {
		t.Fatal("epochs 0 and 1 have the same order")
	}
	if !slices.Equal(e0, df219Sequence(t, x, a, 0)) {
		t.Fatal("epoch 0 twice in another order")
	}
	show := must2(s.ExperimentShow(a.Series, 1, true))
	for _, v := range show.Available {
		if !v.Ready || v.Data != "verified" {
			t.Fatalf("%+v", v)
		}
	}

	// The next state: the checkpoint in another layout of ranks, one shard more and one less, a line changed.
	res, err := s.CheckpointSave(x.state.layout(t, x.host, 5), x.ckpt, 0, nil, false, false)
	mustOK(t, err)
	x.shard(t, 3)
	mustOK(t, x.corpus.Remove("shards/shard-0001.tar"))
	delete(x.samples, "shards/shard-0001.tar")
	b, l := df219Lines(40, "b")
	df219Put(t, x.corpus, "text/part-0.jsonl", b)
	x.samples["text/part-0.jsonl"] = l
	df150Commit(t, x.corpus)
	b2 := x.take(t, a.Series, "")
	if df219Part(t, b2, "ckpt").Generation != res.Root.Gen || len(b2.Roles) != 3 {
		t.Fatalf("%+v", b2.ExperimentRecord)
	}
	df219Sequence(t, x, b2, 0)
	d := must2(s.ExperimentCompare(&a.ExperimentRecord, &b2.ExperimentRecord))
	byName := map[string]ExpMemberDiff{}
	for _, m := range d.Members {
		byName[m.Member] = m
	}
	if m := byName["ckpt"]; m.Status != "layout" || m.Kept != len(x.state) || m.Changed+m.Added+m.Removed != 0 {
		t.Fatalf("checkpoint: %+v", m)
	}
	// 40 lines changed text, shard 1 (6 samples) went, shard 3 (8) came
	if m := byName["data"]; m.Status != "changed" || m.Removed != 46 || m.Added != 48 || m.Kept != 5+7+1 {
		t.Fatalf("corpus: %+v", m)
	}
	if m := byName["grid"]; m.Status != "same" {
		t.Fatalf("arrays: %+v", m)
	}

	// A temporary derived index lost: the capsule needs none.
	os.RemoveAll(filepath.Join(s.root, "plan-cache"))
	if show := must2(s.ExperimentShow(a.Series, 2, true)); slices.ContainsFunc(show.Available, func(v ExpAvailable) bool { return !v.Ready }) {
		t.Fatalf("%+v", show.Available)
	}

	// Refused: an incomplete group, a member without a role's content, roles of other kinds.
	bad := t.TempDir()
	mustOK(t, os.CopyFS(bad, os.DirFS(x.state.layout(t, x.host, 1))))
	mustOK(t, os.Remove(filepath.Join(bad, "model-00002-of-00003.safetensors")))
	part, err := s.CheckpointSave(bad, "", 0, nil, true, false)
	mustOK(t, err)
	vol := df179Volume(t, s, 1<<20)
	for i, roles := range [][]ExperimentRole{{{Member: "c", Role: "checkpoint"}}, {{Member: "g", Role: "checkpoint"}}, {{Member: "c", Role: "array"}}, {{Member: "v", Role: "data"}}, {{Member: "g", Role: "model"}}, {}} {
		req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Name: "bad", Operation: newUUIDv7(),
			Members:    []CaptureMember{{Name: "c", Kind: "tree", ID: part.Root.Tree}, {Name: "g", Kind: "tree", ID: x.corpus.id}, {Name: "v", Kind: "volume", ID: vol}},
			Experiment: &ExperimentRequest{Roles: roles}}
		if _, err := s.CaptureTake(req, nil); err == nil {
			t.Fatalf("case %d was taken", i)
		}
		if _, err := s.CaptureAt(req.Series, 0, false); !errors.Is(err, errNoSuchFileTree) {
			t.Fatalf("case %d left %v", i, err)
		}
	}
}

// Nothing a capsule names goes, by retention or by number, nor its parent; when it goes, they can.
func TestDF219Kept(t *testing.T) {
	x := df219New(t, t.TempDir())
	s := x.s
	a := x.take(t, "", "")
	for range 3 {
		df150Put(t, x.corpus, "extra/readme.md", x.bytes(100))
		df150Commit(t, x.corpus)
		x.take(t, a.Series, "")
	}
	// a second run tuned from the first capsule
	tuned := x.take(t, "", a.Series+"@1")
	if tuned.Parent != a.Series+"@1" {
		t.Fatal(tuned.Parent)
	}
	cg := df219Part(t, a, "data").Generation
	for i, del := range []func() error{
		func() error { return s.FileTreeDeleteGeneration(x.corpus.id, cg) },
		func() error { return s.FileTreeDelete(x.ckpt) },
		func() error { return s.FileTreeDeleteGeneration(a.Series, 1) },
		func() error { _, err := s.CaptureDelete(a.Series); return err },
	} {
		if err := del(); !errors.Is(err, errVolumeBusy) {
			t.Fatalf("deletion %d: %v", i, err)
		}
	}
	must2(s.FileTreeRetain(x.corpus.id, 1))
	must2(s.FileTreeRetain(x.ckpt, 1))
	must2(s.FileTreeRetain(a.Series, 1)) // retention of the series itself passes over the parent
	if g := must2(s.FileTreeGenerations(a.Series)); !slices.Equal(g, []uint64{1, 4}) {
		t.Fatalf("series: %d", g)
	}
	for _, c := range []string{a.Series + "@1", a.Series + "@4", tuned.Series + "@1"} {
		cs, cg, _ := captureArg(c)
		if v := must2(s.ExperimentShow(cs, cg, true)); slices.ContainsFunc(v.Available, func(a ExpAvailable) bool { return !a.Ready }) {
			t.Fatalf("capsule %s after retention: %+v", c, v.Available)
		}
	}
	if p := must2(s.CapturePrune(a.Series, 1)); p.Kept != 1 || p.Captures != 0 {
		t.Fatalf("prune: %+v", p)
	}
	if h := must2(s.ExperimentShow(a.Series, 1, false)); !slices.Equal(h.Holds, []string{volKeyOf(tuned.Series, 1)}) {
		t.Fatalf("held by %v", h.Holds)
	}
	must2(s.maintainOnline(context.Background(), MaintOptions{GC: true}))
	mustOK(t, s.Close())
	s = df163Open(t, filepath.Dir(s.root+"/x"))
	x.s = s
	for _, g := range []uint64{1, 4} {
		if v := must2(s.ExperimentShow(a.Series, g, true)); slices.ContainsFunc(v.Available, func(a ExpAvailable) bool { return !a.Ready }) {
			t.Fatalf("capsule %d: %+v", g, v.Available)
		}
	}
	// The tuned run goes; then the first capsule is pruned, and what only it kept can go.
	must2(s.CaptureDelete(tuned.Series))
	if p := must2(s.CapturePrune(a.Series, 1)); p.Captures != 1 || p.Kept != 0 {
		t.Fatalf("prune: %+v", p)
	}
	must2(s.FileTreeRetain(x.corpus.id, 1))
	if slices.Contains(must2(s.FileTreeGenerations(x.corpus.id)), cg) {
		t.Fatalf("generation %d of the corpus stays", cg)
	}
	if g := must2(s.FileTreeGenerations(a.Series)); !slices.Equal(g, []uint64{4}) {
		t.Fatalf("series: %d", g)
	}
}

// A capsule leaves as one archive; a store that has only that restores files that are proven by both identities.
func TestDF219Restore(t *testing.T) {
	x := df219New(t, t.TempDir())
	s := x.s
	a := x.take(t, "", "")
	ar := filepath.Join(t.TempDir(), "run.tar")
	var roots []archiveRoot
	for i := range a.Capture.Members {
		roots = append(roots, a.Capture.Members[i].root())
	}
	roots = append(roots, archiveRoot{Kind: "tree", ID: a.Series, Generation: 1})
	mustOK(t, s.Close())
	must2(createArchive(s.root, nil, nil, false, roots, nil, ar, archiveCodecs["gzip"]))
	other, done, err := captureOpen("", []string{ar}, false)
	mustOK(t, err)
	defer done()
	out := filepath.Join(t.TempDir(), "run")
	r, err := other.ExperimentRestore(a.Series, 1, out, false)
	mustOK(t, err)
	if !r.Recovered || len(r.Parts) != 3 {
		t.Fatalf("%+v", r)
	}
	if e := must2(other.ExperimentShow(a.Series, 1, true)); slices.ContainsFunc(e.Available, func(v ExpAvailable) bool { return !v.Ready }) {
		t.Fatalf("%+v", e.Available)
	}
	b := must2(os.ReadFile(filepath.Join(out, experimentFile)))
	var rec ExperimentRecord
	mustOK(t, json.Unmarshal(b, &rec))
	if parts, all := ExperimentCheckDir(&rec, out); !all || len(parts) != 3 {
		t.Fatalf("%+v", parts)
	}
	// Another layout of the same tensors: the files differ, what they mean does not. A flipped byte, a lost file: not recovered.
	ck := filepath.Join(out, "ckpt")
	mustOK(t, os.RemoveAll(ck))
	mustOK(t, os.CopyFS(ck, os.DirFS(x.state.layout(t, x.host, 7))))
	parts, all := ExperimentCheckDir(&rec, out)
	if all || parts[0].Data != "differs" || !strings.Contains(parts[0].Problem, "mean is the same") || !parts[1].Ready {
		t.Fatalf("%+v", parts)
	}
	f := filepath.Join(out, "data", "shards", "shard-0002.tar")
	b = must2(os.ReadFile(f))
	b[700] ^= 1
	mustOK(t, os.WriteFile(f, b, 0o644))
	mustOK(t, os.Remove(filepath.Join(out, "grid", "old", "1")))
	if parts, all := ExperimentCheckDir(&rec, out); all || parts[1].Ready || parts[1].Problem == "" || parts[2].Ready {
		t.Fatalf("%+v", parts)
	}
}

// A capture of a capsule's series taken without roles keeps them; one whose experiment.json is of another generation is none.
func TestDF219Record(t *testing.T) {
	x := df219New(t, t.TempDir())
	a := x.take(t, "", "")
	c := must2(x.s.CaptureTake(CaptureRequest{Version: 1, Series: a.Series, Operation: newUUIDv7()}, nil))
	if e := must2(x.s.ExperimentAt(a.Series, c.Generation)); len(e.Parts) != 3 || e.Generation != 2 {
		t.Fatalf("%+v", e)
	}
	rd := must2(x.s.FileTreeOpenReader(a.Series, 2))
	defer rd.Close()
	rec := c.CaptureRecord
	rec.Generation = 3 // as if an older build had taken capture 3 and left experiment.json of 2
	if e, err := expRecordOf(rd, &rec); e != nil || err != nil {
		t.Fatalf("%v %v", e, err)
	}
	rec.Generation = 2
	rec.Members = slices.Clone(rec.Members)
	rec.Members[0].Commitment = strings.Repeat("0", 64)
	if _, err := expRecordOf(rd, &rec); err == nil {
		t.Fatal("a part that is not the capture's member")
	}
	for _, o := range []struct {
		n    int64
		seed *int64
	}{{1, df219Seed(1)}, {2, nil}, {1000, df219Seed(-5)}} {
		p := expOrder(o.n, o.seed, 3)
		q := slices.Clone(p)
		slices.Sort(q)
		for i := range q {
			if q[i] != int64(i) {
				t.Fatalf("not a permutation: %v", p)
			}
		}
	}
}

// Whatever a shard holds, its samples lie inside it, one after the other, and their digests are those of their ranges.
func FuzzDF219Shards(f *testing.F) {
	b, _ := df219Tar(&testing.T{}, []string{"a/1", "a/1", "b.x/2"}, rand.New(rand.NewPCG(1, 2)))
	l, _ := df219Lines(5, "f")
	f.Add(b, true)
	f.Add(l, false)
	f.Add([]byte("x\n\n{\"a\":1}"), false)
	f.Fuzz(func(t *testing.T, b []byte, tarred bool) {
		name := map[bool]string{true: "s.tar", false: "s.jsonl"}[tarred]
		out, err := expShardSamples(name, bytes.NewReader(b), int64(len(b)))
		if err != nil {
			return
		}
		end := int64(0)
		for _, x := range out {
			if x.off < end || x.len <= 0 || x.off+x.len > int64(len(b)) || sha256.Sum256(b[x.off:x.off+x.len]) != x.sum {
				t.Fatalf("%+v of %d bytes after %d", x, len(b), end)
			}
			end = x.off + x.len
		}
		l, err := expParseSamples([]byte(strings.Join(func() (o []string) {
			for _, x := range out {
				o = append(o, x.line())
			}
			return
		}(), "")))
		if err != nil || len(l) != len(out) {
			t.Fatal(err)
		}
	})
}

// Generations are deleted and retained beside capsules that are taken: every capsule stays complete.
func TestDF219Race(t *testing.T) {
	x := df219New(t, t.TempDir())
	s := x.s
	a := x.take(t, "", "")
	stop := make(chan struct{})
	done := make(chan int)
	go func() {
		n := 0
		for {
			select {
			case <-stop:
				done <- n
				return
			default:
			}
			gens, err := s.FileTreeGenerations(x.corpus.id)
			if err == nil && len(gens) > 1 {
				if s.FileTreeDeleteGeneration(x.corpus.id, gens[x.rng.IntN(len(gens)-1)]) == nil {
					n++
				}
			}
			s.FileTreeRetain(x.ckpt, 1)
		}
	}()
	var series []uint64
	for i := range 12 {
		df150Put(t, x.corpus, "extra/readme.md", fmt.Appendf(nil, "round %d\n", i))
		df150Commit(t, x.corpus)
		df150Put(t, x.corpus, "extra/readme.md", fmt.Appendf(nil, "round %d, again\n", i))
		df150Commit(t, x.corpus)
		series = append(series, x.take(t, a.Series, "").Generation)
	}
	close(stop)
	if n := <-done; n == 0 {
		t.Log("nothing was deleted beside the capsules")
	}
	for _, g := range append([]uint64{1}, series...) {
		if v := must2(s.ExperimentShow(a.Series, g, true)); slices.ContainsFunc(v.Available, func(a ExpAvailable) bool { return !a.Ready }) {
			t.Fatalf("capsule %d: %+v", g, v.Available)
		}
	}
}

// On a server: capsules made by request, read by S3 names, samples by ranges; for owners, a parent of another is refused.
func TestDF219Server(t *testing.T) {
	x := df219New(t, t.TempDir())
	s := x.s
	cfg := df145Serve(t, s)
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "run", Members: x.members(),
		Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "ckpt", Role: "checkpoint"}, {Member: "data", Role: "corpus", Seed: df219Seed(3)}, {Member: "grid", Role: "array"}}}}
	mustOK(t, captureCall(cfg, http.MethodPost, url.Values{}, req, &CaptureResult{}))
	r, err := expRemoteAt(cfg, req.Series, 1)
	mustOK(t, err)
	local := must2(s.ExperimentAt(req.Series, 1))
	if !reflect.DeepEqual(r.ExperimentRecord, local.ExperimentRecord) || len(r.Capture.Missing) > 0 {
		t.Fatal("the record by S3 names is not the store's")
	}
	b, err := expGetObject(cfg, treeBucketName(req.Series, 1), "experiment/data.samples", 0, -1)
	mustOK(t, err)
	l := must2(expParseSamples(b))
	p := df219Part(t, r, "data")
	sel := expSelect(l, p.Corpus.Seed, 2, 10, 20)
	var got bytes.Buffer
	mustOK(t, expRead(sel, func(shard string, off, n int64) ([]byte, error) {
		return expGetObject(cfg, treeBucketName(p.Tree, p.Generation), shard, off, n)
	}, &got))
	if want := df219Sequence(t, x, local, 2)[10:30]; len(sel) != 20 || sel[0].Shard+"|"+sel[0].Key != want[0] || sel[19].Shard+"|"+sel[19].Key != want[19] {
		t.Fatalf("%v", sel[:2])
	}
	d, err := expCompareRemote(cfg, &r.ExperimentRecord, &r.ExperimentRecord)
	mustOK(t, err)
	for _, m := range d.Members {
		if m.Status != "same" {
			t.Fatalf("%+v", m)
		}
	}

	rng := rand.New(rand.NewPCG(219, 9))
	at := map[string]syncClientConfig{}
	series := map[string]string{}
	for _, o := range []string{"alpha", "beta"} {
		_, roots := df184Owner(t, s, rng, o, []byte("same"))
		c := cfg
		c.Endpoint += zeros3OwnerPrefix + o
		at[o] = c
		var ms []CaptureMember
		var roles []ExperimentRole
		for _, k := range roots {
			if kind, id, _ := strings.Cut(k, ":"); kind == "tree" {
				ms = append(ms, CaptureMember{Name: "t" + id[30:], Kind: "tree", ID: id})
				roles = append(roles, ExperimentRole{Member: "t" + id[30:], Role: "data"})
			}
		}
		q := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: o, Members: ms, Experiment: &ExperimentRequest{Roles: roles}}
		mustOK(t, captureCall(c, http.MethodPost, url.Values{}, q, &CaptureResult{}))
		series[o] = q.Series
	}
	q := CaptureRequest{Version: 1, Series: series["beta"], Operation: newUUIDv7(), Experiment: &ExperimentRequest{Parent: series["alpha"] + "@1"}}
	if err := captureCall(at["beta"], http.MethodPost, url.Values{}, q, &CaptureResult{}); err == nil {
		t.Fatal("beta's capsule names alpha's as its parent")
	}
	q.Experiment.Parent = series["beta"] + "@1"
	mustOK(t, captureCall(at["beta"], http.MethodPost, url.Values{}, q, &CaptureResult{}))
	if h := must2(s.ExperimentShow(series["beta"], 1, false)); !slices.Equal(h.Holds, []string{series["beta"] + "@2"}) {
		t.Fatalf("%v", h.Holds)
	}
}
