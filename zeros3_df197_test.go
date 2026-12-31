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
	"maps"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df197Attrs compares what df150State leaves out: owners and times.
func df197Attrs(t *testing.T, s *Store, id string, gen uint64, dir string) {
	t.Helper()
	r, err := s.FileTreeOpenReader(id, gen)
	mustOK(t, err)
	defer r.Close()
	mustOK(t, r.Walk("", func(i FileTreeInfo) error {
		fi, err := os.Lstat(filepath.Join(dir, i.Path))
		if err != nil {
			return err
		}
		st := fi.Sys().(*syscall.Stat_t)
		if !i.Mtime.Equal(fi.ModTime()) || i.UID != st.Uid || i.GID != st.Gid {
			return fmt.Errorf("%q: %v %d:%d, on the host %v %d:%d", i.Path, i.Mtime, i.UID, i.GID, fi.ModTime(), st.Uid, st.Gid)
		}
		return nil
	}))
}

// df197Host changes a directory at random.
type df197Host struct {
	t    *testing.T
	rng  *rand.Rand
	dir  string
	n    int
	pool [][]byte
}

func (h *df197Host) paths(want fs.FileMode) (out []string) {
	mustOK(h.t, filepath.WalkDir(h.dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type() == want {
			out = append(out, p)
		}
		return err
	}))
	return out
}

func (h *df197Host) name() string {
	dirs := h.paths(fs.ModeDir)
	h.n++
	n := fmt.Sprint("n", h.n)
	if h.rng.IntN(12) == 0 {
		n = string([]byte{'\xff', '\xfe', byte('0' + h.n%10), byte('0' + h.n/10%10), '\n', '<'}) // no UTF-8
	}
	return filepath.Join(dirs[h.rng.IntN(len(dirs))], n)
}

func (h *df197Host) bytes() []byte {
	if len(h.pool) > 0 && h.rng.IntN(4) == 0 {
		return h.pool[h.rng.IntN(len(h.pool))]
	}
	n := []int{0, 1, 700, 2 << 10, 2<<10 + 1, 20_000, 300_000, 1_500_000}[h.rng.IntN(8)]
	b := df150Payload(h.rng, n)
	h.pool = append(h.pool, b)
	return b
}

func (h *df197Host) step() {
	files := h.paths(0)
	pick := func() string { return files[h.rng.IntN(len(files))] }
	op := h.rng.IntN(13)
	if len(files) == 0 {
		op = 0
	}
	switch op {
	case 0, 1, 2:
		mustOK(h.t, os.WriteFile(h.name(), h.bytes(), 0o600|fs.FileMode(h.rng.IntN(64))))
	case 3: // a range in place
		f, err := os.OpenFile(pick(), os.O_RDWR, 0)
		mustOK(h.t, err)
		b := df150Payload(h.rng, 1+h.rng.IntN(100_000))
		f.WriteAt(b, h.rng.Int64N(400_000))
		f.Close()
	case 4:
		f, err := os.OpenFile(pick(), os.O_WRONLY|os.O_APPEND, 0)
		mustOK(h.t, err)
		f.Write(df150Payload(h.rng, 1+h.rng.IntN(60_000)))
		f.Close()
	case 5:
		mustOK(h.t, os.Truncate(pick(), h.rng.Int64N(1<<21))) // often a long hole
	case 6:
		mustOK(h.t, os.Mkdir(h.name(), 0o755))
	case 7:
		mustOK(h.t, os.Link(pick(), h.name()))
	case 8:
		mustOK(h.t, os.Symlink("../"+fmt.Sprint(h.n), h.name()))
	case 9:
		os.Rename(pick(), h.name())
	case 10:
		if h.rng.IntN(3) == 0 {
			dirs := h.paths(fs.ModeDir)
			if d := dirs[h.rng.IntN(len(dirs))]; d != h.dir {
				mustOK(h.t, os.RemoveAll(d))
			}
		} else {
			mustOK(h.t, os.Remove(pick()))
		}
	case 11:
		p := pick()
		mustOK(h.t, os.Chmod(p, fs.FileMode(h.rng.IntN(512))|0o400))
		at := time.Unix(h.rng.Int64N(4e9)-1e9, h.rng.Int64N(1e9))
		mustOK(h.t, os.Chtimes(p, at, at))
	case 12: // a link becomes a file of its own, with a name both had
		p := pick()
		mustOK(h.t, os.Remove(p))
		mustOK(h.t, os.WriteFile(p, h.bytes(), 0o644))
	}
}

func df197Sync(t *testing.T, cfg treeSyncConfig) TreeSyncResult {
	t.Helper()
	res, err := syncTreeTo(cfg)
	mustOK(t, err)
	return res
}

func df197Root(t *testing.T, raw []byte) (r struct {
	Tree       string
	Generation uint64
	Commitment string
}) {
	t.Helper()
	mustOK(t, json.Unmarshal(raw, &r))
	return r
}

// TestDF197Random: a directory that changes at random and is synced to a running server gives, each time, a generation that
// an independent reader finds equal to the directory; what offline SyncDir makes of the same directory has the same digest;
// older generations stay what they were, beside maintenance; and restoring them gives them back.
func TestDF197Random(t *testing.T) {
	for _, seed := range []uint64{1, 2} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			if seed == 2 {
				df150Small(t, 3000, 1<<20, 20_000)
			}
			s := df163Open(t, t.TempDir())
			c := df145Serve(t, s)
			h := &df197Host{t: t, rng: rand.New(rand.NewPCG(197, seed)), dir: t.TempDir()}
			cfg := treeSyncConfig{Peer: c, Dir: h.dir, Workers: 3, Cache: t.TempDir()}
			if seed == 2 {
				cfg.Mbit = 50 // compressed
			}
			twin := df150New(t, s)
			want := map[uint64]df150State{}
			for round := range 14 {
				for range 1 + h.rng.IntN(12) {
					h.step()
				}
				res := df197Sync(t, cfg)
				r := df197Root(t, res.Root)
				if round == 0 {
					if cfg.Tree = r.Tree; r.Generation != 1 {
						t.Fatalf("%s", res.Root)
					}
				}
				state := df150Host(t, h.dir)
				if res.Status == "committed" {
					want[r.Generation] = state
				}
				df150Exact(t, s, r.Tree, r.Generation, state)
				df197Attrs(t, s, r.Tree, r.Generation, h.dir)
				if again := df197Sync(t, cfg); again.Status != "unchanged" || again.Sync.BytesRead != 0 || df197Root(t, again.Root) != r {
					t.Fatalf("a second sync: %+v", again)
				}
				if _, err := twin.SyncDir(h.dir, "", FileTreeSyncOptions{}); err != nil {
					t.Fatal(err)
				}
				off := df150Commit(t, twin)
				var sums [2][32]byte
				for i, x := range []struct {
					id  string
					gen uint64
				}{{r.Tree, r.Generation}, {off.Tree, off.Gen}} {
					rd, err := s.FileTreeOpenReader(x.id, x.gen)
					mustOK(t, err)
					sums[i], err = rd.Digest()
					mustOK(t, errors.Join(err, rd.Close()))
				}
				if sums[0] != sums[1] {
					t.Fatalf("round %d: offline and online differ", round)
				}
				if round%4 == 3 {
					_, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
					mustOK(t, err)
				}
			}
			for gen, state := range want {
				df150Exact(t, s, cfg.Tree, gen, state)
			}
			out := filepath.Join(t.TempDir(), "out")
			for _, gen := range []uint64{1, slices.Max(slices.Collect(maps.Keys(want)))} {
				var b bytes.Buffer
				mustOK(t, treeClient{c}.command("export", []string{cfg.Tree}, treeArgs{gen: gen, out: out, far: treeRemote{workers: 2, update: true, remove: true}}, nil, &b))
				if d := want[gen].diff(df150Host(t, out)); d != "" {
					t.Fatalf("restored generation %d:\n%s", gen, d)
				}
			}
		})
	}
}

// df197Pieces stores b as chunks cut at random and describes it, zeros sometimes as holes.
func df197Pieces(t *testing.T, s *Store, rng *rand.Rand, b []byte) (out []FileTreePiece) {
	t.Helper()
	for len(b) > 0 {
		n := min(len(b), 1+rng.IntN([]int{300, 5000, 60_000, cdcMaxChunkSize}[rng.IntN(4)]))
		if p := b[:n]; volIsZero(p) && rng.IntN(2) == 0 {
			out = append(out, FileTreePiece{Length: int64(n)})
		} else {
			sum := sha256.Sum256(p)
			if _, err := s.casWriteSum(sum, p); err != nil {
				t.Fatal(err)
			}
			out = append(out, FileTreePiece{hex.EncodeToString(sum[:]), int64(n), rng.IntN(2) == 0})
		}
		b = b[n:]
	}
	return out
}

// TestDF197MapChunks: chunks mapped at any place among ordinary writes, holes and cuts read as the bytes they stand for, and
// every generation is one that an independent reader accepts.
func TestDF197MapChunks(t *testing.T) {
	df150Small(t, 2000, 200_000, 10_000)
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(197, 3))
	w := df150New(t, s)
	f := df150Open(t, w, "f")
	var model []byte
	grow := func(n int) {
		if n > len(model) {
			model = append(model, make([]byte, n-len(model))...)
		}
	}
	var last []FileTreePiece
	var lastBytes []byte
	var lastAt int
	for i := range 700 {
		at := rng.IntN(500_000)
		if rng.IntN(3) == 0 {
			at = len(model)
		}
		b := df150Payload(rng, 1+rng.IntN(120_000))
		switch rng.IntN(7) {
		case 0, 1, 2:
			last, lastBytes, lastAt = df197Pieces(t, s, rng, b), b, at
			n, err := f.MapChunks(last, int64(at))
			if err != nil || n != int64(len(b)) {
				t.Fatal(n, err)
			}
			grow(at + len(b))
			copy(model[at:], b)
		case 3:
			b = b[:min(len(b), 5000)]
			if _, err := f.WriteAt(b, int64(at)); err != nil {
				t.Fatal(err)
			}
			grow(at + len(b))
			copy(model[at:], b)
		case 4:
			at = min(at, len(model))
			n := min(len(model)-at, len(b))
			mustOK(t, f.Punch(int64(at), int64(n)))
			clear(model[at : at+n])
		case 5:
			if rng.IntN(4) == 0 {
				n := rng.IntN(600_000)
				mustOK(t, f.Truncate(int64(n)))
				grow(n)
				model = model[:n]
			}
		case 6: // the same again changes no row
			if len(last) == 0 || lastAt > len(model) {
				continue
			}
			if _, err := f.WriteAt([]byte("over it"), int64(lastAt+rng.IntN(len(lastBytes)))); err != nil {
				t.Fatal(err)
			}
			grow(lastAt + len(lastBytes) + 7)
			got := make([]byte, 7) // what the write left beyond the chunks
			if n, _ := f.ReadAt(got, int64(lastAt+len(lastBytes))); n > 0 {
				copy(model[lastAt+len(lastBytes):], got[:n])
			}
			if _, err := f.MapChunks(last, int64(lastAt)); err != nil {
				t.Fatal(err)
			}
			copy(model[lastAt:], lastBytes)
			i, err := f.Stat()
			mustOK(t, err)
			model = model[:i.Size]
			before := w.st.view.delta.n
			if _, err := f.MapChunks(last, int64(lastAt)); err != nil || w.st.view.delta.n != before {
				t.Fatalf("%v, %d rows, before %d", err, w.st.view.delta.n, before)
			}
		}
		got := make([]byte, len(model))
		if n, _ := f.ReadAt(got, 0); n != len(model) || !bytes.Equal(got, model) {
			t.Fatalf("step %d: other bytes", i)
		}
		if i%40 == 0 {
			r := df150Commit(t, w)
			state := df150State{"": {typ: fs.ModeDir, mode: 0o755}, "f": {mode: 0o644, nlink: 1, first: "f", data: string(model)}}
			df150Exact(t, s, r.Tree, r.Gen, state)
		}
	}
	df150Commit(t, w)
	// Chunks that only an uncommitted map names outlive a collection, which takes those that nothing names.
	d, err := newTreeSend(df145Serve(t, s), 1, 0)
	mustOK(t, err)
	var pieces [2][]FileTreePiece
	bodies := [2][]byte{df150Bytes(rng, 9_000_000), df150Bytes(rng, 9_000_000)}
	d.begin(1)
	for i, b := range bodies {
		c := treeCut{fn: func(c treeChunk, _ int64) { d.add(c, treePlace{}) }}
		_, err := c.read(bytes.NewReader(b), int64(len(b)))
		mustOK(t, err)
		pieces[i] = c.pieces
	}
	mustOK(t, d.end())
	g := df150Open(t, w, "g")
	if _, err := g.MapChunks(pieces[0], 0); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		_, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
		mustOK(t, err)
	}
	gone := 0
	for _, p := range pieces[1] {
		sum, _ := decodeHexSHA256(p.SHA256)
		if _, err := s.casStat(sum); err != nil {
			gone++
		}
	}
	if gone < len(pieces[1])/2 {
		t.Fatalf("the collection took %d of %d chunks: this proves nothing", gone, len(pieces[1]))
	}
	df150Commit(t, w)
	back := make([]byte, len(bodies[0]))
	if n, err := g.ReadAt(back, 0); n != len(back) || !bytes.Equal(back, bodies[0]) {
		t.Fatal(n, err)
	}
	sum := sha256.Sum256([]byte("nowhere"))
	rows := w.st.view.delta.n
	for _, bad := range [][]FileTreePiece{
		{{Length: 5}, {SHA256: hex.EncodeToString(sum[:]), Length: 7}}, {{SHA256: "zz", Length: 1}}, {{Length: 0}}, {{Length: -4}},
		{{SHA256: hex.EncodeToString(sum[:]), Length: cdcMaxChunkSize + 1}}, {{Length: ftMaxFile}, {Length: 1}},
	} {
		if _, err := f.MapChunks(bad, 0); err == nil || w.st.view.delta.n != rows {
			t.Fatalf("%+v: %v", bad, err)
		}
	}
	if err := w.usable(); err != nil {
		t.Fatal(err)
	}
	if _, err := f.MapChunks([]FileTreePiece{{SHA256: hex.EncodeToString(sum[:]), Length: 7}}, 0); !errors.Is(err, errFileTreeChunk) {
		t.Fatal(err)
	}
}

// df197Apply sends a batch as text and returns the status, the error code and the answer.
func df197Apply(t *testing.T, c syncClientConfig, q, batch string) (int, string, FileTreeApplied) {
	t.Helper()
	resp, data, err := c.signAndDo(context.Background(), http.MethodPost, zeros3TreePrefix+"apply?"+q, []byte(batch), nil)
	mustOK(t, err)
	var res FileTreeApplied
	var e syncErrorBody
	if resp.StatusCode == http.StatusOK {
		mustOK(t, json.Unmarshal(data, &res))
	} else {
		mustOK(t, json.Unmarshal(data, &e))
	}
	return resp.StatusCode, e.Code, res
}

// TestDF197Batch: a batch is one generation or nothing, refusals have codes, conditions hold, and no request reads the
// server's files.
func TestDF197Batch(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	id := newUUIDv7()
	q := "tree=" + id
	head := func(gen uint64) {
		t.Helper()
		if r, err := s.FileTreeRootAt(id, 0); err != nil && gen > 0 || err == nil && r.Gen != gen {
			t.Fatalf("%+v %v, want %d", r, err, gen)
		}
	}
	good := `{"op":"mkdir","path":"a/b","all":true}
{"op":"put","path":"a/b/f","text":"one","mode":"640","mtime":"@-5.000000007","uid":7,"gid":8}
{"op":"link","path":"a/b/f","to":"g"} {"op":"symlink","path":"l","target":"a"}
{"op":"append","path":"g","text":" two"}`
	if code, e, _ := df197Apply(t, c, q, good); code != 404 || e != "NoSuchTree" {
		t.Fatal(code, e)
	}
	if code, e, res := df197Apply(t, c, q+"&create=1", good); code != 200 || res.Status != "committed" || res.Operations != 5 {
		t.Fatal(code, e, res)
	}
	want := df150State{"": {typ: fs.ModeDir, mode: 0o755}, "a": {typ: fs.ModeDir, mode: 0o755, first: "a"}, "a/b": {typ: fs.ModeDir, mode: 0o755, first: "a/b"},
		"a/b/f": {mode: 0o640, nlink: 2, first: "a/b/f", data: "one two"}, "g": {mode: 0o640, nlink: 2, first: "a/b/f", data: "one two"},
		"l": {typ: fs.ModeSymlink, first: "l", target: "a"}}
	df150Exact(t, s, id, 1, want)
	sum := sha256.Sum256([]byte("missing"))
	secret := filepath.Join(t.TempDir(), "secret")
	mustOK(t, os.WriteFile(secret, []byte("x"), 0o600))
	for _, x := range []struct {
		q, batch string
		status   int
		code     string
	}{
		{"&create=1", good, 409, "VolumeConflict"},
		{"&expect=2", `{"op":"mkdir","path":"z"}`, 409, "VolumeConflict"},
		{"&expect=1&commitment=" + strings.Repeat("0a", 32), `{"op":"mkdir","path":"z"}`, 409, "VolumeConflict"},
		{"&commitment=" + strings.Repeat("0a", 32), `{"op":"mkdir","path":"z"}`, 400, "InvalidArgument"},
		{"", `{"op":"mkdir","path":"z"} {"op":"mkdir","path":"a"}`, 409, "PathExists"},
		{"", `{"op":"mkdir","path":"z"} {"op":"remove","path":"a"}`, 409, "DirectoryNotEmpty"},
		{"", `{"op":"mkdir","path":"z"} {"op":"remove","path":"no"}`, 404, "NoSuchPath"},
		{"", `{"op":"mkdir","path":"z"} {"op":"write","path":"a","text":"x"}`, 400, "IsADirectory"},
		{"", `{"op":"mkdir","path":"z"} {"op":"write","path":"g/x","text":"x"}`, 400, "NotADirectory"},
		{"", `{"op":"mkdir","path":"z"} {"op":"mkdir","path":"a/../y"}`, 400, "InvalidArgument"},
		{"", `{"op":"mkdir","path":"z"} {"op":"put","path":"y","file":"` + secret + `"}`, 400, "InvalidArgument"},
		{"", `{"op":"mkdir","path":"z"} {"op":"fly","path":"y"}`, 400, "InvalidArgument"},
		{"", `{"op":"mkdir","path":"z"} {"op":"mkdir","path":"y","mode":"9"}`, 400, "InvalidArgument"},
		{"", `{"op":"mkdir","path":"z"} {"op":"setattr","path":"a","mtime":"@1.5"}`, 400, "InvalidArgument"},
		{"", `{"op":"mkdir","path":"z"} {"op":"mkdir","path":"y","colour":1}`, 400, "InvalidArgument"},
		{"", `{"op":"mkdir","path":"z"} {"op":`, 400, "InvalidArgument"},
		{"", `{"op":"mkdir","path":"z"} {"op":"write","path":"y","chunks":[{"sha256":"abc","length":3}]}`, 400, "InvalidArgument"},
		{"&deflate=1", good, 400, "InvalidArgument"},
		{"&keep=-1", good, 400, "InvalidArgument"},
		{"&other=1", good, 400, "InvalidArgument"},
	} {
		if code, e, res := df197Apply(t, c, q+x.q, x.batch); code != x.status || e != x.code {
			t.Fatalf("%s %s: %d %s %+v", x.q, x.batch, code, e, res)
		}
		head(1)
	}
	part := fmt.Sprintf(`{"op":"mkdir","path":"z"} {"op":"write","path":"y","chunks":[{"length":9},{"sha256":"%x","length":7}]}`, sum)
	if code, _, res := df197Apply(t, c, q, part); code != 200 || res.Status != "missing" || len(res.Missing) != 1 || res.Missing[0].Length != 7 {
		t.Fatal(code, res)
	}
	head(1)
	if _, err := s.casWriteSum(sum, []byte("missing")); err != nil {
		t.Fatal(err)
	}
	if code, _, res := df197Apply(t, c, q+"&expect=1", part); code != 200 || res.Status != "committed" {
		t.Fatal(code, res)
	}
	want["z"] = df150Entry{typ: fs.ModeDir, mode: 0o755, first: "z"}
	want["y"] = df150Entry{mode: 0o644, nlink: 1, first: "y", data: strings.Repeat("\x00", 9) + "missing"}
	df150Exact(t, s, id, 2, want)
	if code, _, res := df197Apply(t, c, q, ""); code != 200 || res.Status != "unchanged" {
		t.Fatal(code, res)
	}
	// keep drops what is older; a generation someone reads stays.
	rd, err := s.FileTreeOpenReader(id, 1)
	mustOK(t, err)
	for i := range 3 {
		if code, _, res := df197Apply(t, c, q+"&keep=2", fmt.Sprintf(`{"op":"mkdir","path":"d%d"}`, i)); code != 200 || res.Dropped > i {
			t.Fatal(code, res)
		}
	}
	gens, err := s.FileTreeGenerations(id)
	mustOK(t, err)
	if !slices.Equal(gens, []uint64{1, 4, 5}) {
		t.Fatal(gens)
	}
	mustOK(t, rd.Close())
	if code, e, _ := df197Apply(t, c, q+"&keep=1", `{"op":"mkdir","path":"d9"}`); code != 200 {
		t.Fatal(code, e)
	}
	if code, e, _ := df197Apply(t, c, q+"&create=1", good); code != 409 || e != "VolumeConflict" { // though it has no generation 1 any more
		t.Fatal(code, e)
	}
	// A mount's writer is not waited for.
	w, err := s.FileTreeOpen(id, 0)
	mustOK(t, err)
	w.own = map[uint64]bool{}
	t0 := time.Now()
	if code, e, _ := df197Apply(t, c, q, `{"op":"mkdir","path":"late"}`); code != 409 || e != "VolumeBusy" || time.Since(t0) > treeWriterWait/2 {
		t.Fatal(code, e)
	}
	s.vols.mu.Lock()
	w.own = nil
	s.vols.mu.Unlock()
	time.AfterFunc(50*time.Millisecond, func() { w.Close() }) // another writer is
	if code, e, res := df197Apply(t, c, q, `{"op":"mkdir","path":"late"}`); code != 200 || res.Status != "committed" {
		t.Fatal(code, e)
	}
	for _, bad := range []string{"", "x", "../x", ownerID(t)} {
		if code, _, _ := df197Apply(t, c, "create=1&tree="+bad, good); code != 400 {
			t.Fatal(bad, code)
		}
	}
}

func ownerID(t *testing.T) string {
	t.Helper()
	id := newOwnerID()
	if !isOwnerID(id) {
		t.Fatal(id)
	}
	return id
}

// TestDF197Together: clients that change one tree at once lose nothing: batches follow each other, and syncs of different
// directories that meet begin again.
func TestDF197Together(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	r, err := s.FileTreeCreate()
	mustOK(t, err)
	var wg sync.WaitGroup
	done, tries := make(chan struct{}), atomic.Int64{}
	var maint sync.WaitGroup
	maint.Go(func() {
		for {
			select {
			case <-done:
				return
			default:
			}
			if _, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20}); err != nil && !errors.Is(err, errMaintWait) {
				t.Error(err)
			}
		}
	})
	hosts := make([]*df197Host, 3)
	for i := range hosts {
		hosts[i] = &df197Host{t: t, rng: rand.New(rand.NewPCG(197, uint64(10+i))), dir: t.TempDir()}
		wg.Go(func() {
			h := hosts[i]
			for range 5 {
				for range 8 {
					h.step()
				}
				for { // more hosts at once than one command tries is this test's choice
					res, err := syncTreeTo(treeSyncConfig{Peer: c, Dir: h.dir, Tree: r.Tree, Path: fmt.Sprint("host", i), Workers: 2})
					if tries.Add(int64(res.Transfer.Tries)); err == nil {
						break
					} else if !errors.Is(err, errVolumeConflict) {
						t.Error(err)
						return
					}
				}
			}
		})
	}
	for i := range 4 {
		wg.Go(func() {
			for k := range 10 {
				body := strings.Repeat(fmt.Sprintf("%d %d\n", i, k), 20_000)
				var b bytes.Buffer
				if err := (treeClient{c}).command("append", []string{r.Tree, fmt.Sprint("log", i)}, treeArgs{far: treeRemote{workers: 1}}, strings.NewReader(body), &b); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	close(done)
	maint.Wait()
	rd, err := s.FileTreeOpenReader(r.Tree, 0)
	mustOK(t, err)
	defer rd.Close()
	mustOK(t, rd.Check())
	got := df150Through(t, rd)
	for i := range 4 {
		var want strings.Builder
		for k := range 10 {
			want.WriteString(strings.Repeat(fmt.Sprintf("%d %d\n", i, k), 20_000))
		}
		if got[fmt.Sprint("log", i)].data != want.String() {
			t.Fatalf("log%d has %d bytes", i, len(got[fmt.Sprint("log", i)].data))
		}
	}
	for i, h := range hosts {
		part, pre := df150State{}, fmt.Sprint("host", i)
		for p, e := range got {
			if p == pre || strings.HasPrefix(p, pre+"/") {
				e.first = strings.TrimPrefix(strings.TrimPrefix(e.first, pre), "/")
				part[strings.TrimPrefix(strings.TrimPrefix(p, pre), "/")] = e
			}
		}
		if d := df150Host(t, h.dir).diff(part); d != "" {
			t.Fatalf("host%d:\n%s", i, d)
		}
	}
	if rd.root.Gen != 1+15+40 || tries.Load() < 15 {
		t.Fatalf("generation %d, %d tries", rd.root.Gen, tries.Load())
	}
	t.Logf("%d tries for 15 syncs", tries.Load())
}

// TestDF197LostAndGone: an answer that gets lost, a chunk that is collected before the batch comes, a file that goes away while the
// directory is read and one that changes: the sync ends with the directory's state, once.
func TestDF197LostAndGone(t *testing.T) {
	s := df163Open(t, t.TempDir())
	direct := df145Serve(t, s)
	var lose atomic.Bool
	c := df175Proxy(t, direct, nil, func(r *http.Request, b []byte) []byte {
		if strings.HasPrefix(r.URL.Path, zeros3TreePrefix+"apply") && lose.Swap(false) {
			panic(http.ErrAbortHandler) // it was carried out
		}
		return b
	})
	h := &df197Host{t: t, rng: rand.New(rand.NewPCG(197, 20)), dir: t.TempDir()}
	for range 30 {
		h.step()
	}
	mustOK(t, os.WriteFile(filepath.Join(h.dir, "zz-goes"), df150Bytes(h.rng, 100_000), 0o644))
	lose.Store(true)
	cfg := treeSyncConfig{Peer: c, Dir: h.dir, Workers: 2, Cache: t.TempDir()}
	res := df197Sync(t, cfg)
	r := df197Root(t, res.Root)
	if r.Generation != 1 || res.Transfer.Tries != 2 || lose.Load() {
		t.Fatalf("%+v %s", res, res.Root)
	}
	if ids, err := s.FileTrees(); err != nil || len(ids) != 1 {
		t.Fatal(ids, err)
	}
	cfg.Tree = r.Tree
	df150Exact(t, s, r.Tree, 1, df150Host(t, h.dir))
	for range 10 {
		h.step()
	}
	lose.Store(true)
	if res = df197Sync(t, cfg); df197Root(t, res.Root).Generation != 2 || res.Transfer.Tries != 2 {
		t.Fatalf("%+v %s", res, res.Root)
	}
	df150Exact(t, s, r.Tree, 2, df150Host(t, h.dir))

	// Everything the client sent goes before the batch arrives: pins of an epoch end with it.
	var sent []byte
	big := func() []byte { sent = df150Bytes(h.rng, 9_000_000); return sent }
	mustOK(t, os.WriteFile(filepath.Join(h.dir, "new"), big(), 0o644))
	_, once := buildCut([32]byte{}, sent, "")
	first := true
	testHook = func(p string) {
		if p != hookTreeSyncReady || !first {
			return
		}
		first = false
		for range 2 {
			if _, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20}); err != nil {
				t.Error(err)
			}
		}
	}
	defer func() { testHook = nil }()
	res = df197Sync(t, cfg)
	if first || res.Transfer.Tries != 1 || res.Transfer.Chunks <= int64(len(once)) {
		t.Fatalf("a file of %d chunks: %+v", len(once), res)
	}
	df150Exact(t, s, r.Tree, 3, df150Host(t, h.dir))
	// ... and this time the host no longer has what it sent.
	mustOK(t, os.WriteFile(filepath.Join(h.dir, "new"), big(), 0o644))
	first = true
	old := testHook
	testHook = func(p string) {
		if p == hookTreeSyncReady && first {
			mustOK(t, os.WriteFile(filepath.Join(h.dir, "new"), df150Bytes(h.rng, 800_000), 0o644))
			mustOK(t, os.Remove(filepath.Join(h.dir, "zz-goes")))
		}
		old(p)
	}
	if res = df197Sync(t, cfg); first || res.Transfer.Tries != 2 {
		t.Fatalf("%+v", res)
	}
	testHook = nil
	df150Exact(t, s, r.Tree, 4, df150Host(t, h.dir))

	// Another client is faster: what it did stays, and the sync begins again by itself.
	mustOK(t, os.WriteFile(filepath.Join(h.dir, "new"), df150Bytes(h.rng, 300_000), 0o644))
	first = true
	testHook = func(p string) {
		if p == hookTreeSyncReady && first {
			first = false
			if code, e, _ := df197Apply(t, direct, "tree="+r.Tree, `{"op":"mkdir","path":"theirs"}`); code != 200 {
				t.Error(code, e)
			}
		}
	}
	part := cfg
	part.Path = "ours"
	if res = df197Sync(t, part); res.Transfer.Tries != 2 || df197Root(t, res.Root).Generation != 6 {
		t.Fatalf("%+v %s", res, res.Root)
	}
	testHook = nil
	rd, err := s.FileTreeOpenReader(r.Tree, 0)
	mustOK(t, err)
	if _, err := rd.Stat("theirs"); err != nil {
		t.Fatal(err)
	}
	if _, err := rd.Stat("ours/new"); err != nil {
		t.Fatal(err)
	}
	mustOK(t, rd.Close())
	// A file that is gone when its turn comes.
	d, err := newTreeSend(c, 1, 0)
	mustOK(t, err)
	d.begin(1)
	w := &treeWork{host: filepath.Join(h.dir, "never")}
	d.files <- w
	if err := d.end(); !errors.Is(err, errTreeHostChanged) {
		t.Fatal(err)
	}
	if _, err := syncTreeTo(treeSyncConfig{Peer: c, Dir: filepath.Join(h.dir, "never"), Tree: r.Tree}); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	cfg.Expect = 5
	mustOK(t, os.WriteFile(filepath.Join(h.dir, "new"), nil, 0o644))
	if _, err := syncTreeTo(cfg); !errors.Is(err, errVolumeConflict) {
		t.Fatal(err)
	}
	mustOK(t, syscall.Mkfifo(filepath.Join(h.dir, "pipe"), 0o644))
	cfg.Expect = 6
	if g, err := s.FileTreeRootAt(r.Tree, 0); err != nil || g.Gen != 6 {
		t.Fatal(g, err)
	}
	cfg.Opt.SkipSpecial = true
	if res = df197Sync(t, cfg); len(res.Sync.Skipped) != 1 {
		t.Fatalf("%+v", res)
	}
}

// TestDF197CrashCuts: a server that dies while it carries out a batch has the generation before or the whole new one.
func TestDF197CrashCuts(t *testing.T) {
	for _, point := range []string{hookTreeApplied, hookVolumeBlocksStored, hookVolumeRootStaged, hookVolumeRootRenamed} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			r, err := s.FileTreeCreate()
			mustOK(t, err)
			b := treeBatch{body: []byte(`{"op":"mkdir","path":"d"} {"op":"put","path":"d/f","text":"` + strings.Repeat("abcd", 30_000) + `"} {"op":"symlink","path":"l","target":"d"}`)}
			crashed := false
			func() {
				defer func() { testHook = nil; crashed = recover() != nil }()
				testHook = func(p string) {
					if p == point {
						panic("crash")
					}
				}
				s.FileTreeApply(r.Tree, FileTreeApplyOptions{}, b.each)
			}()
			if !crashed {
				t.Fatal("the cut was not reached")
			}
			s.Close()
			s.vols.trees = nil // the lock ends with its process
			s = OpenStoreT(t, dir)
			head, err := s.FileTreeRootAt(r.Tree, 0)
			mustOK(t, err)
			if (head.Gen == 2) != (point == hookVolumeRootRenamed) {
				t.Fatalf("generation %d", head.Gen)
			}
			if head.Gen == 1 {
				if res, err := s.FileTreeApply(r.Tree, FileTreeApplyOptions{Expect: 1}, b.each); err != nil || res.Root.Gen != 2 {
					t.Fatal(res, err)
				}
			}
			df150Exact(t, s, r.Tree, 2, df150State{"": {typ: fs.ModeDir, mode: 0o755}, "d": {typ: fs.ModeDir, mode: 0o755, first: "d"},
				"d/f": {mode: 0o644, nlink: 1, first: "d/f", data: strings.Repeat("abcd", 30_000)}, "l": {typ: fs.ModeSymlink, first: "l", target: "d"}})
		})
	}
}

// TestDF197Commands: every command says and does the same on a store and on its server.
func TestDF197Commands(t *testing.T) {
	inline, list := treeInlineMax, 0
	treeInlineMax = 5000
	defer func() { treeInlineMax = inline }()
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	host := t.TempDir()
	big := filepath.Join(host, "big")
	mustOK(t, os.WriteFile(big, df150Bytes(rand.New(rand.NewPCG(197, 30)), 700_000), 0o644))
	for i := range 1100 { // two pages of a listing
		mustOK(t, os.WriteFile(filepath.Join(host, fmt.Sprintf("s%04d\xff", i)), []byte{byte(i)}, 0o644))
	}
	at := time.Unix(1e9, 0)
	mustOK(t, os.Chtimes(host, at, at))
	var ids [2]string
	run := func(side int, cmd string, a treeArgs, in string, args ...string) string {
		t.Helper()
		var b bytes.Buffer
		var err error
		if side == 0 {
			err = s.treeCommand(cmd, args, a, strings.NewReader(in), &b)
		} else {
			a.far.workers = 2
			err = treeClient{c}.command(cmd, args, a, strings.NewReader(in), &b)
		}
		if err != nil {
			return "error"
		}
		return b.String()
	}
	for i, r := range []string{run(0, "import", treeArgs{}, "", host), run(1, "import", treeArgs{}, "", host)} {
		var x struct {
			Root struct{ Tree string } `json:"root"`
		}
		mustOK(t, json.Unmarshal([]byte(r), &x))
		ids[i] = x.Root.Tree
	}
	// What differs by nature: IDs, commitments, creation times, and the times of names just made.
	recent := regexp.MustCompile(`"mtime": ?"202[^"]*"`)
	clean := func(side int, out string) string {
		var lines []string
		for l := range strings.SplitSeq(strings.ReplaceAll(out, ids[side], "TREE"), "\n") {
			if !strings.Contains(l, "commitment") && !strings.Contains(l, "created_at") && !strings.Contains(l, "overlay_runs") {
				lines = append(lines, recent.ReplaceAllString(l, ""))
			}
		}
		return strings.Join(lines, "\n")
	}
	n := int64(5)
	for _, x := range []struct {
		cmd  string
		a    treeArgs
		in   string
		args []string
	}{
		{cmd: "mkdir", args: []string{"T", "d"}},
		{cmd: "mkdir", args: []string{"T", "x/y/z"}},
		{cmd: "mkdir", a: treeArgs{all: true}, args: []string{"T", "x/y/z"}},
		{cmd: "write", in: "short", args: []string{"T", "x/w"}},
		{cmd: "write", in: strings.Repeat("0123456789abcdef", 40_000), args: []string{"T", "x/long"}},
		{cmd: "write", a: treeArgs{off: 300_001}, in: strings.Repeat("zyx", 30_000), args: []string{"T", "x/long"}},
		{cmd: "append", in: strings.Repeat("tail ", 3000), args: []string{"T", "x/long"}},
		{cmd: "put", args: []string{big, "T", "x/big"}},
		{cmd: "put", a: treeArgs{op: FileTreeOp{Mode: "0600"}}, args: []string{filepath.Join(host, "s0001\xff"), "T", "x/big2"}},
		{cmd: "put", args: []string{big, "T", "x/big2"}},
		{cmd: "truncate", args: []string{"T", "x/big"}},
		{cmd: "truncate", a: treeArgs{size: volSizeFlag(600_000), sized: true}, args: []string{"T", "x/big"}},
		{cmd: "punch", a: treeArgs{off: 1000, length: 200_000}, args: []string{"T", "x/big"}},
		{cmd: "clone", args: []string{"T", "x/big", "x/twin"}},
		{cmd: "ln", args: []string{"T", "x/big", "x/other"}},
		{cmd: "symlink", args: []string{"T", "../t", "x/sym"}},
		{cmd: "mv", args: []string{"T", "x/y", "x/yy"}},
		{cmd: "rm", args: []string{"T", "x"}},
		{cmd: "rm", args: []string{"T", "x/twin"}},
		{cmd: "setattr", a: treeArgs{op: FileTreeOp{Mode: "0711", Mtime: "2001-09-09T01:46:40Z", UID: new(uint32), GID: new(uint32)}}, args: []string{"T", "x"}},
		{cmd: "batch", in: `{"op":"mkdir","path":"q"} {"op":"write","path":"q/f","file":"` + big + `"} {"op":"truncate","path":"q/f","size":5}`, args: []string{"T"}},
		{cmd: "batch", in: `{"op":"mkdir","path":"r"} {"op":"mkdir","path":"r"}`, args: []string{"T"}},
		{cmd: "mkdir", a: treeArgs{expect: 1}, args: []string{"T", "never"}},
		{cmd: "ls", args: []string{"T"}}, {cmd: "ls", args: []string{"T", "x"}}, {cmd: "ls", args: []string{"T", "x/w"}},
		{cmd: "ls", a: treeArgs{gen: 1}, args: []string{"T"}},
		{cmd: "find", args: []string{"T", "x"}}, {cmd: "find", args: []string{"T"}},
		{cmd: "stat", args: []string{"T", "x/big"}}, {cmd: "stat", args: []string{"T", "no"}},
		{cmd: "extents", args: []string{"T", "x/big"}},
		{cmd: "cat", args: []string{"T", "x/long"}}, {cmd: "cat", a: treeArgs{off: 299_990, length: 40}, args: []string{"T", "x/long"}},
		{cmd: "cat", a: treeArgs{off: 5e6}, args: []string{"T", "x/long"}}, {cmd: "cat", args: []string{"T", "x"}},
		{cmd: "show", args: []string{"T"}}, {cmd: "show", a: treeArgs{gen: 99}, args: []string{"T"}},
		{cmd: "check", args: []string{"T"}}, {cmd: "generations", args: []string{"T"}},
		{cmd: "delete", a: treeArgs{gen: 2}, args: []string{"T"}},
		{cmd: "retain", a: treeArgs{keep: int(n)}, args: []string{"T"}}, {cmd: "retain", args: []string{"T"}},
		{cmd: "generations", args: []string{"T"}},
	} {
		var out [2]string
		for i := range out {
			args := slices.Clone(x.args)
			args[slices.Index(args, "T")] = ids[i]
			out[i] = clean(i, run(i, x.cmd, x.a, x.in, args...))
		}
		if out[0] != out[1] {
			t.Fatalf("%s %v:\n%.600s\n%.600s", x.cmd, x.args, out[0], out[1])
		}
		if x.cmd == "ls" {
			list = max(list, strings.Count(out[1], "\n"))
		}
	}
	if list < 1100 {
		t.Fatal(list)
	}
	var state [2]df150State
	for i, id := range ids {
		rd, err := s.FileTreeOpenReader(id, 0)
		mustOK(t, err)
		mustOK(t, rd.Check())
		state[i] = df150Through(t, rd)
		mustOK(t, rd.Close())
	}
	if d := state[0].diff(state[1]); d != "" {
		t.Fatal(d)
	}
	if run(1, "list", treeArgs{}, "") != run(0, "list", treeArgs{}, "") {
		t.Fatal("list")
	}
	fork := df197Root(t, []byte(run(1, "fork", treeArgs{}, "", ids[1])))
	made := df197Root(t, []byte(run(1, "create", treeArgs{}, "")))
	if fork.Generation != 1 || made.Generation != 1 || run(1, "delete", treeArgs{}, "", fork.Tree) != "" || run(1, "show", treeArgs{}, "", fork.Tree) != "error" {
		t.Fatal(fork, made)
	}
	if run(1, "bundle-import", treeArgs{}, "", "x") != "error" || run(1, "export", treeArgs{}, "", ids[1]) != "error" {
		t.Fatal("what a server does not do")
	}
}

// TestDF197MapCache: a kept map saves the transfer of what did not change, is only as good as its digests, and is private.
func TestDF197MapCache(t *testing.T) {
	df150Small(t, 2000, 1<<20, 1<<20)
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	host := t.TempDir()
	for i := range 600 {
		mustOK(t, os.WriteFile(filepath.Join(host, fmt.Sprintf("f%03d", i)), fmt.Appendf(nil, "file %d", i), 0o644))
	}
	cfg := treeSyncConfig{Peer: c, Dir: host, Workers: 2, Cache: filepath.Join(t.TempDir(), "maps")}
	mustOK(t, os.WriteFile(filepath.Join(host, "large"), df150Bytes(rand.New(rand.NewPCG(197, 41)), 600_000), 0o644))
	mustOK(t, os.Truncate(filepath.Join(host, "large"), 900_000))
	mustOK(t, os.Truncate(filepath.Join(host, "f001"), 1000)) // zeros after text
	mustOK(t, os.WriteFile(filepath.Join(host, "zeros"), make([]byte, 1500), 0o644))
	mustOK(t, os.Link(filepath.Join(host, "large"), filepath.Join(host, "again")))
	mustOK(t, os.Symlink("f001", filepath.Join(host, "link")))
	cfg.Tree = df197Root(t, df197Sync(t, cfg).Root).Tree
	if own := df197Sync(t, cfg); own.Status != "unchanged" || own.Transfer.Map != 0 {
		t.Fatalf("the map of an import is fetched: %+v", own)
	}
	mustOK(t, os.Remove(treeMapFile(cfg.Cache, cfg.Tree)))
	whole := df197Sync(t, cfg).Transfer.Map
	if again := df197Sync(t, cfg).Transfer.Map; whole < 20_000 || again != 0 {
		t.Fatal(whole, again)
	}
	mustOK(t, os.WriteFile(filepath.Join(host, "f300"), []byte("other"), 0o644))
	df197Sync(t, cfg)
	if part := df197Sync(t, cfg).Transfer.Map; part == 0 || part > whole/4 {
		t.Fatal(part, whole)
	}
	// Zeros in the middle of a file, written and as a hole.
	for i, zero := range []func(f *os.File) error{
		func(f *os.File) error { _, err := f.WriteAt(make([]byte, 200_000), 100_000); return err },
		func(f *os.File) error { return syscall.Fallocate(int(f.Fd()), 3, 360_448, 200_704) },
	} {
		f, err := os.OpenFile(filepath.Join(host, "large"), os.O_RDWR, 0)
		mustOK(t, err)
		mustOK(t, errors.Join(zero(f), f.Close()))
		r := df197Root(t, df197Sync(t, cfg).Root)
		df150Exact(t, s, r.Tree, r.Generation, df150Host(t, host))
		if i == 1 && r.Generation != 4 {
			t.Fatal(r)
		}
	}
	path := treeMapFile(cfg.Cache, cfg.Tree)
	fi, err := os.Stat(path)
	mustOK(t, err)
	if fi.Mode().Perm() != 0o600 {
		t.Fatal(fi.Mode())
	}
	b, err := os.ReadFile(path)
	mustOK(t, err)
	rng := rand.New(rand.NewPCG(197, 40))
	for i := range 12 {
		bad := slices.Clone(b)
		switch i % 3 {
		case 0:
			for range 30 {
				bad[rng.IntN(len(bad))] ^= 1 << rng.IntN(8)
			}
		case 1:
			bad = bad[:rng.IntN(len(bad))]
		case 2:
			bad = df150Bytes(rng, rng.IntN(5000))
		}
		mustOK(t, os.WriteFile(path, bad, 0o600))
		mustOK(t, os.WriteFile(filepath.Join(host, "f007"), fmt.Appendf(nil, "round %d", i), 0o644))
		res := df197Sync(t, cfg)
		if res.Sync.Updated != 1 || res.Sync.Created+res.Sync.Removed != 0 {
			t.Fatalf("%+v", res)
		}
	}
	r := df197Root(t, df197Sync(t, cfg).Root)
	df150Exact(t, s, r.Tree, r.Generation, df150Host(t, host))
	cfg.Cache = "/proc/none/such" // no cache is no error
	if res := df197Sync(t, cfg); res.Status != "unchanged" || res.Transfer.Map == 0 {
		t.Fatalf("%+v", res)
	}
}

// TestDF197Lifecycle: an online tree beside a mounted view, an owner, a transfer, a capture's member and offline use after the server.
func TestDF197Lifecycle(t *testing.T) {
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	h := &df197Host{t: t, rng: rand.New(rand.NewPCG(197, 50)), dir: t.TempDir()}
	for range 40 {
		h.step()
	}
	cfg := treeSyncConfig{Peer: ca, Dir: h.dir, Workers: 2, Keep: 2}
	r := df197Root(t, df197Sync(t, cfg).Root)
	cfg.Tree = r.Tree
	first := df150Host(t, h.dir)
	move := func() {
		t.Helper()
		if _, err := transferRoot(rootTransferConfig{Source: ca, Dest: cb, Kind: fileTreeKind, ID: r.Tree, Workers: 2}); err != nil {
			t.Fatal(err)
		}
	}
	move()
	df150Exact(t, b, r.Tree, 1, first)
	for range 20 {
		h.step()
	}
	r = df197Root(t, df197Sync(t, cfg).Root)
	move()
	now := df150Host(t, h.dir)
	df150Exact(t, b, r.Tree, 2, now)
	// The head at the destination has the same commitment, so a client can go on there.
	cfg.Peer = cb
	if res := df197Sync(t, cfg); res.Status != "unchanged" || df197Root(t, res.Root) != r {
		t.Fatalf("%+v", res)
	}
	// Below an owner's prefix the file tree API serves the owner's trees alone (DF239): none of these; sync is not announced there.
	if _, err := a.OwnerDo(OwnerRequest{Version: 1, Op: "create", Name: "team"}); err != nil {
		t.Fatal(err)
	}
	own := ca
	own.Endpoint += zeros3OwnerPrefix + "team"
	var mine struct{ Trees []FileTreeRoot }
	if resp, data, err := own.signAndDo(context.Background(), http.MethodGet, zeros3TreePrefix+"list", nil, nil); err != nil || resp.StatusCode != http.StatusOK ||
		json.Unmarshal(data, &mine) != nil || len(mine.Trees) != 0 {
		t.Fatal(resp, err, mine)
	}
	if _, err := newTreeSend(own, 1, 0); err == nil {
		t.Fatal("announced")
	}
	rep, err := b.Verify(true)
	mustOK(t, err)
	if len(rep.Issues) != 0 {
		t.Fatalf("%+v", rep.Issues)
	}
}

func FuzzDF197Batch(f *testing.F) {
	f.Add([]byte(`{"op":"mkdir","path":"a"}{"op":"put","path":"a/f","text":"x","size":9}{"op":"write","path":"f","offset":3,"chunks":[{"length":5},{"sha256":"H","length":20000}]}`))
	f.Add([]byte(`{"op":"write","path":"f","chunks":[{"sha256":"H","length":20000,"open":true}]}{"op":"punch","path":"f","offset":1,"length":2}{"op":"append","path":"f","text":"abc"}`))
	f.Add([]byte(`{"op":"put","path":"f","chunks":[{"length":70000}],"size":3,"mtime":"@1.000000000","mode":"0"}{"op":"clone","path":"f","to":"g"}{"op":"rename","path":"g","to":"f"}`))
	f.Add([]byte(`{"op":"symlink","path_base64":"/w==","target":"q"}{"op":"link","path_base64":"/w==","to":"z"}{"op":"remove","path":"","all":true}`))
	s, err := OpenStore(f.TempDir())
	mustOKTB(f, err)
	f.Cleanup(func() { s.Close() })
	chunk := df150Bytes(rand.New(rand.NewPCG(1, 1)), 20_000)
	sum := sha256.Sum256(chunk)
	_, err = s.casWriteSum(sum, chunk)
	mustOKTB(f, err)
	f.Fuzz(func(t *testing.T, body []byte) {
		body = bytes.ReplaceAll(body, []byte(`"H"`), fmt.Appendf(nil, `"%x"`, sum))
		id := newUUIDv7()
		b := treeBatch{body: body}
		res, err := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, b.each)
		if err != nil || res.Status != "committed" {
			if _, rerr := s.FileTreeRootAt(id, 0); !errors.Is(rerr, errNoSuchFileTree) {
				t.Fatalf("%v %v, and there is a tree", err, rerr)
			}
			return
		}
		r, err := s.FileTreeOpenReader(id, 0)
		mustOKTB(t, err)
		mustOKTB(t, r.Check())
		mustOKTB(t, r.Close())
		mustOKTB(t, s.FileTreeDelete(id))
	})
}
