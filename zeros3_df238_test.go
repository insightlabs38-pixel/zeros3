package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"time"
)

// df238Files are the entries of an archive the tests make: name to content ("" with a trailing slash: a directory, "->x": a
// symbolic link, "=>x": a hard link).
type df238Files []struct{ name, data string }

func df238Bytes(rng *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('a' + rng.IntN(20))
	}
	return string(b)
}

func df238Tar(files df238Files, when time.Time) []byte {
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	tw.WriteHeader(&tar.Header{Typeflag: tar.TypeXGlobalHeader, PAXRecords: map[string]string{"comment": "made by a test"}})
	for i, f := range files {
		h := &tar.Header{Name: f.name, Mode: 0o644, ModTime: when.Add(time.Duration(i) * time.Second), Uid: 1000 + i%2, Gid: 100, Format: tar.FormatPAX}
		switch {
		case strings.HasSuffix(f.name, "/"):
			h.Typeflag, h.Mode = tar.TypeDir, 0o750
		case strings.HasPrefix(f.data, "->"):
			h.Typeflag, h.Linkname = tar.TypeSymlink, f.data[2:]
		case strings.HasPrefix(f.data, "=>"):
			h.Typeflag, h.Linkname = tar.TypeLink, f.data[2:]
		default:
			h.Typeflag, h.Size = tar.TypeReg, int64(len(f.data))
			if i%3 == 0 {
				h.PAXRecords = map[string]string{"SCHILY.xattr.user.k": fmt.Sprint("v", i)}
				h.Mode = 0o755
			}
		}
		if err := tw.WriteHeader(h); err != nil {
			panic(err)
		}
		if h.Typeflag == tar.TypeReg {
			tw.Write([]byte(f.data))
		}
	}
	tw.Close()
	return b.Bytes()
}

func df238Gzip(b []byte) []byte {
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	z.ModTime = time.Unix(1_600_000_000, 0)
	z.Write(b)
	z.Close()
	return out.Bytes()
}

func df238Zip(files df238Files, when time.Time) []byte {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for i, f := range files {
		h := &zip.FileHeader{Name: f.name, Method: zip.Deflate, Modified: when.Add(time.Duration(i) * time.Second)}
		if i%2 == 1 {
			h.Method = zip.Store
		}
		h.SetMode(0o644)
		if strings.HasSuffix(f.name, "/") {
			h.SetMode(fs.ModeDir | 0o755)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			panic(err)
		}
		w.Write([]byte(f.data))
	}
	zw.Close()
	return b.Bytes()
}

// df238Oracle is what the tests expect below a target, read with the standard library alone.
func df238Oracle(want map[string]string, target string, b []byte, strip int) {
	add := func(p, line string) {
		parts := strings.Split(strings.Trim(strings.TrimPrefix(p, "./"), "/"), "/")
		if len(parts) <= strip {
			return
		}
		full := path.Join(append([]string{target}, parts[strip:]...)...)
		for d := path.Dir(full); d != "." && d != path.Dir(target); d = path.Dir(d) {
			if _, ok := want[d]; !ok {
				want[d] = "dir 755 0"
			}
		}
		want[full] = line
	}
	for d := target; d != "."; d = path.Dir(d) {
		if want[d] == "" {
			want[d] = "dir 755 0"
		}
	}
	switch {
	case bytes.HasPrefix(b, []byte("PK")):
		z, _ := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		for _, f := range z.File {
			if f.Mode().IsDir() {
				add(f.Name, fmt.Sprintf("dir %o %d", f.Mode().Perm(), f.Modified.UnixNano()))
				continue
			}
			r, _ := f.Open()
			d, _ := io.ReadAll(r)
			add(f.Name, fmt.Sprintf("file %o %d %x", f.Mode().Perm(), f.Modified.UnixNano(), sha256.Sum256(d)))
		}
	case b[0] == 0x1f:
		z, _ := gzip.NewReader(bytes.NewReader(b))
		d, _ := io.ReadAll(z)
		if len(d) > 262 && string(d[257:262]) == "ustar" {
			df238Oracle(want, target, d, strip)
			return
		}
		want[path.Join(target, path.Base(deriveStem(target+".gz")))] = fmt.Sprintf("file 644 %d %x", z.ModTime.UnixNano(), sha256.Sum256(d))
	default:
		tr := tar.NewReader(bytes.NewReader(b))
		for {
			h, err := tr.Next()
			if err != nil {
				return
			}
			switch h.Typeflag {
			case tar.TypeXGlobalHeader:
			case tar.TypeDir:
				add(h.Name, fmt.Sprintf("dir %o %d", h.Mode, h.ModTime.UnixNano()))
			case tar.TypeSymlink:
				add(h.Name, "link "+h.Linkname)
			case tar.TypeLink:
				add(h.Name, "hard "+h.Linkname)
			default:
				d, _ := io.ReadAll(tr)
				add(h.Name, fmt.Sprintf("file %o %d %x", h.Mode, h.ModTime.UnixNano(), sha256.Sum256(d)))
			}
		}
	}
}

// df238Read describes an output as df238Oracle does.
func df238Read(t *testing.T, s *Store, tree string, gen uint64) map[string]string {
	t.Helper()
	rd, err := s.FileTreeOpenReader(tree, gen)
	mustOK(t, err)
	defer rd.Close()
	mustOK(t, rd.Check())
	out := map[string]string{}
	first := map[uint64]string{}
	mustOK(t, rd.Walk("", func(i FileTreeInfo) error {
		switch {
		case i.Path == "":
		case i.IsDir():
			out[i.Path] = fmt.Sprintf("dir %o %d", i.Mode, i.Mtime.UnixNano())
		case i.Type == fs.ModeSymlink:
			out[i.Path] = "link " + i.Target
		default:
			f, err := rd.Open(i.Path)
			if err != nil {
				return err
			}
			d := make([]byte, i.Size)
			if _, err := f.ReadAt(d, 0); err != nil && err != io.EOF {
				return err
			}
			out[i.Path] = fmt.Sprintf("file %o %d %x", i.Mode, i.Mtime.UnixNano(), sha256.Sum256(d))
			if p, ok := first[i.Ino]; ok {
				out[i.Path] = "hard " + p
			} else if i.Nlink > 1 {
				first[i.Ino] = i.Path
			}
		}
		return nil
	}))
	return out
}

// df238Compare compares an output with the oracle; hard links name the target's path below the archive's directory.
func df238Compare(t *testing.T, what string, want, got map[string]string) {
	t.Helper()
	for p, w := range want {
		g := got[p]
		if strings.HasPrefix(w, "hard ") {
			if !strings.HasPrefix(g, "hard ") && !strings.HasPrefix(got[path.Join(strings.SplitN(p, "/", 3)[0], strings.SplitN(p, "/", 3)[1], w[5:])], "hard ") {
				t.Fatalf("%s: %s is %q, want a hard link to %s", what, p, g, w[5:])
			}
			continue
		}
		if g != w {
			t.Fatalf("%s: %s is %q, want %q", what, p, g, w)
		}
	}
	for p := range got {
		if _, ok := want[p]; !ok {
			t.Fatalf("%s: %s should not be there (%s)", what, p, got[p])
		}
	}
}

type df238Set struct {
	s    *Store
	objs map[string][]byte
}

func (x *df238Set) put(t *testing.T, key string, b []byte) {
	t.Helper()
	_, err := x.s.PutObject("rel", "in/"+key, b, "", nil)
	mustOK(t, err)
	x.objs[key] = b
}

func (x *df238Set) drop(t *testing.T, key string) {
	t.Helper()
	err := x.s.DeleteObject("rel", "in/"+key)
	mustOK(t, err)
	delete(x.objs, key)
}

// want is what the recipe of df238Recipe makes of the objects.
func (x *df238Set) want() map[string]string {
	w := map[string]string{"out": "dir 755 0", "raw": "dir 755 0"}
	for k, b := range x.objs {
		switch {
		case strings.HasSuffix(k, ".txt"):
			continue
		default:
			df238Oracle(w, "out/"+deriveStem(k), b, 0)
		}
	}
	for k := range x.objs {
		if strings.HasSuffix(k, ".txt") {
			w["raw/"+k] = "copy"
		}
	}
	return w
}

func df238Recipe() *DeriveRecipe {
	return &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "rel", Bucket: "rel", Prefix: "in"}},
		Steps: []DeriveStep{{Input: "rel", Op: "unpack", Exclude: []string{"*.txt"}, To: "out"}, {Input: "rel", Op: "copy", Include: []string{"*.txt"}, To: "raw"}}}
}

func df238Run(t *testing.T, s *Store, series string, r *DeriveRecipe, keep int) *DeriveResult {
	t.Helper()
	req := &DeriveRequest{Version: 1, Series: series, New: series == "", Recipe: r, Operation: newUUIDv7(), Keep: keep}
	res, err := s.Derive(context.Background(), req)
	mustOK(t, err)
	return res
}

func df238Check(t *testing.T, x *df238Set, res *DeriveResult) {
	t.Helper()
	got := df238Read(t, x.s, res.Output.Tree, res.Output.Generation)
	want := x.want()
	for p, w := range want {
		if w == "copy" {
			if !strings.HasPrefix(got[p], "file 644 ") || !strings.HasSuffix(got[p], fmt.Sprintf("%x", sha256.Sum256(x.objs[strings.TrimPrefix(p, "raw/")]))) {
				t.Fatalf("copy %s: %q", p, got[p])
			}
			want[p] = got[p]
		}
	}
	df238Compare(t, fmt.Sprintf("generation %d", res.Generation), want, got)
	v, err := x.s.DeriveVerify(res.Series, res.Generation)
	mustOK(t, err)
	if !v.OK {
		t.Fatalf("verify: %+v", v)
	}
}

// TestDF238Derive unpacks tars, tar.gz, zips and gzip of a bucket into a tree, then follows changes of the bucket: what stays is not
// touched, what moved is named, a zip that changed takes its unchanged members from before. Each generation equals what the
// standard library reads from the objects, equals a fresh derivation, and is verified.
func TestDF238Derive(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("rel"))
	rng := rand.New(rand.NewPCG(238, 1))
	when := time.Unix(1_700_000_000, 123_000_000).UTC()
	x := &df238Set{s: s, objs: map[string][]byte{}}
	big := df238Bytes(rng, 300<<10)
	files := df238Files{{"pkg/", ""}, {"pkg/a.py", df238Bytes(rng, 900)}, {"pkg/big.bin", big}, {"pkg/sub/c.txt", "hello"}, {"pkg/l", "->a.py"}, {"pkg/h", "=>pkg/a.py"}}
	x.put(t, "v1/pkg-1.0.tar", df238Tar(files, when))
	x.put(t, "v1/pkg-1.0-src.tar.gz", df238Gzip(df238Tar(files, when)))
	zfiles := df238Files{{"w/", ""}, {"w/m1.py", df238Bytes(rng, 5000)}, {"w/m2.py", df238Bytes(rng, 70<<10)}, {"w/m3.py", df238Bytes(rng, 3000)}, {"w/m4.bin", df238Bytes(rng, 200<<10)}}
	x.put(t, "w-1.0.whl", df238Zip(zfiles, when))
	x.put(t, "data.csv.gz", df238Gzip([]byte(df238Bytes(rng, 10_000))))
	x.put(t, "notes.txt", []byte("plain"))
	x.put(t, "z-latest.whl", x.objs["w-1.0.whl"])

	res := df238Run(t, s, "", df238Recipe(), 0)
	retired := os.Getenv("ZEROS3_G1_RETIRE_ALL") != "" // retired manifests have no chunks to name: their bytes are copied
	if !res.Complete || res.Work.Made != 5 || res.Work.Moved != 1 || res.Work.Kept != 0 || res.Work.Named < 300<<10 && !retired {
		t.Fatalf("first run: %+v", res.Work)
	}
	df238Check(t, x, res)
	series := res.Series

	again := df238Run(t, s, series, nil, 0)
	if !again.Present || again.Generation != res.Generation {
		t.Fatalf("same inputs: %+v", again)
	}
	plan, err := s.Derive(context.Background(), &DeriveRequest{Version: 1, Series: series, Operation: newUUIDv7(), Plan: true})
	mustOK(t, err)
	if !plan.Present {
		t.Fatalf("plan of the same inputs: %+v", plan)
	}

	// a changed zip (one member), a renamed tar, a removed gzip, a new tar.gz
	zfiles[2].data = df238Bytes(rng, 70<<10)
	x.put(t, "w-1.0.whl", df238Zip(zfiles, when))
	x.put(t, "v2/pkg-1.0.tar", x.objs["v1/pkg-1.0.tar"])
	x.drop(t, "v1/pkg-1.0.tar")
	x.drop(t, "data.csv.gz")
	files2 := slices.Clone(files)
	files2[1].data += "# 2"
	x.put(t, "v2/pkg-2.0.tar.gz", df238Gzip(df238Tar(files2, when)))

	plan, err = s.Derive(context.Background(), &DeriveRequest{Version: 1, Series: series, Operation: newUUIDv7(), Plan: true})
	mustOK(t, err)
	if plan.Work.Kept != 3 || plan.Work.Moved != 1 || plan.Work.Made != 2 {
		t.Fatalf("plan: %+v", plan.Work)
	}
	gens, _ := s.FileTreeGenerations(series)
	res2 := df238Run(t, s, series, nil, 0)
	if g, _ := s.FileTreeGenerations(series); len(g) != len(gens)+1 {
		t.Fatalf("the plan wrote: %v %v", gens, g)
	}
	w := res2.Work
	if w.Kept != 3 || w.Moved != 1 || w.Made != 2 || w.Removed != 3 || w.MembersReused != 1 {
		t.Fatalf("second run: %+v", w)
	}
	df238Check(t, x, res2)

	fresh := df238Run(t, s, "", df238Recipe(), 0)
	a, b := df238Read(t, s, res2.Output.Tree, res2.Output.Generation), df238Read(t, s, fresh.Output.Tree, fresh.Output.Generation)
	df238Compare(t, "fresh against incremental", a, b)
	d := func(id string, g uint64) [32]byte {
		rd, err := s.FileTreeOpenReader(id, g)
		mustOK(t, err)
		defer rd.Close()
		sum, err := rd.Digest()
		mustOK(t, err)
		return sum
	}
	if d(res2.Output.Tree, res2.Output.Generation) != d(fresh.Output.Tree, fresh.Output.Generation) {
		t.Fatal("an incremental generation is not what a fresh derivation makes")
	}

	// The records hold: the first record's snapshot and output stay; prune ends that.
	if _, err := s.FileTreeRootAt(res.Output.Tree, res.Output.Generation); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.FileTreeRetain(res.Output.Tree, 1); n != 0 {
		t.Fatalf("retention removed %d generations that records name", n)
	}
	pr, err := s.CapturePrune(series, 1)
	mustOK(t, err)
	if pr.Generations == 0 || pr.Snapshots == 0 {
		t.Fatalf("prune: %+v", pr)
	}
	if _, err := s.FileTreeRootAt(res.Output.Tree, res.Output.Generation); err == nil {
		t.Fatal("the pruned record's output is still there")
	}
	df238Check(t, x, res2)

	// The derived tree changed by someone else: the next run starts again from what the record says, and still takes it by name.
	df208Do(t, s, res2.Output.Tree, func(w *FileTree) { mustOK(t, w.RemoveAll("out")) })
	x.put(t, "late.txt", []byte("late"))
	res3 := df238Run(t, s, series, nil, 0)
	if res3.Work.Kept != 0 || res3.Work.Moved != res3.Work.Units-1 {
		t.Fatalf("after a foreign write: %+v", res3.Work)
	}
	df238Check(t, x, res3)
}

// TestDF238Refused lists conflicts and unsafe or unknown archives, and publishes nothing, snapshots included.
func TestDF238Refused(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("rel"))
	_, err := s.PutObject("rel", "in/a.tar", df238Tar(df238Files{{"../evil", "x"}}, time.Unix(0, 0)), "", nil)
	mustOK(t, err)
	_, err = s.PutObject("rel", "in/b.bin", []byte("not an archive at all"), "", nil)
	mustOK(t, err)
	snaps := func() int { l, _ := s.listSnapshots(); return len(l) }
	before := snaps()
	_, err = s.Derive(context.Background(), &DeriveRequest{Version: 1, New: true, Recipe: df238Recipe(), Operation: newUUIDv7()})
	var ref *DeriveRefusal
	if !errors.As(err, &ref) || !errors.Is(err, errDeriveProblem) || len(ref.Problems) != 1 || !strings.Contains(ref.Problems[0], "unsafe") {
		t.Fatalf("unsafe name: %v", err)
	}
	r := df238Recipe()
	r.Steps[0].Include = []string{"b.bin"}
	_, err = s.Derive(context.Background(), &DeriveRequest{Version: 1, New: true, Recipe: r, Operation: newUUIDv7()})
	if !errors.As(err, &ref) || !strings.Contains(err.Error(), "not a tar") {
		t.Fatalf("unknown format: %v", err)
	}
	r = df238Recipe()
	r.Steps = append(r.Steps, DeriveStep{Input: "rel", Op: "copy", Include: []string{"a.tar"}, To: "out/a"})
	_, err = s.Derive(context.Background(), &DeriveRequest{Version: 1, New: true, Recipe: r, Operation: newUUIDv7()})
	if !errors.Is(err, errDeriveConflict) {
		t.Fatalf("nested targets: %v", err)
	}
	if n := snaps(); n != before {
		t.Fatalf("%d snapshots left by refused runs", n-before)
	}
	trees, _ := s.FileTrees()
	if len(trees) != 0 {
		t.Fatalf("refused runs left trees %v", trees)
	}
	for _, bad := range []*DeriveRecipe{
		{Version: 2, Inputs: r.Inputs, Steps: r.Steps},
		{Version: 1, Inputs: []DeriveInput{{Name: "derived", Bucket: "rel"}}, Steps: r.Steps},
		{Version: 1, Inputs: r.Inputs, Steps: []DeriveStep{{Input: "rel", Op: "exec"}}},
		{Version: 1, Inputs: r.Inputs, Steps: []DeriveStep{{Input: "rel", Op: "copy", To: "../x"}}},
		{Version: 1, Inputs: r.Inputs, Steps: []DeriveStep{{Input: "rel", Op: "copy", Strip: 1}}},
	} {
		if _, err := s.Derive(context.Background(), &DeriveRequest{Version: 1, New: true, Recipe: bad, Operation: newUUIDv7()}); !errors.Is(err, errVolumeArgument) {
			t.Fatalf("recipe %+v: %v", bad, err)
		}
	}
}

// TestDF238Trees derives from a tree's generations: the record keeps the input generation from the tree's retention, strip drops
// components, a checkpointed run leaves usable partial generations, and a run stopped after its output goes on from the last record.
func TestDF238Trees(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(238, 2))
	when := time.Unix(1_650_000_000, 0).UTC()
	w := df150New(t, s)
	tars := map[string][]byte{}
	for i := range 6 {
		name := fmt.Sprintf("shards/s%02d.tar", i)
		var fl df238Files
		for j := range 20 {
			fl = append(fl, struct{ name, data string }{fmt.Sprintf("top/%02d/%02d.jpg", i, j), df238Bytes(rng, 20<<10+rng.IntN(40<<10))})
		}
		tars[name] = df238Tar(fl, when)
		f, err := w.OpenFile(name, 0x42, 0o644) // O_RDWR|O_CREATE
		if err != nil {
			mustOK(t, w.MkdirAll("shards", 0o755))
			f, err = w.OpenFile(name, 0x42, 0o644)
		}
		mustOK(t, err)
		_, err = f.WriteAt(tars[name], 0)
		mustOK(t, err)
		mustOK(t, f.Close())
	}
	in := df150Commit(t, w)
	mustOK(t, w.Close())
	recipe := &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "ds", Tree: in.Tree, Path: "shards"}}, Steps: []DeriveStep{{Input: "ds", Op: "unpack", To: "samples", Strip: 1}}}
	want := func() map[string]string {
		m := map[string]string{"samples": "dir 755 0"}
		for k, b := range tars {
			df238Oracle(m, "samples/"+deriveStem(strings.TrimPrefix(k, "shards/")), b, 1)
		}
		return m
	}

	var stopped error
	testHook = func(p string) {
		if p == hookDeriveRecord && stopped == nil {
			stopped = errors.New("stop")
			panic(stopped)
		}
	}
	func() {
		defer func() { recover() }()
		s.Derive(context.Background(), &DeriveRequest{Version: 1, New: true, Recipe: recipe, Operation: newUUIDv7(), Checkpoint: 1})
	}()
	testHook = nil
	if stopped == nil {
		t.Fatal("the hook did not fire")
	}
	// the output's first generation is there without a record: a new run makes it again, nothing of it is trusted
	res := df238Run(t, s, "", recipe, 0)
	if res.Work.Checkpoints != 0 || res.Work.Made != 6 {
		t.Fatalf("%+v", res.Work)
	}
	df238Compare(t, "strip", want(), df238Read(t, s, res.Output.Tree, res.Output.Generation))
	if res.Work.Named < 6*20*20<<10 || res.Work.Written*10 > res.Work.Named {
		t.Fatalf("members of an uncompressed tar are not named: %+v", res.Work)
	}

	// the input moves on; retention keeps the recorded generation
	df208Do(t, s, in.Tree, func(w *FileTree) { mustOK(t, w.Remove("shards/s00.tar")) })
	delete(tars, "shards/s00.tar")
	df208Do(t, s, in.Tree, func(w *FileTree) { mustOK(t, w.Rename("shards/s01.tar", "shards/t01.tar")) })
	tars["shards/t01.tar"] = tars["shards/s01.tar"]
	delete(tars, "shards/s01.tar")
	n, err := s.FileTreeRetain(in.Tree, 1)
	mustOK(t, err)
	if _, err := s.FileTreeRootAt(in.Tree, in.Gen); err != nil || n != 1 {
		t.Fatalf("retention: %d removed, recorded generation: %v", n, err)
	}
	v, err := s.DeriveVerify(res.Series, res.Generation)
	mustOK(t, err)
	if !v.OK || v.Entries < 120 {
		t.Fatalf("verify against the recorded generation: %+v", v)
	}

	// a checkpointed run, stopped after its first partial record, goes on from it
	cancel := context.Background()
	ctx, stop := context.WithCancel(cancel)
	records := 0
	testHook = func(p string) {
		if p == hookDeriveRecord {
			if records++; records == 2 {
				stop()
			}
		}
	}
	tars["shards/s09.tar"] = df238Tar(df238Files{{"top/x.jpg", df238Bytes(rng, 50<<10)}}, when)
	tars["shards/s10.tar"] = df238Tar(df238Files{{"top/y.jpg", df238Bytes(rng, 50<<10)}}, when)
	df208Do(t, s, in.Tree, func(w *FileTree) {
		for _, k := range []string{"shards/s09.tar", "shards/s10.tar"} {
			f, err := w.OpenFile(k, 0x42, 0o644)
			mustOK(t, err)
			_, err = f.WriteAt(tars[k], 0)
			mustOK(t, err)
			mustOK(t, f.Close())
		}
	})
	_, err = s.Derive(ctx, &DeriveRequest{Version: 1, Series: res.Series, Operation: newUUIDv7(), Checkpoint: 1})
	testHook = nil
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("stopped run: %v", err)
	}
	part, err := s.DeriveAt(res.Series, 0)
	mustOK(t, err)
	if part.Complete || part.Work.Moved != 0 || part.Work.Made != 2 || part.Work.Removed != 2 || part.Work.Checkpoints != 1 {
		t.Fatalf("partial record: %+v %+v", part.DeriveRecord.Complete, part.Work)
	}
	if _, err := s.DeriveVerify(res.Series, 0); err == nil {
		t.Fatal("a partial record was verified")
	}
	res2 := df238Run(t, s, res.Series, nil, 1)
	if !res2.Complete || res2.Work.Made != 0 || res2.Work.Kept != 6 || res2.Work.Moved != 1 {
		t.Fatalf("resumed: %+v", res2.Work)
	}
	df238Compare(t, "resumed", want(), df238Read(t, s, res2.Output.Tree, res2.Output.Generation))
	v, err = s.DeriveVerify(res2.Series, res2.Generation)
	mustOK(t, err)
	if !v.OK {
		t.Fatalf("verify: %+v", v)
	}
	// with keep 1 the older records went, and with them the hold on the input's first generation
	if n, err := s.FileTreeRetain(in.Tree, 1); err != nil || n != 2 {
		t.Fatalf("retention after the prune: %d, %v", n, err)
	}
	if _, err := s.FileTreeRootAt(in.Tree, in.Gen); err == nil {
		t.Fatal("the first generation of the input is still held")
	}
}

// TestDF238BranchBase: retention keeps the generation that a branch and its tree have in common, so they still merge; once merged,
// the hold moves on and the old generation goes. Without the hold (the pin) the merge is refused.
func TestDF238BranchBase(t *testing.T) {
	s := df163Open(t, t.TempDir())
	write := func(id, name, data string) {
		df208Do(t, s, id, func(w *FileTree) {
			f, err := w.OpenFile(name, 0x42, 0o644)
			mustOK(t, err)
			_, err = f.WriteAt([]byte(data), 0)
			mustOK(t, err)
			mustOK(t, f.Truncate(int64(len(data))))
			mustOK(t, f.Close())
		})
	}
	w := df150New(t, s)
	main := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	write(main, "a", "1")
	branch := df208Branch(t, s, main, 0)
	base, _ := s.FileTreeRootAt(main, 0)
	for i := range 4 {
		write(main, "a", fmt.Sprint("main ", i))
		write(branch, "b", fmt.Sprint("branch ", i))
	}
	for _, id := range []string{main, branch} {
		_, err := s.FileTreeRetain(id, 1)
		mustOK(t, err)
	}
	if _, err := s.FileTreeRootAt(main, base.Gen); err != nil {
		t.Fatalf("retention took the common generation: %v", err)
	}
	h, err := s.ftHolds(main)
	mustOK(t, err)
	if len(h) != 1 || h[base.Gen] == "" {
		t.Fatalf("holds %v", h)
	}
	m, err := s.FileTreeMerge(main, TreeMergeRequest{From: TransactionFrom{ID: branch}})
	mustOK(t, err)
	if m.Status != "merged" {
		t.Fatalf("merge: %+v", m)
	}
	// both sides took a step since: the hold is the merged state now, the old base goes
	write(branch, "b", "after")
	for _, id := range []string{main, branch} {
		_, err := s.FileTreeRetain(id, 1)
		mustOK(t, err)
	}
	if _, err := s.FileTreeRootAt(main, base.Gen); err == nil {
		t.Fatal("the old common generation is still kept")
	}
	m, err = s.FileTreeMerge(main, TreeMergeRequest{From: TransactionFrom{ID: branch}})
	mustOK(t, err)
	if m.Status != "merged" && m.Status != "fast-forward" {
		t.Fatalf("second merge: %+v", m)
	}
	gens, _ := s.FileTreeGenerations(main)
	bgens, _ := s.FileTreeGenerations(branch)
	if len(gens)+len(bgens) > 4 {
		t.Fatalf("more is kept than the heads and one common generation: %v %v", gens, bgens)
	}
	// a deleted branch holds nothing
	mustOK(t, s.FileTreeDelete(branch))
	write(main, "a", "last")
	_, err = s.FileTreeRetain(main, 1)
	mustOK(t, err)
	if gens, _ := s.FileTreeGenerations(main); len(gens) != 1 {
		t.Fatalf("after the branch was deleted: %v", gens)
	}
}
