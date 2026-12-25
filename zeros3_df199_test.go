package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// df199Client serves the store and returns a client of its trees.
func df199Client(t *testing.T, cfg syncClientConfig) *treeClient {
	t.Helper()
	c, err := newTreeClient(cfg, 0)
	mustOK(t, err)
	return c
}

func df199New(t *testing.T, c *treeClient, ops ...FileTreeOp) string {
	t.Helper()
	res, err := c.edit(&TreeEdit{Tree: newUUIDv7(), New: true, Ops: ops})
	mustOK(t, err)
	if res.Status != "committed" || res.Generation != 1 {
		t.Fatalf("a new tree: %+v", res)
	}
	return res.Tree
}

// refused runs fn and checks the code of its refusal.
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

// TestDF199Sources: files made of random ranges of every kind of source, of literals, zeros and sent chunks, in several requests that
// put, write over and append, hold the bytes that a model of them says, by the raw rows too; large ranges are named and not
// stored. With every source deleted and collected the tree still has them.
func TestDF199Sources(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 1))
	dir := t.TempDir()
	s := df163Open(t, dir)
	x := df163Make(t, s, rng)
	cfg := df145Serve(t, s)
	c := df199Client(t, cfg)
	sent := df150Bytes(rng, 700_000)
	name := filepath.Join(t.TempDir(), "sent")
	mustOK(t, os.WriteFile(name, sent, 0o600))
	var up FileTreeOp
	_, err := c.local(&up, name, nil)
	mustOK(t, err)

	ranges := func(n int) (out []TreeRange, want []byte) {
		out = []TreeRange{}
		req, _ := x.recipe(rng, n)
		for _, r := range req.Ranges {
			y := TreeRange{Offset: r.Offset, Length: r.Length, Data: r.Data, Zeros: r.Zeros}
			switch {
			case r.Source != nil:
				y.From = &x.src[*r.Source]
				b := x.want[*r.Source][r.Offset:]
				if r.Length != nil {
					b = b[:*r.Length]
				}
				want = append(want, b...)
			case r.Data != nil:
				want = append(want, r.Data...)
			default:
				want = append(want, make([]byte, r.Zeros)...)
			}
			out = append(out, y)
		}
		if rng.IntN(3) == 0 {
			out, want = append(out, up.Ranges...), append(want, sent...)
		}
		return out, want
	}
	model := map[string][]byte{}
	id := df199New(t, c)
	named := int64(0)
	for round := range 12 {
		var ops []FileTreeOp
		for range 1 + rng.IntN(4) {
			path := fmt.Sprint("f", rng.IntN(5))
			r, b := ranges(1 + rng.IntN(6))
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
				ops = append(ops, FileTreeOp{Op: "put", Path: path, Ranges: r, SHA256: hex.EncodeToString(sum[:]), Mode: "0640"})
				model[path] = b
			}
		}
		res, err := c.edit(&TreeEdit{Tree: id, Expect: uint64(round + 1), Ops: ops})
		mustOK(t, err)
		if res.Generation != uint64(round+2) {
			t.Fatalf("round %d: %+v", round, res)
		}
		named += res.Named
	}
	want := df150State{"": {typ: fs.ModeDir, mode: 0o755}}
	for path, b := range model {
		want[path] = df150Entry{mode: 0o640, first: path, data: string(b), nlink: 1}
	}
	df150Exact(t, s, id, df199Head(t, s, id), want)
	if named < 4<<20 {
		t.Fatalf("only %d bytes were named", named)
	}

	// One large object costs a few rows, and an object that is gone from a tree's view is not missed.
	before := x.want[0]
	res, err := c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "copy", Path: "big", From: &x.src[0]}}})
	mustOK(t, err)
	if res.Stored.BlockBytes != 0 || res.Named != int64(len(before)) || res.Copied != 0 || len(res.Sources) != 1 || res.Sources[0].Size != int64(len(before)) {
		t.Fatalf("a copy of an object: %+v %+v", res, res.Stored)
	}
	want["big"] = df150Entry{mode: 0o644, first: "big", data: string(before), nlink: 1}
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
	mustOK(t, s.Close())
	b4Verify(t, dir, nil)
}

// TestDF199Copies: a prefix of a bucket or snapshot becomes the files that `snapshot export` writes, and a directory of a tree, also of
// an older generation of the same one, comes with links and attributes. What is there is not overwritten unasked.
func TestDF199Copies(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 2))
	s := df163Open(t, t.TempDir())
	c := df199Client(t, df145Serve(t, s))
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
	id := df199New(t, c, FileTreeOp{Op: "copy", Path: "", From: &ComposeSource{Snapshot: snap, Prefix: "p/"}})
	df150Exact(t, s, id, 1, want)
	_, err = c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "copy", Path: "", From: &ComposeSource{Bucket: "b", Prefix: "p"}, All: true}}})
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
	_, err = c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "mkdir", Path: "z"}, {Op: "copy", Path: "z/q", From: &ComposeSource{Bucket: "b", Prefix: "q/"}}}})
	df199Refused(t, err, "KeysAreNotFiles")

	// A tree with links and odd names, then a directory of its older generation beside the new state.
	bad := "raw \xff name"
	res, err := c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{
		{Op: "link", Path: "d0/é 6", To: "d1/hard"}, {Op: "symlink", Target: "../d0", Path: "d1/soft"}, {Op: "mkdir", Path: "d1/sub", Mode: "0711"},
		{Op: "put", RawPath: []byte("d1/" + bad), Data: []byte("odd"), Mtime: "2001-02-03T04:05:06.000000007Z"}, {Op: "link", RawPath: []byte("d1/" + bad), To: "d1/even"},
		{Op: "setattr", Path: "d1", Mode: "0750", Mtime: "2002-02-03T04:05:06Z"}}})
	mustOK(t, err)
	_, err = c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "remove", Path: "d1", All: true}, {Op: "mkdir", Path: "old"}}})
	mustOK(t, err)
	from := &ComposeSource{Tree: id, Generation: res.Generation, Path: "d1"}
	res, err = c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "copy", Path: "old", From: from}}})
	mustOK(t, err)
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
		op   FileTreeOp
		code string
	}{
		{FileTreeOp{Op: "copy", Path: "old", From: from}, "PathExists"},
		{FileTreeOp{Op: "copy", Path: "old/hard", From: &ComposeSource{Bucket: "b", Key: "q/x"}}, "PathExists"},
		{FileTreeOp{Op: "copy", Path: "new", From: &ComposeSource{Bucket: "b", Key: "none"}}, "NoSuchSource"},
		{FileTreeOp{Op: "copy", Path: "new", From: &ComposeSource{Bucket: "b", Prefix: "none/"}}, "NoSuchSource"},
		{FileTreeOp{Op: "copy", Path: "new", From: &ComposeSource{Bucket: "b", Key: "q/x", ETag: "0"}}, "SourceChanged"},
		{FileTreeOp{Op: "copy", Path: "new", From: &ComposeSource{Tree: id, Path: "none"}}, "NoSuchPath"},
		{FileTreeOp{Op: "copy", Path: "new", From: &ComposeSource{Tree: id, Commitment: strings.Repeat("00", 32)}}, "SourceChanged"},
		{FileTreeOp{Op: "copy", Path: "no/new", From: from}, "NoSuchPath"},
		{FileTreeOp{Op: "copy", Path: "new"}, "InvalidArgument"},
	} {
		_, err := c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "mkdir", Path: "never"}, x.op}})
		df199Refused(t, err, x.code)
	}
	if r, err := s.FileTreeRootAt(id, 0); err != nil || r.Gen != res.Generation {
		t.Fatalf("a refused request changed the tree: %v %v", r, err)
	}
}

// df199Change makes a random change in a host directory.
func df199Change(t *testing.T, rng *rand.Rand, dir string, step int) {
	t.Helper()
	var all []string
	mustOK(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && p != dir {
			all = append(all, p)
		}
		return err
	}))
	pick := func() string {
		if len(all) == 0 {
			return dir
		}
		return all[rng.IntN(len(all))]
	}
	place := func() string {
		p := pick()
		if fi, err := os.Lstat(p); err != nil || !fi.IsDir() {
			p = filepath.Dir(p)
		}
		return filepath.Join(p, fmt.Sprintf("n%d-%d%s", step, rng.IntN(1000), []string{"", " x", "\xfe", "ü"}[rng.IntN(4)]))
	}
	p := place()
	switch rng.IntN(11) {
	case 0, 1, 2:
		mustOK(t, os.WriteFile(p, df150Payload(rng, []int{0, 5, 2048, 2049, 50_000, 700_000}[rng.IntN(6)]), 0o644))
	case 3:
		mustOK(t, os.Mkdir(p, 0o755))
	case 4:
		mustOK(t, os.Symlink("to "+filepath.Base(p), p))
	case 5: // sparse
		f, err := os.Create(p)
		mustOK(t, err)
		_, err = f.WriteAt(df150Bytes(rng, 30_000), 1<<20+int64(rng.IntN(9000)))
		mustOK(t, err)
		mustOK(t, f.Truncate(3<<20))
		mustOK(t, f.Close())
	case 6, 7: // edit in place
		if q := pick(); q != dir {
			if fi, err := os.Lstat(q); err == nil && fi.Mode().IsRegular() {
				f, err := os.OpenFile(q, os.O_RDWR, 0)
				mustOK(t, err)
				_, err = f.WriteAt(df150Bytes(rng, 100), rng.Int64N(fi.Size()+1))
				mustOK(t, err)
				mustOK(t, f.Close())
			}
		}
	case 8:
		if q := pick(); q != dir {
			if fi, err := os.Lstat(q); err == nil && fi.Mode().IsRegular() {
				mustOK(t, os.Link(q, p))
			} else if err == nil && !strings.HasPrefix(p, q) {
				mustOK(t, os.Rename(q, p))
			}
		}
	case 9: // another type under the name
		if q := pick(); q != dir && rng.IntN(2) == 0 {
			mustOK(t, os.RemoveAll(q))
			if rng.IntN(2) == 0 {
				mustOK(t, os.Mkdir(q, 0o700))
			} else {
				mustOK(t, os.WriteFile(q, []byte("now a file"), 0o600))
			}
		}
	case 10:
		if q := pick(); q != dir {
			if fi, err := os.Lstat(q); err == nil && fi.Mode()&fs.ModeSymlink == 0 {
				mustOK(t, os.Chmod(q, fs.FileMode(0o700+rng.IntN(64))))
			} else if err == nil {
				mustOK(t, os.Remove(q))
			}
		}
	}
}

// TestDF199Sync: a directory that is synchronized through a server and one synchronized into an open store give trees with the same
// digest, which covers names, links, attributes, holes and bytes, after every change; the counts agree. Nothing to do costs no request.
func TestDF199Sync(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 3))
	dir := t.TempDir()
	a, b := OpenStoreT(t, t.TempDir()), df163Open(t, t.TempDir())
	c := df199Client(t, df145Serve(t, b))
	w := df150New(t, a)
	wa := func(opt FileTreeSyncOptions, path string) (FileTreeSyncResult, *FileTreeRoot) {
		res, err := w.SyncDir(dir, path, opt)
		mustOK(t, err)
		return res, df150Commit(t, w)
	}
	wa(FileTreeSyncOptions{}, "")
	res, err := c.syncDir(dir, newUUIDv7(), "", FileTreeSyncOptions{}, 0, 0, true)
	mustOK(t, err)
	id := res.Tree
	digest := func(s *Store, id string) [32]byte {
		r, err := s.FileTreeOpenReader(id, 0)
		mustOK(t, err)
		defer r.Close()
		mustOK(t, r.Check())
		sum, err := r.Digest()
		mustOK(t, err)
		return sum
	}
	for step := range 60 {
		for range 1 + rng.IntN(6) {
			df199Change(t, rng, dir, step)
		}
		opt := FileTreeSyncOptions{Checksum: rng.IntN(5) == 0}
		want, r := wa(opt, "")
		c.sent = TreeSent{}
		got, err := c.syncDir(dir, id, "", opt, 0, 2, false)
		mustOK(t, err)
		if fmt.Sprint(got.Sync) != fmt.Sprint(want) {
			t.Fatalf("step %d: through the server %+v, into the store %+v", step, got.Sync, want)
		}
		if digest(a, r.Tree) != digest(b, id) {
			x, _ := a.FileTreeOpenReader(r.Tree, 0)
			y, _ := b.FileTreeOpenReader(id, 0)
			t.Fatalf("step %d: another tree\n%s", step, df150Through(t, x).diff(df150Through(t, y)))
		}
		c.sent = TreeSent{}
		if got, err = c.syncDir(dir, id, "", FileTreeSyncOptions{}, 0, 0, false); err != nil || got.Status != "unchanged" || c.sent.Rounds != 0 {
			t.Fatalf("step %d: again: %+v %v", step, got, err)
		}
	}
	// Into a directory that is not there yet, and from a store that has collected what it was sent before the request.
	wa(FileTreeSyncOptions{}, "in/side")
	_, err = c.syncDir(dir, id, "/in//side/", FileTreeSyncOptions{}, 0, 0, false)
	mustOK(t, err)
	st, dt := df150Through(t, df199Reader(t, a, w.id)), df150Through(t, df199Reader(t, b, id))
	if d := st.diff(dt); d != "" {
		t.Fatal(d)
	}
}

func df199Head(t *testing.T, s *Store, id string) uint64 {
	t.Helper()
	r, err := s.FileTreeRootAt(id, 0)
	mustOK(t, err)
	return r.Gen
}

func df199Reader(t *testing.T, s *Store, id string) *FileTreeReader {
	t.Helper()
	r, err := s.FileTreeOpenReader(id, 0)
	mustOK(t, err)
	t.Cleanup(func() { r.Close() })
	return r
}

// TestDF199Requests: a request is applied once however often it arrives, all or none, against the generation it names; chunks that are
// missing, or were collected before the request came, are asked for; other processes and other bodies do not get a request's reply.
func TestDF199Requests(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 4))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	c := df199Client(t, cfg)
	id := df199New(t, c, FileTreeOp{Op: "put", Path: "log", Data: []byte("a")})
	head := func() uint64 { return df199Head(t, s, id) }
	post := func(token, epoch, body string) (res TreeEditResult, err error) {
		_, data, err := c.call(http.MethodPost, url.Values{"request": {token}, "epoch": {epoch}}, []byte(body))
		if err == nil {
			err = json.Unmarshal(data, &res)
		}
		return res, err
	}
	add := fmt.Sprintf(`{"tree_version":1,"tree":%q,"ops":[{"op":"append","path":"log","text":"b"}]}`, id)
	token, epoch := newUUIDv7(), c.d.TreeEditEpoch
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if res, err := post(token, epoch, add); err != nil || res.Generation != 2 || res.Status != "committed" {
				t.Errorf("%+v %v", res, err)
			}
		})
	}
	wg.Wait()
	if head() != 2 {
		t.Fatalf("applied %d times", head()-1)
	}
	_, err := post(token, epoch, strings.Replace(add, `"b"`, `"c"`, 1))
	df199Refused(t, err, "IdempotencyParameterMismatch")
	_, err = post(token, newUUIDv7(), add)
	df199Refused(t, err, "OutcomeUnknown")

	one, zero := int64(1), int64(0)
	for _, x := range []struct {
		e    TreeEdit
		code string
	}{
		{TreeEdit{Tree: id, Expect: 1}, "VolumeConflict"},
		{TreeEdit{Tree: id, New: true}, "VolumeConflict"},
		{TreeEdit{Tree: newUUIDv7()}, "NoSuchTree"},
		{TreeEdit{Tree: "x"}, "InvalidArgument"},
		{TreeEdit{Fork: &ComposeSource{Tree: id, Path: "log"}}, "InvalidArgument"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "write", Path: "log", File: "/etc/passwd"}}}, "InvalidArgument"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "put", Path: "log", Data: []byte("x"), SHA256: strings.Repeat("00", 32)}}}, "ResultMismatch"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "remove", Path: "none"}}}, "NoSuchPath"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "mkdir", Path: "log"}}}, "PathExists"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "mkdir", Path: "../x"}}}, "InvalidArgument"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "put", Path: "y", Ranges: []TreeRange{{Chunk: strings.Repeat("0", 64)}}}}}, "InvalidArgument"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "put", Path: "y", Ranges: []TreeRange{{Data: []byte("x"), Zeros: 1}}}}}, "InvalidArgument"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "put", Path: "y", Ranges: []TreeRange{{From: &ComposeSource{Tree: id, Path: "log"}, Offset: 3, Length: &zero}}}}}, "InvalidArgument"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "put", Path: "y", Ranges: []TreeRange{{From: &ComposeSource{Tree: id, Path: "log"}, Offset: 2, Length: &one}}}}}, "InvalidArgument"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "write", Path: "y", Offset: ftMaxFile, Ranges: []TreeRange{{Zeros: 1 << 40}}}}}, "InvalidArgument"},
	} {
		x.e.Ops = append([]FileTreeOp{{Op: "mkdir", Path: "never"}}, x.e.Ops...)
		if x.e.Fork != nil {
			x.e.Ops = nil
		}
		_, err := c.edit(&x.e)
		df199Refused(t, err, x.code)
	}
	if head() != 2 {
		t.Fatal("a refused request changed the tree")
	}
	if res, err := c.edit(&TreeEdit{Tree: id}); err != nil || res.Status != "unchanged" || res.Generation != 2 {
		t.Fatalf("an empty change: %+v %v", res, err)
	}

	// Content that is sent, and lost to maintenance before the request that names it.
	body := df150Bytes(rng, 600_000)
	name := filepath.Join(t.TempDir(), "f")
	mustOK(t, os.WriteFile(name, body, 0o600))
	put := FileTreeOp{Op: "put", Path: "sent"}
	_, err = c.local(&put, name, nil)
	mustOK(t, err)
	e := &TreeEdit{Tree: id, Ops: []FileTreeOp{put}, Version: 1}
	raw, err := json.Marshal(e)
	mustOK(t, err)
	res, err := post(newUUIDv7(), epoch, string(raw))
	mustOK(t, err)
	if res.Status != "missing" || len(res.Missing) != len(put.Ranges) || head() != 2 {
		t.Fatalf("%+v", res)
	}
	mustOK(t, c.send(res.Missing))
	dir := s.root
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	df199Settle(t, s)
	at := c.at
	cfg = df145Serve(t, s)
	c = df199Client(t, cfg)
	c.at = at
	_, err = post(newUUIDv7(), epoch, string(raw))
	df199Refused(t, err, "OutcomeUnknown") // the store was opened again
	c.sent = TreeSent{}
	if res, err = c.edit(e); err != nil || res.Generation != 3 || c.sent.Rounds != 2 {
		t.Fatalf("%+v %+v %v", res, c.sent, err)
	}
	c.sent = TreeSent{} // now it is there
	put.Path = "twice"
	if _, err = c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{put}}); err != nil || c.sent.Rounds != 1 || c.sent.Bytes != 0 {
		t.Fatalf("%+v %v", c.sent, err)
	}

	// A writer that stays, such as a mount.
	was := treeWriterWait
	treeWriterWait = 20 * time.Millisecond
	w, err := s.FileTreeOpen(id, 0)
	mustOK(t, err)
	_, err = c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "mkdir", Path: "never"}}})
	df199Refused(t, err, "VolumeBusy")
	mustOK(t, w.Close())
	treeWriterWait = was

	// Many writers of one tree; none is lost.
	from := head()
	for i := range 6 {
		wg.Go(func() {
			d := df199Client(t, cfg)
			for j := range 5 {
				if _, err := d.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "mkdir", Path: fmt.Sprintf("w%d-%d", i, j)}}}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	if head() != from+30 {
		t.Fatalf("%d generations of 30", head()-from)
	}
	res, err = c.edit(&TreeEdit{Tree: id, Keep: 1})
	if gens, _ := s.FileTreeGenerations(id); err != nil || len(gens) != 1 {
		t.Fatalf("%v %v", gens, err)
	}
	fork, err := c.edit(&TreeEdit{Fork: &ComposeSource{Tree: id}})
	mustOK(t, err)
	if st := df150Through(t, df199Reader(t, s, fork.Tree)); st["sent"].data != string(body) {
		t.Fatal("the fork has something else")
	}
}

// TestDF199Failure: a request that fails after its content was stored, and a commit that fails, leave the last generation, and the next
// request goes on from there.
func TestDF199Failure(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df199Client(t, df145Serve(t, s))
	id := df199New(t, c, FileTreeOp{Op: "put", Path: "f", Data: []byte("one")})
	testHook = func(p string) {
		if p == hookTreeApplied {
			panic(http.ErrAbortHandler)
		}
	}
	defer func() { testHook = nil }()
	if _, err := c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "put", Path: "f", Data: []byte("two")}}}); err == nil {
		t.Fatal("no failure")
	}
	testHook = nil
	df150Exact(t, s, id, 1, df150State{"": {typ: fs.ModeDir, mode: 0o755}, "f": {mode: 0o644, first: "f", data: "one", nlink: 1}})
	res, err := c.edit(&TreeEdit{Tree: id, Expect: 1, Ops: []FileTreeOp{{Op: "put", Path: "f", Data: []byte("three")}}})
	if err != nil || res.Generation != 2 {
		t.Fatalf("%+v %v", res, err)
	}
}

// TestDF199Commands: every command that a server takes prints and leaves what the same command does on a closed store.
func TestDF199Commands(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 5))
	at := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	ftNow = func() time.Time { return at }
	defer func() { ftNow = time.Now }()
	body := df150Bytes(rng, 200_000)
	dir, copied := t.TempDir(), filepath.Join(t.TempDir(), "copy")
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "k/one", body, "", nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	mustOK(t, os.CopyFS(copied, os.DirFS(dir)))
	a, b := OpenStoreT(t, dir), df163Open(t, copied)
	c := df199Client(t, df145Serve(t, b))
	name := filepath.Join(t.TempDir(), "file")
	mustOK(t, os.WriteFile(name, body[1000:], 0o600))
	var ida, idb string
	run := func(in string, args ...string) (x, y string, errx, erry error) {
		t.Helper()
		f := treeArgs{}
		cmd := args[0]
		args = args[1:]
		for len(args) > 0 && strings.HasPrefix(args[0], "-") {
			k, v, _ := strings.Cut(args[0][1:], "=")
			switch k {
			case "r":
				f.op.All = true
			case "p":
				f.all = true
			case "mode":
				f.op.Mode = v
			case "offset":
				mustOK(t, f.off.Set(v))
			case "length":
				mustOK(t, f.length.Set(v))
			case "size":
				mustOK(t, f.size.Set(v))
				f.sized = true
			case "gen":
				fmt.Sscan(v, &f.gen)
			}
			args = args[1:]
		}
		with := func(id string) (out []string) {
			for _, a := range args {
				out = append(out, strings.ReplaceAll(a, "TREE", id))
			}
			return out
		}
		var p, q bytes.Buffer
		errx = a.treeCommand(cmd, with(ida), f, strings.NewReader(in), &p)
		erry = c.command(cmd, with(idb), f, strings.NewReader(in), &q)
		return p.String(), q.String(), errx, erry
	}
	x, y, e1, e2 := run("", "create")
	mustOK(t, errors.Join(e1, e2))
	var r struct{ Tree string }
	mustOK(t, json.Unmarshal([]byte(x), &r))
	ida = r.Tree
	mustOK(t, json.Unmarshal([]byte(y), &r))
	idb = r.Tree
	for _, l := range [][]string{
		{"abc", "write", "-mode=0600", "TREE", "w"}, {"XY", "write", "-offset=1", "TREE", "w"}, {string(body), "append", "TREE", "w"}, {"", "put", name, "TREE", "p"},
		{"", "mkdir", "-p", "TREE", "d/e/f"}, {"", "copy", "TREE", "s3://b/k/one", "d/one"}, {"", "copy", "TREE", "s3://b/k/", "d/all"}, {"", "copy", "TREE", "s3://b/k/one#10+40000", "d/part"},
		{"", "copy", "-r", "TREE", "tree:TREE@4/w", "d/part"}, {"", "ln", "TREE", "p", "d/p"}, {"", "symlink", "TREE", "a/b", "d/s"}, {"", "clone", "TREE", "p", "c"},
		{"", "punch", "-offset=100000", "-length=70000", "TREE", "c"}, {"", "truncate", "-size=150000", "TREE", "c"}, {"", "mv", "TREE", "d/e", "g"}, {"", "rm", "-r", "TREE", "g"},
		{"", "setattr", "-mode=0400", "TREE", "p"},
		{`{"op":"mkdir","path":"batch"} {"op":"put","path":"batch/f","file":"` + name + `"} {"op":"append","path":"batch/f","ranges":[{"from":{"bucket":"b","key":"k/one"}},{"zeros":9}]}`, "batch", "TREE"},
		{"", "rm", "TREE", "none"}, {"", "mkdir", "TREE", "p/q"}, {"", "ls", "TREE", "d"}, {"", "find", "TREE"}, {"", "find", "-gen=5", "TREE"}, {"", "stat", "TREE", "p"}, {"", "stat", "TREE", "none"},
		{"", "generations", "TREE"}, {"", "extents", "TREE", "batch/f"}, {"", "cat", "TREE", "batch/f"}, {"", "cat", "-offset=5", "-length=70001", "TREE", "w"}, {"", "cat", "-offset=199990", "-gen=3", "TREE", "w"},
		{"", "cat", "-offset=99999999", "TREE", "w"},
	} {
		x, y, e1, e2 := run(l[0], l[1:]...)
		if (e1 == nil) != (e2 == nil) {
			t.Fatalf("%q: %v here, %v through the server", l[1:], e1, e2)
		}
		if treeViews[l[1]] || l[1] == "cat" {
			if x != y {
				t.Fatalf("%q prints\n%.600s\nand through the server\n%.600s", l[1:], x, y)
			}
		}
	}
	t.Run("state", func(t *testing.T) {
		if d := df150Through(t, df199Reader(t, a, ida)).diff(df150Through(t, df199Reader(t, b, idb))); d != "" {
			t.Fatal(d)
		}
	})
	ra, _ := a.FileTreeRootAt(ida, 0)
	rb, _ := b.FileTreeRootAt(idb, 0)
	if ra.Gen != rb.Gen || ra.Counts != rb.Counts || ra.Gen != 19 {
		t.Fatalf("%+v and %+v", ra, rb)
	}
	_, _, e1, e2 = run("", "delete", "TREE")
	mustOK(t, errors.Join(e1, e2))
	if _, err := b.FileTreeRootAt(idb, 0); !errors.Is(err, errNoSuchFileTree) {
		t.Fatal(err)
	}
}

// TestDF199Woven: a file that a checkpoint keeps as strided runs of other chunks gives them to another tree, whole and in part.
func TestDF199Woven(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 6))
	s := df163Open(t, t.TempDir())
	c := df199Client(t, df145Serve(t, s))
	src := df150Bytes(rng, 400_000)
	w := df150New(t, s)
	df150Put(t, w, "src", src)
	df150Commit(t, w)
	r := df199Reader(t, s, w.id)
	f, err := r.Open("src")
	mustOK(t, err)
	ext, err := f.refs(0, f.Info.Size)
	mustOK(t, err)
	first := ext[0]
	const run, stride = 3000, 4000
	rows := (first.n - run) / stride
	want := make([]byte, 0, rows*run)
	for i := range rows {
		want = append(want, src[i*stride:i*stride+run]...)
	}
	e := ftExt{end: rows * run, n: rows * run, flags: ftWoven, weave: (&ftWeave{src: []ftSource{{first.sum, first.clen, 0, first.n}}, lanes: []ftLane{{run, stride, 0}}}).seal()}
	h := df150Open(t, w, "woven")
	mustOK(t, h.mapRange(0, e.n, []ftExt{e}))
	mustOK(t, h.Close())
	df150Commit(t, w)
	id := w.id
	mustOK(t, w.Close())
	off, n := int64(1234), int64(len(want))-3000
	to := df199New(t, c, FileTreeOp{Op: "copy", Path: "whole", From: &ComposeSource{Tree: id, Path: "woven"}},
		FileTreeOp{Op: "put", Path: "part", Ranges: []TreeRange{{Data: []byte("x")}, {From: &ComposeSource{Tree: id, Path: "woven"}, Offset: off, Length: &n}}})
	df150Exact(t, s, to, 1, df150State{"": {typ: fs.ModeDir, mode: 0o755}, "whole": {mode: 0o644, first: "whole", data: string(want), nlink: 1},
		"part": {mode: 0o644, first: "part", data: "x" + string(want[off:off+n]), nlink: 1}})
	root, err := s.FileTreeRootAt(to, 0)
	mustOK(t, err)
	if !root.woven {
		t.Fatal("the root does not say that the tree has woven extents")
	}
}

// TestDF199Owner: below an owner's path only its roots are read and written, a new tree is its own, and content is not named by digest.
func TestDF199Owner(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 7))
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	all := df199Client(t, cfg)
	for _, b := range []string{"mine", "other"} {
		mustOK(t, s.CreateBucket(b))
		_, err := s.PutObject(b, "k", df150Bytes(rng, 100_000), "", nil)
		mustOK(t, err)
	}
	other := df199New(t, all, FileTreeOp{Op: "copy", Path: "f", From: &ComposeSource{Bucket: "other", Key: "k"}})
	df184Do(t, s, OwnerRequest{Op: "create", Name: "team"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "team", Roots: []string{"bucket:mine"}})
	cfg.Endpoint += zeros3OwnerPrefix + "team"
	c := df199Client(t, cfg)
	id := df199New(t, c, FileTreeOp{Op: "copy", Path: "f", From: &ComposeSource{Bucket: "mine", Key: "k"}})
	if x := s.ownerOf("tree", id); x == nil {
		t.Fatal("the new tree has no owner")
	}
	n := int64(1)
	for _, x := range []struct {
		e    TreeEdit
		code string
	}{
		{TreeEdit{Tree: other, Ops: []FileTreeOp{{Op: "mkdir", Path: "d"}}}, "NoSuchTree"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "copy", Path: "g", From: &ComposeSource{Bucket: "other", Key: "k"}}}}, "NoSuchSource"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "copy", Path: "g", From: &ComposeSource{Bucket: "other"}}}}, "NoSuchSource"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "put", Path: "g", Ranges: []TreeRange{{From: &ComposeSource{Tree: other, Path: "f"}}}}}}, "NoSuchTree"},
		{TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "put", Path: "g", Ranges: []TreeRange{{Chunk: strings.Repeat("ab", 32), Length: &n}}}}}, "InvalidArgument"},
		{TreeEdit{Fork: &ComposeSource{Tree: other}}, "InvalidArgument"},
	} {
		_, err := c.edit(&x.e)
		df199Refused(t, err, x.code)
	}
	_, _, err := c.call(http.MethodGet, url.Values{"view": {"find"}, "tree": {other}}, nil)
	df199Refused(t, err, "NoSuchTree")
	_, _, err = c.call(http.MethodDelete, url.Values{"tree": {other}}, nil)
	df199Refused(t, err, "NoSuchTree")
	_, data, err := c.call(http.MethodGet, url.Values{}, nil)
	if mustOK(t, err); strings.Contains(string(data), other) || !strings.Contains(string(data), id) {
		t.Fatalf("the list: %s", data)
	}
}

// TestDF199BesideMaintenance: requests that name chunks of objects which are deleted at the same time, while passes delete whatever nothing
// names: what was acknowledged is there.
func TestDF199BesideMaintenance(t *testing.T) {
	rng := rand.New(rand.NewPCG(199, 8))
	dir := t.TempDir()
	s := df163Open(t, dir)
	cfg := df145Serve(t, s)
	id := df199New(t, df199Client(t, cfg))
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
			c := df199Client(t, cfg)
			for i := k; i < len(bodies); i += 4 {
				key := fmt.Sprint("o", i)
				_, err := s.PutObject("b", key, bodies[i], "", nil)
				if err == nil {
					_, err = c.edit(&TreeEdit{Tree: id, Ops: []FileTreeOp{{Op: "copy", Path: key, From: &ComposeSource{Bucket: "b", Key: key}}}})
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
