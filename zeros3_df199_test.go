package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// df199Into sends a composition into a tree or volume.
func df199Into(cfg syncClientConfig, into ComposeInto, ranges []ComposeRange, src ...ComposeSource) (ComposeResult, error) {
	return postCompose(cfg, &ComposeRequest{Version: 3, Into: &into, Sources: src, Ranges: ranges}, nil)
}

// df199Batch carries out a batch as `tree batch` does. An empty id makes a tree.
func df199Batch(s *Store, id string, ops ...FileTreeOp) (r *FileTreeRoot, x *rootSources, err error) {
	var t *FileTree
	if id == "" {
		t, err = s.fileTreeNew()
	} else {
		t, err = s.FileTreeOpen(id, 0)
	}
	if err != nil {
		return nil, nil, err
	}
	defer t.Close()
	for i := range ops {
		if err := t.Apply(&ops[i]); err != nil {
			return nil, nil, err
		}
	}
	r, err = t.Commit()
	return r, t.composer().rootSources, err
}

func df199Refused(t *testing.T, err error, code string) {
	t.Helper()
	var no *peerRefusal
	if !errors.As(err, &no) || no.code != code {
		t.Fatalf("got %v, want %s", err, code)
	}
}

func df199Settle(t *testing.T, s *Store) {
	t.Helper()
	for range 3 {
		s.sealSegments()
		time.Sleep(5 * time.Millisecond)
		_, err := s.maintainOnline(context.Background(), b4Opts())
		mustOK(t, err)
	}
}

func df199Reader(t *testing.T, s *Store, id string) *FileTreeReader {
	t.Helper()
	r, err := s.FileTreeOpenReader(id, 0)
	mustOK(t, err)
	t.Cleanup(func() { r.Close() })
	return r
}

func df199Head(t *testing.T, s *Store, id string) uint64 {
	t.Helper()
	r, err := s.FileTreeRootAt(id, 0)
	mustOK(t, err)
	return r.Gen
}

// TestDF199Sources: files and volumes made of random ranges of every kind of source, of literals and zeros, whole, written over and
// appended, hold the bytes that a model of them says, by the raw rows too; large ranges are named and not stored. With every source
// deleted and collected they still do.
func TestDF199Sources(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 1))
	dir := t.TempDir()
	s := df163Open(t, dir)
	x := df163Make(t, s, rng)
	cfg := df145Serve(t, s)
	ranges := func(n int) (out []RootRange, req ComposeRequest, want []byte) {
		req, want = x.recipe(rng, n)
		out = []RootRange{}
		for _, r := range req.Ranges {
			y := RootRange{Offset: r.Offset, Length: r.Length, Data: r.Data, Zeros: r.Zeros}
			if r.Source != nil {
				y.From = &x.src[*r.Source]
			}
			out = append(out, y)
		}
		return out, req, want
	}
	model := map[string][]byte{}
	r, _, err := df199Batch(s, "")
	mustOK(t, err)
	id, named := r.Tree, int64(0)
	for round := range 14 {
		path := fmt.Sprint("f", rng.IntN(5))
		if round%2 == 0 { // through the server
			_, req, b := ranges(1 + rng.IntN(6))
			sum, size := sha256.Sum256(b), int64(len(b))
			res, err := postCompose(cfg, &ComposeRequest{Version: 3, Into: &ComposeInto{Tree: id, Path: path, Expect: df199Head(t, s, id), Mode: "0640"},
				Sources: x.src, Ranges: req.Ranges, Size: &size, SHA256: hex.EncodeToString(sum[:])}, nil)
			mustOK(t, err)
			if res.Size != size || res.Generation != df199Head(t, s, id) || len(res.Sources) != len(x.src) {
				t.Fatalf("%+v", res)
			}
			model[path], named = b, named+res.Reused
			continue
		}
		var ops []FileTreeOp
		for range 1 + rng.IntN(4) {
			path = fmt.Sprint("f", rng.IntN(5))
			r, _, b := ranges(1 + rng.IntN(6))
			old, have := model[path]
			switch k := rng.IntN(3); {
			case k == 0 && have:
				at := rng.Int64N(int64(len(old)) + 1)
				ops = append(ops, FileTreeOp{Op: "write", Path: path, Offset: at, Ranges: r})
				n := bytes.Clone(old)
				if end := int(at) + len(b); end > len(n) {
					n = append(n, make([]byte, end-len(n))...)
				}
				copy(n[at:], b)
				model[path] = n
			case k == 1 && have:
				ops = append(ops, FileTreeOp{Op: "append", Path: path, Ranges: r})
				model[path] = append(bytes.Clone(old), b...)
			default:
				sum := sha256.Sum256(b)
				ops = append(ops, FileTreeOp{Op: "compose", Path: path, Ranges: r, SHA256: hex.EncodeToString(sum[:]), Mode: "0640"})
				model[path] = b
			}
		}
		_, y, err := df199Batch(s, id, ops...)
		mustOK(t, err)
		named += y.named
	}
	want := df150State{"": {typ: fs.ModeDir, mode: 0o755}}
	for path, b := range model {
		want[path] = df150Entry{mode: 0o640, first: path, data: string(b), nlink: 1}
	}
	df150Exact(t, s, id, df199Head(t, s, id), want)
	if named < 4<<20 {
		t.Fatalf("only %d bytes were named", named)
	}

	// A volume, by blocks and at odd places, and one made of an object.
	const size = 9<<20 + 777
	v, err := s.VolumeCreate(size, VolumeGeometry{})
	mustOK(t, err)
	vol := make([]byte, size)
	named = 0
	for range 14 {
		_, req, b := ranges(1 + rng.IntN(5))
		if len(b) > size {
			continue
		}
		at := rng.IntN(size - len(b) + 1)
		if rng.IntN(2) == 0 {
			at &^= 4095
		} else if rng.IntN(3) == 0 {
			at = size - len(b)
		}
		sum := sha256.Sum256(b)
		res, err := postCompose(cfg, &ComposeRequest{Version: 3, Into: &ComposeInto{Volume: v.Volume, Offset: int64(at)}, Sources: x.src, Ranges: req.Ranges, SHA256: hex.EncodeToString(sum[:])}, nil)
		mustOK(t, err)
		copy(vol[at:], b)
		named += res.Reused
	}
	if named < 4<<20 {
		t.Fatalf("only %d bytes were named in the volume", named)
	}
	read := func(id string, want []byte) {
		t.Helper()
		r, err := s.VolumeOpenReader(id, 0)
		mustOK(t, err)
		defer r.Close()
		got := make([]byte, r.Size())
		_, err = r.ReadAt(got, 0)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			i := 0
			for i < min(len(got), len(want)) && got[i] == want[i] {
				i++
			}
			t.Fatalf("the volume differs at %d of %d, %d", i, len(got), len(want))
		}
	}
	read(v.Volume, vol)
	whole, err := df199Into(cfg, ComposeInto{Volume: "new"}, nil, x.src[0])
	mustOK(t, err)
	big := x.want[0]
	if whole.Generation != 1 || whole.Reused < int64(len(big))*8/10 || whole.Stored.BlockBytes > int64(len(big))/5 {
		t.Fatalf("a volume of an object: %+v %+v", whole, whole.Stored)
	}
	read(whole.Volume, big)

	// The last block of an object's volume ends with the object, also when the volume has grown since.
	short := x.want[4]
	grown, err := df199Into(cfg, ComposeInto{Volume: "new"}, nil, x.src[4])
	mustOK(t, err)
	vw, err := s.VolumeOpenWriter(grown.Volume, 0)
	mustOK(t, err)
	mustOK(t, vw.Resize(1<<20))
	_, err = vw.Commit()
	mustOK(t, err)
	mustOK(t, vw.Close())
	_, err = df199Into(cfg, ComposeInto{Tree: id, Path: "grown"}, nil, ComposeSource{Volume: grown.Volume})
	mustOK(t, err)
	want["grown"] = df150Entry{mode: 0o644, first: "grown", data: string(short) + string(make([]byte, 1<<20-len(short))), nlink: 1}

	// One large object costs a file a few rows. Its other name goes along with a new content.
	res, err := df199Into(cfg, ComposeInto{Tree: id, Path: "big"}, nil, x.src[0])
	mustOK(t, err)
	if res.Stored.BlockBytes != 0 || res.Reused != int64(len(big)) || res.Copied != 0 || res.Sources[0].Size != int64(len(big)) {
		t.Fatalf("a file of an object: %+v %+v", res, res.Stored)
	}
	_, _, err = df199Batch(s, id, FileTreeOp{Op: "link", Path: "f0", To: "other"})
	if _, ok := model["f0"]; ok {
		mustOK(t, err)
		_, err = df199Into(cfg, ComposeInto{Tree: id, Path: "other", Mode: "0600"}, nil, x.src[2])
		mustOK(t, err)
		want["f0"] = df150Entry{mode: 0o600, first: "f0", data: string(x.want[2]), nlink: 2}
		want["other"] = want["f0"]
	}
	want["big"] = df150Entry{mode: 0o644, first: "big", data: string(big), nlink: 1}
	for _, src := range x.src {
		switch {
		case src.Bucket != "":
			s.DeleteObject(src.Bucket, src.Key)
		case src.Snapshot != "":
			s.deleteSnapshot(src.Snapshot)
		case src.Volume != "":
			s.VolumeDelete(src.Volume)
		case src.Tree != "":
			s.FileTreeDelete(src.Tree)
		}
	}
	b4Prune(t, s)
	df199Settle(t, s)
	df150Exact(t, s, id, df199Head(t, s, id), want)
	read(v.Volume, vol)
	read(whole.Volume, big)
	mustOK(t, s.Close())
	b4Verify(t, dir, nil)
}

// TestDF199Directories: a prefix of a bucket or snapshot becomes the files that `snapshot export` writes, and a directory of a tree, also of
// an older generation of the same one, comes with links and attributes. What is there is not overwritten unasked.
func TestDF199Directories(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 2))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	for i, n := range []int{0, 1, 2048, 2049, 9000, 70_000, 900_000} {
		_, err := s.PutObject("b", fmt.Sprintf("p/d%d/é %d", i%3, i), df150Bytes(rng, n), "", nil)
		mustOK(t, err)
	}
	for _, k := range []string{"p/empty/", "q/x", "q/x/y"} {
		_, err := s.PutObject("b", k, nil, "", nil)
		mustOK(t, err)
	}
	snap := df140Snap(t, s, "b")
	out := filepath.Join(t.TempDir(), "out")
	_, err := s.SnapshotExport(snap, out, SnapshotExportOptions{Prefix: "p"})
	mustOK(t, err)
	mustOK(t, os.RemoveAll(filepath.Join(out, snapViewMeta)))
	want := df150Host(t, out)
	top := want[""]
	top.mode = 0o755
	want[""] = top
	made, err := df199Into(cfg, ComposeInto{Tree: "new"}, nil, ComposeSource{Snapshot: snap, Prefix: "p/"})
	mustOK(t, err)
	id := made.Tree
	df150Exact(t, s, id, 1, want)
	_, err = df199Into(cfg, ComposeInto{Tree: id, Replace: true}, nil, ComposeSource{Bucket: "b", Prefix: "p"})
	mustOK(t, err)
	df150Exact(t, s, id, 2, want)
	r, err := s.FileTreeOpenReader(id, 2)
	mustOK(t, err)
	defer r.Close()
	mustOK(t, r.Walk("", func(i FileTreeInfo) error {
		if i.Type != 0 {
			return nil
		}
		fi, err := os.Stat(filepath.Join(out, i.Path))
		if err == nil && !fi.ModTime().Equal(i.Mtime) {
			err = fmt.Errorf("%s: %v, exported with %v", i.Path, i.Mtime, fi.ModTime())
		}
		return err
	}))
	_, err = df199Into(cfg, ComposeInto{Tree: id, Path: "q"}, nil, ComposeSource{Bucket: "b", Prefix: "q/"})
	df199Refused(t, err, "KeysAreNotFiles")

	// A tree with links and odd names, then a directory of its older generation beside the new state.
	bad := "raw \xff name"
	older, _, err := df199Batch(s, id,
		FileTreeOp{Op: "link", Path: "d0/é 6", To: "d1/hard"}, FileTreeOp{Op: "symlink", Target: "../d0", Path: "d1/soft"}, FileTreeOp{Op: "mkdir", Path: "d1/sub", Mode: "0711"},
		FileTreeOp{Op: "compose", Path: "d1/" + bad, Ranges: []RootRange{{Data: []byte("odd")}}, Mtime: "2001-02-03T04:05:06.000000007Z"}, FileTreeOp{Op: "link", Path: "d1/" + bad, To: "d1/even"},
		FileTreeOp{Op: "setattr", Path: "d1", Mode: "0750", Mtime: "2002-02-03T04:05:06Z"})
	mustOK(t, err)
	_, _, err = df199Batch(s, id, FileTreeOp{Op: "remove", Path: "d1", All: true}, FileTreeOp{Op: "mkdir", Path: "old"})
	mustOK(t, err)
	from := ComposeSource{Tree: id, Generation: older.Gen, Path: "d1"}
	res, err := df199Into(cfg, ComposeInto{Tree: id, Path: "old"}, nil, from)
	mustOK(t, err)
	if res.Stored.BlockBytes != 0 || res.Sources[0].Generation != older.Gen {
		t.Fatalf("%+v %+v", res, res.Stored)
	}
	a, err := s.FileTreeOpenReader(id, from.Generation)
	mustOK(t, err)
	defer a.Close()
	b, err := s.FileTreeOpenReader(id, 0)
	mustOK(t, err)
	defer b.Close()
	mustOK(t, b.Check())
	was, is := map[string]FileTreeInfo{}, map[string]FileTreeInfo{}
	mustOK(t, a.Walk("d1", func(i FileTreeInfo) error { i.Ino = 0; was[i.Path] = i; return nil }))
	mustOK(t, b.Walk("old", func(i FileTreeInfo) error { i.Ino = 0; is[i.Path] = i; return nil }))
	hard := was["hard"] // its other name is outside the copy
	hard.Nlink = 1
	was["hard"] = hard
	if len(was) != len(is) || is[bad].Nlink != 2 {
		t.Fatalf("%v\n%v", was, is)
	}
	for p, i := range was {
		if is[p] != i {
			t.Fatalf("%q: %+v, copied as %+v", p, i, is[p])
		}
	}
	for _, x := range []struct {
		into ComposeInto
		src  ComposeSource
		code string
	}{
		{ComposeInto{Path: "old"}, from, "DirectoryNotEmpty"},
		{ComposeInto{Path: "old/sub"}, ComposeSource{Bucket: "b", Key: "q/x"}, "InvalidArgument"},
		{ComposeInto{Path: "old/hard", Create: true}, ComposeSource{Bucket: "b", Key: "q/x"}, "PathExists"},
		{ComposeInto{Path: "old/hard"}, from, "PathExists"},
		{ComposeInto{Path: "new"}, ComposeSource{Bucket: "b", Key: "none"}, "NoSuchSource"},
		{ComposeInto{Path: "new"}, ComposeSource{Bucket: "b", Prefix: "none/"}, "NoSuchSource"},
		{ComposeInto{Path: "new"}, ComposeSource{Bucket: "none", Prefix: "x/"}, "NoSuchBucket"},
		{ComposeInto{Path: "new"}, ComposeSource{Bucket: "b", Prefix: "p/", ETag: "0"}, "InvalidArgument"},
		{ComposeInto{Path: "new"}, ComposeSource{Bucket: "b", Key: "q/x", ETag: "0"}, "SourceChanged"},
		{ComposeInto{Path: "new"}, ComposeSource{Tree: id, Path: "none"}, "NoSuchPath"},
		{ComposeInto{Path: "new"}, ComposeSource{Tree: id, Commitment: strings.Repeat("00", 32)}, "SourceChanged"},
		{ComposeInto{Path: "new"}, ComposeSource{Tree: id, Tar: true}, "InvalidArgument"},
		{ComposeInto{Path: "no/new"}, from, "NoSuchPath"},
		{ComposeInto{Path: "../new"}, from, "InvalidArgument"},
	} {
		x.into.Tree = id
		_, err := df199Into(cfg, x.into, nil, x.src)
		if df199Refused(t, err, x.code); df199Head(t, s, id) != res.Generation {
			t.Fatalf("%+v changed the tree", x)
		}
	}
	// What is there gives way when asked to.
	_, err = df199Into(cfg, ComposeInto{Tree: id, Path: "old/hard", Replace: true}, nil, from)
	mustOK(t, err)
	_, err = df199Into(cfg, ComposeInto{Tree: id, Path: "old", Replace: true}, nil, ComposeSource{Bucket: "b", Key: "p/d1/é 1"})
	mustOK(t, err)
	if e := df150Through(t, df199Reader(t, s, id))["old"]; e.typ != 0 || len(e.data) != 1 {
		t.Fatalf("%+v", e)
	}
}

// TestDF199Requests: a composition is one generation or none, follows the generation it names, and is refused for what it cannot say.
func TestDF199Requests(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 4))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	body := df150Bytes(rng, 300_000)
	_, err := s.PutObject("b", "k", body, "", nil)
	mustOK(t, err)
	src := ComposeSource{Bucket: "b", Key: "k"}
	zero, five, long := 0, int64(5), int64(300_001)
	made, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, nil, src)
	mustOK(t, err)
	vol, err := df199Into(cfg, ComposeInto{Volume: "new", Offset: 4096}, []ComposeRange{{Source: &zero}, {Zeros: 10}}, src)
	mustOK(t, err)
	if vol.Size != 300_010 || made.Size != 300_000 {
		t.Fatalf("%+v %+v", made, vol)
	}
	tree := ComposeInto{Tree: made.Tree, Path: "f"}
	at := func(i ComposeInto, fn func(*ComposeInto)) *ComposeInto { fn(&i); return &i }
	for i, x := range []struct {
		req  ComposeRequest
		code string
	}{
		{ComposeRequest{Into: at(tree, func(i *ComposeInto) { i.Expect = 2 })}, "VolumeConflict"},
		{ComposeRequest{Into: at(tree, func(i *ComposeInto) { i.Tree = newUUIDv7() })}, "NoSuchTree"},
		{ComposeRequest{Into: at(tree, func(i *ComposeInto) { i.Volume = vol.Volume })}, "InvalidArgument"},
		{ComposeRequest{Into: at(tree, func(i *ComposeInto) { i.Offset = 1 })}, "InvalidArgument"},
		{ComposeRequest{Into: at(tree, func(i *ComposeInto) { i.Mode = "9" })}, "InvalidArgument"},
		{ComposeRequest{Into: &tree, Bucket: "b", Key: "k"}, "InvalidArgument"},
		{ComposeRequest{Into: &tree, ContentType: "text/plain"}, "InvalidArgument"},
		{ComposeRequest{Into: &tree, Ranges: []ComposeRange{{Source: &zero, Length: &long}}}, "InvalidArgument"},
		{ComposeRequest{Into: &tree, Ranges: []ComposeRange{{Data: []byte("x"), Zeros: 1}}}, "InvalidArgument"},
		{ComposeRequest{Into: &tree, Ranges: []ComposeRange{{Offset: 1}}}, "InvalidArgument"},
		{ComposeRequest{Into: &tree, Ranges: []ComposeRange{{Zeros: ftMaxFile}, {Zeros: 1}}}, "EntityTooLarge"},
		{ComposeRequest{Into: &tree, Size: &five}, "ResultMismatch"},
		{ComposeRequest{Into: &tree, SHA256: strings.Repeat("00", 32)}, "ResultMismatch"},
		{ComposeRequest{Into: &ComposeInto{Volume: vol.Volume, Expect: 7}}, "VolumeConflict"},
		{ComposeRequest{Into: &ComposeInto{Volume: vol.Volume, Offset: 5000}}, "InvalidRange"},
		{ComposeRequest{Into: &ComposeInto{Volume: vol.Volume, Path: "x"}}, "InvalidArgument"},
		{ComposeRequest{Into: &ComposeInto{Volume: vol.Volume}, Size: &five}, "ResultMismatch"},
		{ComposeRequest{Into: &ComposeInto{Volume: vol.Volume}, SHA256: strings.Repeat("00", 32)}, "ResultMismatch"},
		{ComposeRequest{Into: &ComposeInto{Volume: "new"}, Ranges: []ComposeRange{{Source: &zero, Offset: 300_000}}}, "InvalidArgument"},
		{ComposeRequest{Into: &ComposeInto{Volume: newUUIDv7()}}, "NoSuchVolume"},
	} {
		x.req.Version, x.req.Sources = 3, []ComposeSource{src}
		_, err := postCompose(cfg, &x.req, nil)
		var no *peerRefusal
		if !errors.As(err, &no) || no.code != x.code {
			t.Errorf("%d: %v, want %s", i, err, x.code)
		}
	}
	for h, v := range map[string]string{"If-None-Match": "*", operationIDHeader: newUUIDv7()} {
		if _, err := postCompose(cfg, &ComposeRequest{Version: 3, Into: &tree, Sources: []ComposeSource{src}}, map[string]string{h: v}); err == nil {
			t.Errorf("%s was ignored", h)
		}
	}
	if _, err := sendCompose(cfg, &ComposeRequest{Version: 2, Into: &tree, Sources: []ComposeSource{src}}, nil); err == nil {
		t.Error("version 2 has no trees")
	}
	if r, err := s.VolumeRootAt(vol.Volume, 0); err != nil || r.Gen != 1 || df199Head(t, s, made.Tree) != 1 {
		t.Fatalf("a refused request changed something: %v %v", r, err)
	}

	few := int64(5000) // a short range is copied: it would keep a whole chunk
	if res, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "part"}, []ComposeRange{{Source: &zero, Offset: 7, Length: &few}}, src); err != nil || res.Reused != 0 || res.Copied != few {
		t.Fatalf("%+v %v", res, err)
	}

	// The source is the root itself, as it was: the first half of a volume goes to its middle, a file into itself.
	half := int64(150_000)
	res, err := df199Into(cfg, tree, []ComposeRange{{Source: &zero, Offset: half}, {Source: &zero, Length: &half}}, ComposeSource{Tree: made.Tree, Path: "f"})
	mustOK(t, err)
	if e := df150Through(t, df199Reader(t, s, made.Tree))["f"]; res.Generation != 2 || e.data != string(body[half:])+string(body[:half]) {
		t.Fatalf("%+v", res)
	}
	_, err = df199Into(cfg, ComposeInto{Volume: vol.Volume, Offset: half, Expect: 1}, []ComposeRange{{Source: &zero, Offset: 4096, Length: &half}}, ComposeSource{Volume: vol.Volume})
	mustOK(t, err)
	rd, err := s.VolumeOpenReader(vol.Volume, 2)
	mustOK(t, err)
	got := make([]byte, half)
	_, err = rd.ReadAt(got, half)
	mustOK(t, err)
	mustOK(t, rd.Close())
	if !bytes.Equal(got, body[:half]) {
		t.Fatal("the volume did not take its own bytes")
	}

	// A writer that stays, such as a mount or an NBD client, and many that do not.
	was := composeWriterWait
	composeWriterWait = 20 * time.Millisecond
	w, err := s.FileTreeOpen(made.Tree, 0)
	mustOK(t, err)
	_, err = df199Into(cfg, tree, nil, src)
	df199Refused(t, err, "VolumeBusy")
	mustOK(t, w.Close())
	composeWriterWait = was
	var wg sync.WaitGroup
	for i := range 24 {
		wg.Go(func() {
			if _, err := df199Into(cfg, ComposeInto{Tree: made.Tree, Path: fmt.Sprint("w", i)}, nil, src); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if df199Head(t, s, made.Tree) != 26 {
		t.Fatalf("%d generations of 26", df199Head(t, s, made.Tree))
	}

	// A request that dies once its content is stored.
	for _, into := range []ComposeInto{tree, {Volume: vol.Volume}} {
		func() {
			defer func() {
				testHook = nil
				if recover() == nil {
					t.Error("no failure")
				}
			}()
			testHook = func(p string) {
				if p == hookComposeStored {
					panic("cut")
				}
			}
			s.Compose(context.Background(), ComposeRequest{Into: &into, Ranges: []ComposeRange{{Data: df150Bytes(rng, 100_000)}}})
		}()
	}
	tree.Expect = 26
	for _, into := range []ComposeInto{tree, {Volume: vol.Volume, Expect: 2}} {
		if _, err := df199Into(cfg, into, nil, src); err != nil {
			t.Fatal(err)
		}
	}
}

// TestDF199Woven: a file that a checkpoint keeps as strided runs of other chunks gives them to another tree, whole and in part.
func TestDF199Woven(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 6))
	s := df163Open(t, t.TempDir())
	src := df150Bytes(rng, 400_000)
	w := df150New(t, s)
	df150Put(t, w, "src", src)
	df150Commit(t, w)
	r := df199Reader(t, s, w.id)
	f, err := r.Open("src")
	mustOK(t, err)
	ext, err := f.refs(0, f.Info.Size)
	mustOK(t, err)
	first := slices.MaxFunc(ext, func(a, b ftExt) int { return cmp.Compare(a.n, b.n) })
	const run, stride = 3000, 4000
	rows := (first.n - run) / stride
	want := make([]byte, 0, rows*run)
	for i := range rows {
		at := first.start() + i*stride
		want = append(want, src[at:at+run]...)
	}
	e := ftExt{end: rows * run, n: rows * run, flags: ftWoven, weave: (&ftWeave{src: []ftSource{{first.sum, first.clen, 0, first.n}}, lanes: []ftLane{{run, stride, 0}}}).seal()}
	h := df150Open(t, w, "woven")
	mustOK(t, h.mapRange(0, e.n, []ftExt{e}))
	mustOK(t, h.Close())
	df150Commit(t, w)
	id := w.id
	mustOK(t, w.Close())
	off, n := int64(1234), int64(len(want))-3000
	made, _, err := df199Batch(s, "", FileTreeOp{Op: "compose", Path: "whole", From: &ComposeSource{Tree: id, Path: "woven"}},
		FileTreeOp{Op: "compose", Path: "part", Ranges: []RootRange{{Data: []byte("x")}, {From: &ComposeSource{Tree: id, Path: "woven"}, Offset: off, Length: &n}}})
	mustOK(t, err)
	to := made.Tree
	state := df150State{"": {typ: fs.ModeDir, mode: 0o755}, "whole": {mode: 0o644, first: "whole", data: string(want), nlink: 1},
		"part": {mode: 0o644, first: "part", data: "x" + string(want[off:off+n]), nlink: 1}}
	rd := df199Reader(t, s, to) // the reference reader of raw rows does not know patterns
	mustOK(t, rd.Check())
	if d := state.diff(df150Through(t, rd)); d != "" {
		t.Fatal(d)
	}
	root, err := s.FileTreeRootAt(to, 0)
	mustOK(t, err)
	if !root.woven {
		t.Fatal("the root does not say that the tree has woven extents")
	}
}

// TestDF199Owner: below an owner's path only its roots are read and written, and a new tree or volume is its own.
func TestDF199Owner(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 7))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	for _, b := range []string{"mine", "other"} {
		mustOK(t, s.CreateBucket(b))
		_, err := s.PutObject(b, "k", df150Bytes(rng, 100_000), "", nil)
		mustOK(t, err)
	}
	mine, theirs := ComposeSource{Bucket: "mine", Key: "k"}, ComposeSource{Bucket: "other", Key: "k"}
	other, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, nil, theirs)
	mustOK(t, err)
	df184Do(t, s, OwnerRequest{Op: "create", Name: "team"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "team", Roots: []string{"bucket:mine"}})
	cfg.Endpoint += zeros3OwnerPrefix + "team"
	a, err := df199Into(cfg, ComposeInto{Tree: "new", Path: "f"}, nil, mine)
	mustOK(t, err)
	b, err := df199Into(cfg, ComposeInto{Volume: "new"}, nil, mine)
	mustOK(t, err)
	if s.ownerOf("tree", a.Tree) == nil || s.ownerOf("volume", b.Volume) == nil {
		t.Fatal("a new root has no owner")
	}
	for _, x := range []struct {
		into ComposeInto
		src  ComposeSource
		code string
	}{
		{ComposeInto{Tree: other.Tree, Path: "g"}, mine, "NoSuchTree"},
		{ComposeInto{Tree: a.Tree, Path: "g"}, theirs, "NoSuchSource"},
		{ComposeInto{Tree: a.Tree, Path: "g"}, ComposeSource{Bucket: "other"}, "NoSuchSource"},
		{ComposeInto{Tree: a.Tree, Path: "g"}, ComposeSource{Tree: other.Tree}, "NoSuchTree"},
		{ComposeInto{Volume: b.Volume}, theirs, "NoSuchSource"},
	} {
		_, err := df199Into(cfg, x.into, nil, x.src)
		df199Refused(t, err, x.code)
	}
}

// TestDF199BesideMaintenance: requests that name chunks of objects which are deleted at the same time, while passes delete whatever nothing
// names: what was acknowledged is there.
func TestDF199BesideMaintenance(t *testing.T) {
	// The stand-in gc of the retire-everything hook runs in the middle of other requests (DF82's note); passes wait for them, which is what is tested.
	g1CDCSpecific(t, "collection beside writers")
	rng := rand.New(rand.NewPCG(199, 8))
	dir := t.TempDir()
	s := df163Open(t, dir)
	cfg := df145Serve(t, s)
	made, _, err := df199Batch(s, "")
	mustOK(t, err)
	id := made.Tree
	mustOK(t, s.CreateBucket("b"))
	want := df150State{"": {typ: fs.ModeDir, mode: 0o755}}
	var mu sync.Mutex
	var bodies [][]byte
	for range 24 {
		bodies = append(bodies, df150Bytes(rng, 60_000+rng.IntN(300_000)))
	}
	stop, passes := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(passes)
		for zero := 0; ; {
			select {
			case <-stop:
				return
			default:
			}
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			if err == nil {
				s.ApplyHistoryPrune(&res)
			}
			s.sealSegments()
			if _, err := s.maintainOnline(context.Background(), b4Opts()); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	var wg sync.WaitGroup
	for k := range 4 {
		wg.Go(func() {
			for i := k; i < len(bodies); i += 4 {
				key := fmt.Sprint("o", i)
				_, err := s.PutObject("b", key, bodies[i], "", nil)
				if err == nil {
					_, err = df199Into(cfg, ComposeInto{Tree: id, Path: key}, nil, ComposeSource{Bucket: "b", Key: key})
				}
				if err == nil {
					err = s.DeleteObject("b", key)
				}
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				want[key] = df150Entry{mode: 0o644, first: key, data: string(bodies[i]), nlink: 1}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	close(stop)
	<-passes
	df199Settle(t, s)
	df150Exact(t, s, id, df199Head(t, s, id), want)
	mustOK(t, s.Close())
	b4Verify(t, dir, nil)
}

// TestDF199Retired: objects that the optimizer keeps as deltas, without chunks of their own, are read and stored again where they go; a tree or volume
// never names a chunk that is not there.
func TestDF199Retired(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 9))
	dir := t.TempDir()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	base := make([]byte, 900_000)
	for i := range base {
		base[i] = byte(rng.Uint32() % 7)
	}
	want := df150State{"": {typ: fs.ModeDir, mode: 0o755}}
	for i := range 6 {
		v := slices.Clone(base)
		for range 20 {
			v[rng.IntN(len(v))] = byte(rng.Uint32())
		}
		k := fmt.Sprint("o", i)
		_, err := s.PutObject("b", k, v, "", nil)
		mustOK(t, err)
		want[k] = df150Entry{mode: 0o644, nlink: 1, first: k, data: string(v)}
	}
	_, err := s.AuthorityOptimize(context.Background(), OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", MaxDepth: 2, AllowDelta: true, AllowRep: true, Apply: true}})
	mustOK(t, err)
	df199Settle(t, s)
	r, x, err := df199Batch(s, "", FileTreeOp{Op: "compose", From: &ComposeSource{Bucket: "b"}})
	mustOK(t, err)
	if x.copied < int64(len(base)) {
		t.Fatalf("%d bytes were copied: no object is without its chunks, the test shows nothing", x.copied)
	}
	df150Exact(t, s, r.Tree, 1, want)
	for k, e := range want {
		if e.typ != 0 {
			continue
		}
		res, err := s.Compose(context.Background(), ComposeRequest{Into: &ComposeInto{Volume: "new"}, Sources: []ComposeSource{{Bucket: "b", Key: k}}})
		mustOK(t, err)
		rd, err := s.VolumeOpenReader(res.Volume, 0)
		mustOK(t, err)
		got := make([]byte, len(e.data))
		_, err = rd.ReadAt(got, 0)
		mustOK(t, err)
		mustOK(t, rd.Close())
		if string(got) != e.data {
			t.Fatalf("the volume of %s is another", k)
		}
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, nil)
}
