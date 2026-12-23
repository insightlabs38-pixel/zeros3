package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df158Set is a store with several histories and a model of each of its roots that does not come from the engine.
type df158Set struct {
	s     *Store
	dir   string
	snaps []string
	objs  map[string]map[string]string // snapshot to key to bytes
	frame map[string][]byte
	vol   string
	gens  map[uint64][]byte
	tree  string
	hosts map[uint64]string // generation to its host directory as df151Host sees it
	src   map[uint64]string
}

func df158Noise(rng *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
	return b
}

func df158Text(rng *rand.Rand, n int) []byte {
	var b bytes.Buffer
	for b.Len() < n {
		fmt.Fprintf(&b, "line %d of the text, value %d\n", b.Len(), rng.IntN(1000))
	}
	return b.Bytes()[:n]
}

func df158Make(t *testing.T, logSize int) *df158Set {
	t.Helper()
	x := &df158Set{dir: t.TempDir(), objs: map[string]map[string]string{}, frame: map[string][]byte{}, gens: map[uint64][]byte{}, hosts: map[uint64]string{}, src: map[uint64]string{}}
	var err error
	x.s, err = OpenStore(filepath.Join(x.dir, "store"))
	mustOK(t, err)
	s, rng := x.s, rand.New(rand.NewPCG(158, 1))
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("empty"))
	now := map[string]string{}
	put := func(k string, b []byte, ctype string, meta map[string]string) {
		_, err := s.PutObject("b", k, b, ctype, meta)
		mustOK(t, err)
		now[k] = string(b)
	}
	snap := func() {
		id := df140Snap(t, s, "b")
		x.snaps, x.objs[id] = append(x.snaps, id), maps.Clone(now)
	}
	sparse := make([]byte, 3<<20+100)
	copy(sparse[1<<20:], df158Noise(rng, 70_001))
	text := df158Text(rng, 600_000)
	put("a.txt", []byte("one"), "text/plain", map[string]string{"owner": "me", "note": "a<b>&\u00e9"})
	put("copy of a", []byte("one"), "", nil)
	put("d/text", text, "text/plain; charset=utf-8", nil)
	put("d/empty", nil, "", nil)
	put("d/dir/", nil, "", nil)
	put("d/\u00fcml\u00e4ut \"q\"", df158Noise(rng, 5000), "x/y", nil)
	put("disk.img", sparse, "", nil)
	put("noise", df158Noise(rng, 900_000), "", nil)
	for i := range 40 {
		put(fmt.Sprintf("many/%02d", i), df158Text(rng, 10+rng.IntN(3000)), "", nil)
	}
	long := []byte{}
	if logSize > 0 {
		df145Append(t, s, "long.log", &long, b4Body(1581, logSize))
		now["long.log"] = string(long)
	}
	snap()
	text = append(slices.Clone(text[:300_000]), append([]byte("an edit"), text[300_000:]...)...)
	put("d/text", text, "text/plain; charset=utf-8", nil)
	put("d/new", []byte("one"), "", nil)
	mustOK(t, s.DeleteObject("b", "noise"))
	delete(now, "noise")
	if logSize > 0 {
		df145Append(t, s, "long.log", &long, df158Noise(rng, 150_000))
		now["long.log"] = string(long)
	}
	snap()
	put("a.txt", []byte("two"), "text/plain", nil)
	snap()
	x.snaps = append(x.snaps, df140Snap(t, s, "empty"))
	x.objs[x.snaps[3]] = map[string]string{}
	for _, id := range x.snaps {
		_, x.frame[id], err = s.readSnapshotFrame(id)
		mustOK(t, err)
	}

	img := make([]byte, 6<<20+4096)
	w, err := s.volumeCreateWriter(int64(len(img)), VolumeGeometry{4096, 16})
	mustOK(t, err)
	for g := uint64(1); g <= 5; g++ {
		switch g {
		case 4: // shrink inside a block, then grow: what was cut reads as zeros
			mustOK(t, w.Resize(1<<20+4096*3))
			clear(img[1<<20+4096*3:])
		case 5:
			mustOK(t, w.Resize(6<<20))
			img = img[:6<<20]
		default:
			for range 3 {
				p, off := df158Noise(rng, 1+rng.IntN(90_000)), rng.IntN(5<<20)
				copy(img[off:], p)
				_, err := w.WriteAt(p, int64(off))
				mustOK(t, err)
			}
			mustOK(t, w.WriteZeroes(2<<20, 64<<10))
			clear(img[2<<20 : 2<<20+64<<10])
			mustOK(t, w.Discard(int64(g)<<20, 128<<10))
			clear(img[g<<20 : g<<20+128<<10])
		}
		r, err := w.Commit()
		mustOK(t, err)
		x.vol, x.gens[g] = r.Volume, slices.Clone(img[:r.Size])
	}
	mustOK(t, w.Close())

	host := filepath.Join(x.dir, "host")
	mustOK(t, os.Mkdir(host, 0o755))
	df151HostTree(t, host, rng)
	f, err := s.fileTreeNew()
	mustOK(t, err)
	for g := uint64(1); g <= 3; g++ {
		switch g {
		case 2:
			mustOK(t, os.WriteFile(filepath.Join(host, "d/deep/x"), append(df158Noise(rng, 5000), 1), 0o600))
			mustOK(t, os.Remove(filepath.Join(host, "another name")))
			mustOK(t, os.Rename(filepath.Join(host, "d/big"), filepath.Join(host, "moved")))
			mustOK(t, os.Chmod(filepath.Join(host, "empty"), 0o640))
		case 3:
			mustOK(t, os.RemoveAll(filepath.Join(host, "d/deep")))
			mustOK(t, os.WriteFile(filepath.Join(host, "d/deep"), []byte("now a file"), 0o644))
		}
		_, err = f.SyncDir(host, "", FileTreeSyncOptions{})
		mustOK(t, err)
		r, err := f.Commit()
		mustOK(t, err)
		x.tree, x.hosts[g] = r.Tree, df151Host(t, host, false)
	}
	mustOK(t, f.Close())
	return x
}

func (x *df158Set) write(t *testing.T, name string, s, bases *Store, roots []archiveRoot, codec uint8) (string, ArchiveStats) {
	t.Helper()
	if roots == nil {
		var err error
		roots, err = s.archiveRoots()
		mustOK(t, err)
	}
	var b bytes.Buffer
	st, err := writeArchive(s, bases, roots, &b, archiveOptions{codec: codec})
	mustOK(t, err)
	if st.ArchiveBytes != int64(b.Len()) {
		t.Fatalf("%s: %d bytes reported, %d written", name, st.ArchiveBytes, b.Len())
	}
	name = filepath.Join(x.dir, name)
	mustOK(t, os.WriteFile(name, b.Bytes(), 0o644))
	return name, st
}

// same checks every root of s, a store or a view of archives, against the models.
func (x *df158Set) same(t *testing.T, what string, s *Store) {
	t.Helper()
	for id, want := range x.objs {
		v, err := s.SnapshotOpenView(id)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if len(v.d.Entries) != len(want) {
			t.Fatalf("%s: snapshot %s has %d keys, want %d", what, id, len(v.d.Entries), len(want))
		}
		for i := range v.d.Entries {
			f, err := v.open(&v.d.Entries[i])
			mustOK(t, err)
			b, err := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
			if w, ok := want[f.Key]; err != nil || !ok || string(b) != w {
				t.Fatalf("%s: %q of %s differs: %v", what, f.Key, id, err)
			}
		}
		mustOK(t, v.Close())
		if _, frame, err := s.readSnapshotFrame(id); err != nil || !bytes.Equal(frame, x.frame[id]) {
			t.Fatalf("%s: the descriptor of %s differs: %v", what, id, err)
		}
	}
	for g, want := range x.gens {
		sum, r, err := s.VolumeDigest(x.vol, g)
		if err != nil || sum != sha256.Sum256(want) || r.Size != int64(len(want)) {
			t.Fatalf("%s: volume generation %d differs: %v", what, g, err)
		}
	}
	for g, want := range x.hosts {
		r, err := s.FileTreeOpenReader(x.tree, g)
		mustOK(t, err)
		mustOK(t, r.Check())
		out := filepath.Join(t.TempDir(), "tree")
		_, err = r.Export("", out, os.Getuid() == 0)
		mustOK(t, err)
		mustOK(t, r.Close())
		if got := df151Host(t, out, false); got != want {
			t.Fatalf("%s: tree generation %d:\n%s\nwant\n%s", what, g, got, want)
		}
	}
}

func df158Open(t *testing.T, names ...string) *Store {
	t.Helper()
	s, err := openBundles(names, false)
	mustOK(t, err)
	t.Cleanup(func() { closeBundles(s) })
	return s
}

func df158Verify(t *testing.T, dir string) {
	t.Helper()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	if r, err := s.Verify(true); err != nil || !r.OK() {
		t.Fatalf("verify: %v %+v", err, r.Issues)
	}
}

func df158SameFile(t *testing.T, what, a, b string) {
	t.Helper()
	x, err := os.ReadFile(a)
	mustOK(t, err)
	y, err := os.ReadFile(b)
	mustOK(t, err)
	if !bytes.Equal(x, y) {
		t.Fatalf("%s: %d and %d bytes that differ", what, len(x), len(y))
	}
}

// TestDF158Archive: with the store deleted, one archive gives every snapshot, volume generation and tree generation:
// in place, imported into a new store with every identity, and through the Python reader it carries, by itself.
// The same roots give the same bytes from the store, from the archive and from the importing store.
func TestDF158Archive(t *testing.T) {
	x := df158Make(t, 40<<20)
	name, st := x.write(t, "a.tar", x.s, nil, nil, archLZMA)
	raw, _ := x.write(t, "off.tar", x.s, nil, nil, archRaw)
	mustOK(t, x.s.Close())
	mustOK(t, os.RemoveAll(filepath.Join(x.dir, "store")))
	if len(st.Roots) != 12 || st.Roots[2].Base == "" || st.External != 0 {
		t.Fatalf("%+v", st)
	}
	rows, err := verifyArchives([]string{name})
	if err != nil || rows[0].ID != st.ID || rows[0].StoredOther != st.StoredOther || rows[0].MetadataBytes != st.MetadataBytes {
		t.Fatalf("verify: %v\n%+v\n%+v", err, rows, st)
	}
	v := df158Open(t, name)
	x.same(t, "in place", v)
	again, _ := x.write(t, "again.tar", v, nil, nil, archRaw)
	df158SameFile(t, "an archive of the archive", raw, again)

	dst := filepath.Join(x.dir, "dst")
	res, err := importArchiveFiles(dst, []string{name}, nil)
	if err != nil || len(res.Imported) != 12 {
		t.Fatalf("import: %+v: %v", res, err)
	}
	s, err := OpenStore(dst)
	mustOK(t, err)
	x.same(t, "imported", s)
	third, _ := x.write(t, "third.tar", s, nil, nil, archRaw)
	df158SameFile(t, "an archive of the importing store", raw, third)
	mustOK(t, s.Close())
	df158Verify(t, dst)
	if res, err = importArchiveFiles(dst, []string{name}, nil); err != nil || len(res.Imported) != 0 || len(res.Present) != 12 {
		t.Fatalf("second import: %+v: %v", res, err)
	}

	zipped, _ := x.write(t, "gzip.tar", v, nil, nil, archGzip)
	for _, n := range []string{raw, zipped} {
		_, err := verifyArchives([]string{n})
		mustOK(t, err)
	}
	x.python(t, zipped)
	x.python(t, name)
}

// python checks an archive with the reader inside it, taken out by archive/tar and run away from this repository.
func (x *df158Set) python(t *testing.T, names ...string) {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Log("no python3 here: the archive's own reader was not run")
		return
	}
	f, err := os.Open(names[0])
	mustOK(t, err)
	defer f.Close()
	dir := t.TempDir()
	reader := filepath.Join(dir, "reader.py")
	for r := tar.NewReader(f); ; {
		h, err := r.Next()
		mustOK(t, err)
		if h.Name == archivePrefix+"zs3archive.py" {
			b, err := io.ReadAll(r)
			mustOK(t, err)
			mustOK(t, os.WriteFile(reader, b, 0o644))
			break
		}
	}
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(py, append([]string{"-I", "-B", reader}, args...)...)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			var e *exec.ExitError
			errors.As(err, &e)
			t.Fatalf("python %v: %v\n%s", args, err, e.Stderr)
		}
		return string(out)
	}
	run(append([]string{"verify"}, names...)...)
	for id, want := range x.objs {
		out := filepath.Join(dir, "out")
		run(append([]string{"extract", "-r", id, "-o", out}, names...)...)
		tree := map[string]string{}
		for k, b := range want {
			if k, dir := strings.CutSuffix(k, "/"); dir {
				tree[k], b = "/", ""
			} else {
				tree[k] = b
			}
			for d := filepath.Dir(k); d != "."; d = filepath.Dir(d) {
				tree[d] = "/"
			}
		}
		df151Same(t, "python "+id, df151Tree(t, out), tree)
		mustOK(t, os.RemoveAll(out))
		if _, ok := want["a.txt"]; ok && run(append([]string{"cat", "-r", id, "-k", "a.txt"}, names...)...) != want["a.txt"] {
			t.Fatal("python cat")
		}
	}
	for g, want := range x.gens {
		out := filepath.Join(dir, "raw")
		run(append([]string{"extract", "-r", fmt.Sprintf("%s@%d", x.vol, g), "-o", out}, names...)...)
		if b, err := os.ReadFile(out); err != nil || !bytes.Equal(b, want) {
			t.Fatalf("python: volume generation %d differs", g)
		}
		mustOK(t, os.Remove(out))
	}
	owner := func(s string) string { // the reader does not set owners
		var out []string
		for _, l := range strings.Split(s, "\n") {
			if i := strings.LastIndex(l, ":"); i > 0 && !strings.HasPrefix(l, `"." `) {
				a, b, _ := strings.Cut(l[i:], " ")
				_ = a
				l = l[:strings.LastIndex(l[:i], " ")+1] + b
			}
			out = append(out, l)
		}
		return strings.Join(out, "\n")
	}
	for g, want := range x.hosts {
		out := filepath.Join(dir, "tree")
		run(append([]string{"extract", "-r", fmt.Sprintf("%s@%d", x.tree, g), "-o", out}, names...)...)
		if got := df151Host(t, out, false); owner(got) != owner(want) {
			t.Fatalf("python: tree generation %d:\n%s\nwant\n%s", g, got, want)
		}
		mustOK(t, exec.Command("chmod", "-R", "u+rwx", out).Run())
		mustOK(t, os.RemoveAll(out))
	}
}

// TestDF158Bases: an archive against a base holds only what the base lacks, names it by ID, opens only with it, and
// together they give everything. Merged, they are the archive that would have been written without a base. A part
// of an archive is an archive.
func TestDF158Bases(t *testing.T) {
	x := df158Make(t, 40<<20)
	all, err := x.s.archiveRoots()
	mustOK(t, err)
	old := func(r archiveRoot) bool {
		return r.ID == x.snaps[0] || r.Kind == "volume" && r.Generation <= 2 || r.Kind == "tree" && r.Generation == 1
	}
	first := slices.DeleteFunc(slices.Clone(all), func(r archiveRoot) bool { return !old(r) })
	second := slices.DeleteFunc(slices.Clone(all), func(r archiveRoot) bool { return old(r) || r.Generation == 3 || r.ID == x.snaps[2] })
	third := slices.DeleteFunc(slices.Clone(all), func(r archiveRoot) bool { return r.Generation != 3 && r.ID != x.snaps[2] })
	full, _ := x.write(t, "full.tar", x.s, nil, all, archGzip)
	a, _ := x.write(t, "1.tar", x.s, nil, first, archGzip)
	va := df158Open(t, a)
	b, sb := x.write(t, "2.tar", x.s, va, second, archGzip)
	vb := df158Open(t, a, b)
	c, sc := x.write(t, "3.tar", x.s, vb, third, archGzip)
	mustOK(t, x.s.Close())
	mustOK(t, os.RemoveAll(filepath.Join(x.dir, "store")))
	if len(sb.Bases) != 1 || len(sc.Bases) != 2 || sb.External == 0 || sc.ContentBytes > 100<<10 {
		t.Fatalf("%+v\n%+v", sb, sc)
	}
	_, err = verifyArchives([]string{c, a, b})
	mustOK(t, err)
	v := df158Open(t, b, c, a)
	x.same(t, "three archives", v)
	x.python(t, c, a, b)
	merged, _ := x.write(t, "merged.tar", v, nil, all, archGzip)
	df158SameFile(t, "merged", full, merged)

	for _, names := range [][]string{{b}, {c, b}, {a, c}, {a, a}} {
		if s, err := openBundles(names, false); err == nil {
			closeBundles(s)
			t.Fatalf("%d files opened without what they need", len(names))
		} else if names[0] != a && !errors.Is(err, errBundleBase) {
			t.Fatal(err)
		}
	}
	// A base that holds the same roots, but is another archive, is not the base.
	other, _ := x.write(t, "other.tar", va, nil, nil, archRaw)
	if _, err := openBundles([]string{b, other}, false); !errors.Is(err, errBundleBase) {
		t.Fatalf("another base: %v", err)
	}

	// Import in steps, and only a part.
	dst := filepath.Join(x.dir, "dst")
	_, err = importArchiveFiles(dst, []string{a}, nil)
	mustOK(t, err)
	res, err := importArchiveFiles(dst, []string{a, b, c}, nil)
	if err != nil || len(res.Present) != len(first) || len(res.Imported) != len(all)-len(first) {
		t.Fatalf("%+v: %v", res, err)
	}
	s, err := OpenStore(dst)
	mustOK(t, err)
	x.same(t, "imported", s)
	mustOK(t, s.Close())
	df158Verify(t, dst)

	part, _ := x.write(t, "part.tar", v, nil, []archiveRoot{{Kind: "snapshot", ID: x.snaps[2]}, {Kind: "volume", ID: x.vol, Generation: 3}}, archGzip)
	_, err = verifyArchives([]string{part})
	mustOK(t, err)
	p := df158Open(t, part)
	if _, frame, err := p.readSnapshotFrame(x.snaps[2]); err != nil || !bytes.Equal(frame, x.frame[x.snaps[2]]) {
		t.Fatalf("part: %v", err)
	}
	if sum, _, err := p.VolumeDigest(x.vol, 3); err != nil || sum != sha256.Sum256(x.gens[3]) {
		t.Fatalf("part: %v", err)
	}
	if n := len(p.bundles.snaps); n != 1 {
		t.Fatalf("part: %d snapshots", n)
	}
}

// TestDF158FromBundles: an archive written from a view of ordinary bundles, and one with a base that a tree or volume was
// pruned from the store since.
func TestDF158FromBundles(t *testing.T) {
	y := df151Bundles(t, 1<<20)
	v := df158Open(t, y.paths("s0.full", "s1.delta", "s2.changes", "v1.full", "v2.delta", "v3.delta")...)
	x := &df158Set{dir: t.TempDir()}
	name, _ := x.write(t, "a.tar", v, nil, nil, archLZMA)
	_, err := verifyArchives([]string{name})
	mustOK(t, err)
	a := df158Open(t, name)
	for _, id := range y.ids {
		_, want, err := v.readSnapshotFrame(id)
		mustOK(t, err)
		if _, got, err := a.readSnapshotFrame(id); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("descriptor: %v", err)
		}
	}
	for g, want := range y.gens {
		if sum, _, err := a.VolumeDigest(y.vol, g); err != nil || sum != sha256.Sum256(want) {
			t.Fatalf("generation %d: %v", g, err)
		}
	}

	// The store drops generation 1 after it was archived; generation 2 is then written against the archive alone.
	s, err := OpenStore(filepath.Join(x.dir, "s"))
	mustOK(t, err)
	defer s.Close()
	w, err := s.volumeCreateWriter(4<<20, VolumeGeometry{})
	mustOK(t, err)
	rng := rand.New(rand.NewPCG(158, 2))
	img := make([]byte, 4<<20)
	var r *VolumeRoot
	var base *Store
	for g := range 2 {
		p := df158Noise(rng, 500_000)
		copy(img[g<<20:], p)
		_, err = w.WriteAt(p, int64(g)<<20)
		mustOK(t, err)
		r, err = w.Commit()
		mustOK(t, err)
		if g == 0 {
			n, _ := x.write(t, "v1.tar", s, nil, nil, archLZMA)
			base = df158Open(t, n)
		}
	}
	mustOK(t, w.Close())
	mustOK(t, s.VolumeDeleteGeneration(r.Volume, 1))
	n, st := x.write(t, "v2.tar", s, base, nil, archLZMA)
	if len(st.Roots) != 1 || st.Roots[0].Base != "1" || st.ContentBytes > 510_000 {
		t.Fatalf("%+v", st)
	}
	both := df158Open(t, n, filepath.Join(x.dir, "v1.tar"))
	if sum, _, err := both.VolumeDigest(r.Volume, 2); err != nil || sum != sha256.Sum256(img) {
		t.Fatalf("generation 2: %v", err)
	}
	_, err = verifyArchives([]string{n, filepath.Join(x.dir, "v1.tar")})
	mustOK(t, err)
}

// df158Reseal writes the archive in b again with members changed by edit, and an index and an end that fit them: what a
// faulty writer, not a damaged disk, would leave.
func df158Reseal(t *testing.T, b []byte, edit func(name string, data []byte) []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	tw := tar.NewWriter(&out)
	var index []byte
	var end archiveEnd
	r := tar.NewReader(bytes.NewReader(b))
	k := 0
	var rows []byte
	a, err := openArchive(bytes.NewReader(b), int64(len(b)), "x")
	mustOK(t, err)
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		mustOK(t, err)
		data, err := io.ReadAll(r)
		mustOK(t, err)
		name := strings.TrimPrefix(h.Name, archivePrefix)
		if name == "index.bin" {
			data = edit(name, index)
			rows = data
		} else if name == "end.json" {
			id := sha256.Sum256(rows)
			end.Format, end.Size, end.SHA = archiveFormat, int64(len(rows)), hex.EncodeToString(id[:])
			data, _ = json.Marshal(end)
			data = append(append(data, bytes.Repeat([]byte{' '}, archiveEndSize-1-len(data))...), '\n')
		} else {
			data = edit(name, data)
		}
		h.Size = int64(len(data))
		mustOK(t, tw.WriteHeader(h))
		if name == "index.bin" {
			end.Offset = int64(out.Len())
		} else if name != "end.json" {
			row := a.rows[k]
			k++
			if row.codec == archRaw {
				row.raw = int64(len(data))
			}
			row.off, row.stored, row.sha = int64(out.Len()), int64(len(data)), sha256.Sum256(data)
			index = row.append(index)
		}
		_, err = tw.Write(data)
		mustOK(t, err)
	}
	mustOK(t, tw.Close())
	return out.Bytes()
}

// TestDF158Damage: a file cut anywhere does not open. After any changed byte, either verification says so or the
// byte is one of tar's own that nothing reads; every root that can still be read is exact, and an import of the
// damaged file publishes nothing.
func TestDF158Damage(t *testing.T) {
	x := df158Make(t, 0)
	name, _ := x.write(t, "a.tar", x.s, nil, nil, archLZMA)
	mustOK(t, x.s.Close())
	whole, err := os.ReadFile(name)
	mustOK(t, err)
	bad := filepath.Join(x.dir, "bad.tar")
	fails := func(what string, b []byte) error {
		t.Helper()
		mustOK(t, os.WriteFile(bad, b, 0o644))
		_, err := verifyArchives([]string{bad})
		if err == nil {
			t.Fatalf("%s: verified", what)
		}
		return err
	}
	for _, n := range []int{0, 1, 511, 512, 5000, len(whole) / 2, len(whole) - 2048, len(whole) - 1024, len(whole) - 512, len(whole) - 1} {
		if err := fails(fmt.Sprintf("cut at %d", n), whole[:n]); !errors.Is(err, errBundleCorrupt) {
			t.Fatalf("cut at %d: %v", n, err)
		}
		if s, err := openBundles([]string{bad}, false); err == nil {
			closeBundles(s)
			t.Fatalf("a file cut at %d opened", n)
		}
	}
	a, err := openArchive(bytes.NewReader(whole), int64(len(whole)), "a")
	mustOK(t, err)
	content := map[string][2]int64{"index": {int64(len(whole)) - 2048 - 512, 512}}
	for i, r := range a.rows {
		content[fmt.Sprintf("member %d (%d)", i, r.typ)] = [2]int64{r.off, r.stored}
	}
	rng := rand.New(rand.NewPCG(158, 3))
	for what, at := range content {
		b := slices.Clone(whole)
		b[at[0]+rng.Int64N(at[1])] ^= 1 << rng.IntN(8)
		if strings.HasPrefix(what, "index") {
			b = slices.Clone(whole)
			b[binary.BigEndian.Uint64(a.rows[len(a.rows)-1].append(nil)[16:])+uint64(a.rows[len(a.rows)-1].stored+511)&^511+512] ^= 1
		}
		fails(what, b)
		// The damage is confined to its member: other roots stay exact, no read returns wrong bytes.
		s, err := openBundles([]string{bad}, false)
		if err != nil {
			continue
		}
		for id, want := range x.objs {
			v, err := s.SnapshotOpenView(id)
			if err != nil {
				continue
			}
			for i := range v.d.Entries {
				if f, err := v.open(&v.d.Entries[i]); err == nil {
					if got, err := io.ReadAll(io.NewSectionReader(f, 0, f.Size)); err == nil && string(got) != want[f.Key] {
						t.Fatalf("%s: wrong bytes for %q", what, f.Key)
					}
				}
			}
			v.Close()
		}
		closeBundles(s)
	}
	// Damage to one content block: the import stops and leaves no root.
	b := slices.Clone(whole)
	b[a.blocks[0].off+100] ^= 4
	mustOK(t, os.WriteFile(bad, b, 0o644))
	dst := filepath.Join(x.dir, "dst")
	if _, err := importArchiveFiles(dst, []string{bad}, nil); !errors.Is(err, errBundleCorrupt) {
		t.Fatalf("import of a damaged archive: %v", err)
	}
	s, err := OpenStore(dst)
	mustOK(t, err)
	if r, err := s.archiveRoots(); err != nil || len(r) != 0 {
		t.Fatalf("a failed import left %v: %v", r, err)
	}
	mustOK(t, s.Close())
	_, err = importArchiveFiles(dst, []string{name}, nil) // the rest of it is reused
	mustOK(t, err)
	df158Verify(t, dst)

	// Two damaged copies give the archive back, unless they are damaged in the same place.
	copies := []string{filepath.Join(x.dir, "c1"), filepath.Join(x.dir, "c2")}
	b = slices.Clone(whole[:len(whole)-700]) // no end
	b[a.blocks[1].off] ^= 1
	b[a.rows[2].off+50] ^= 1
	b[1000] ^= 1 // in the README
	mustOK(t, os.WriteFile(copies[0], b, 0o644))
	b = slices.Clone(whole)
	b[a.blocks[0].off+a.blocks[0].stored-1] ^= 1
	b[a.rows[3].off] ^= 1
	b[100] ^= 1 // in a tar header
	mustOK(t, os.WriteFile(copies[1], b, 0o644))
	fixed := filepath.Join(x.dir, "fixed.tar")
	if st, n, err := repairArchive(copies, fixed); err != nil || n != 3 || st.Status != "repaired" {
		t.Fatalf("repair: %d %+v %v", n, st, err)
	}
	df158SameFile(t, "repaired", name, fixed)
	b[a.blocks[1].off+5] ^= 1
	mustOK(t, os.WriteFile(copies[1], b, 0o644))
	mustOK(t, os.Remove(fixed))
	if _, _, err := repairArchive(copies, fixed); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%d bytes at %d", a.blocks[1].stored, a.blocks[1].off)) {
		t.Fatalf("repair of what no copy has: %v", err)
	}
	if _, err := os.Lstat(fixed); err == nil {
		t.Fatal("a failed repair left a file")
	}

	// A well-formed file that says something else.
	same := func(_ string, d []byte) []byte { return d }
	if got := df158Reseal(t, whole, same); !bytes.Equal(got, whole) {
		t.Fatal("the test's own writer differs")
	}
	head := func(old, new string) func(string, []byte) []byte {
		return func(name string, d []byte) []byte {
			if name == "archive.json" {
				if !bytes.Contains(d, []byte(old)) {
					t.Fatalf("no %s in %s", old, d)
				}
				return bytes.Replace(d, []byte(old), []byte(new), 1)
			}
			return d
		}
	}
	lines := func(old, new string) func(string, []byte) []byte {
		return func(name string, d []byte) []byte {
			if !strings.HasPrefix(name, "catalog/") {
				return d
			}
			row := archiveRow{codec: archLZMA, stored: int64(len(d)), raw: int64(binary.LittleEndian.Uint64(d[5:]))}
			raw, err := decodeArchiveBlock(&row, d)
			mustOK(t, err)
			if len(old) != len(new) || !bytes.Contains(raw, []byte(old)) {
				t.Fatalf("no %s", old)
			}
			x := encodeArchiveBlock(bytes.Replace(raw, []byte(old), []byte(new), 1), archLZMA)
			return x.data
		}
	}
	for _, c := range []struct {
		what string
		edit func(string, []byte) []byte
		says string
	}{
		{"a later version", head(`"version": 1`, `"version": 2`), "version 2 is not supported"},
		{"an unknown feature", head(`"features": []`, `"features": ["later"]`), "later"},
		{"an unknown base", head(`"bases": []`, `"bases": ["`+strings.Repeat("ab", 32)+`"]`), "base"},
		{"another digest", head(`"descriptor_sha256": "`, `"descriptor_sha256": "00`), "bad root"},
		{"another creation time", head(`"created": "20`, `"created": "19`), "does not give its descriptor"},
		{"a file of another size in the catalog", lines(`"size":3,`, `"size":4,`), "catalog"},
		{"another key", lines(`"k":"a.txt"`, `"k":"a.tyt"`), "does not give its descriptor"},
		{"a map that is off", lines(`[[0,`, `[[4,`), "catalog"},
	} {
		if err := fails(c.what, df158Reseal(t, whole, c.edit)); !strings.Contains(err.Error(), c.says) {
			t.Fatalf("%s: %v", c.what, err)
		}
	}
}

// TestDF158ImportConflicts: an import never changes a root the store has. A volume continues only from a generation
// both hold; a crash at any step leaves whole roots only, and the next run adds the rest.
func TestDF158ImportConflicts(t *testing.T) {
	x := df158Make(t, 0)
	name, _ := x.write(t, "a.tar", x.s, nil, nil, archLZMA)
	first, _ := x.write(t, "first.tar", x.s, nil, []archiveRoot{{Kind: "volume", ID: x.vol, Generation: 1}, {Kind: "tree", ID: x.tree, Generation: 1}}, archLZMA)
	mustOK(t, x.s.Close())
	dst := filepath.Join(x.dir, "dst")
	_, err := importArchiveFiles(dst, []string{first}, nil)
	mustOK(t, err)
	s, err := OpenStore(dst)
	mustOK(t, err)
	head, err := s.VolumeRootAt(x.vol, 0)
	mustOK(t, err)
	w, err := s.volWriter(head, 0) // its own generation 2
	mustOK(t, err)
	_, err = w.WriteAt([]byte("mine"), 0)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	mustOK(t, s.Close())
	if _, err := importArchiveFiles(dst, []string{name}, nil); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("a diverged volume: %v", err)
	}
	s, err = OpenStore(dst)
	mustOK(t, err)
	if r, _ := s.archiveRoots(); len(r) != 3 {
		t.Fatalf("a refused import left %v", r)
	}
	p := make([]byte, 4)
	rd, err := s.VolumeOpenReader(x.vol, 2)
	mustOK(t, err)
	if _, err := rd.ReadAt(p, 0); err != nil || string(p) != "mine" {
		t.Fatalf("%q %v", p, err)
	}
	mustOK(t, rd.Close())
	mustOK(t, s.Close())

	for _, point := range []string{hookBundleChunk, hookBundleChunksDone, hookBundleManifestsDone, hookVolumeRootStaged, hookArchiveRoot} {
		dst := filepath.Join(x.dir, "crash-"+point)
		n := 0
		testHook = func(p string) {
			if p == point {
				if n++; n == 2 || point != hookBundleChunk && point != hookVolumeRootStaged && point != hookArchiveRoot {
					testHook = nil
					panic("cut")
				}
			}
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s: no cut", point)
				}
			}()
			importArchiveFiles(dst, []string{name}, nil)
		}()
		testHook = nil
		s, err := OpenStore(dst)
		mustOK(t, err)
		v := df158Open(t, name)
		roots, err := s.archiveRoots()
		mustOK(t, err)
		for _, r := range roots { // whole, whatever is there
			if need, err := s.archiveMissing(v.bundles, r); err != nil || need {
				t.Fatalf("%s: %+v: %v", point, r, err)
			}
		}
		mustOK(t, s.Close())
		df158Verify(t, dst)
		res, err := importArchiveFiles(dst, []string{name}, nil)
		if err != nil || len(res.Present) != len(roots) {
			t.Fatalf("%s: %+v: %v", point, res, err)
		}
		s, err = OpenStore(dst)
		mustOK(t, err)
		x.same(t, point, s)
		mustOK(t, s.Close())
	}
}

// TestDF158Online: a running server streams the same archive the closed store gives; what the archive needs cannot be
// deleted meanwhile, and a broken stream leaves no file. The command line does all of it.
func TestDF158Online(t *testing.T) {
	x := df158Make(t, 0)
	name, _ := x.write(t, "a.tar", x.s, nil, nil, archLZMA)
	creds := Credentials{AccessKeyID: "a", SecretAccessKey: "s"}
	ts := httptest.NewServer(NewServer(x.s, creds, defaultRegion))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: defaultRegion, HTTPClient: ts.Client()}
	out := filepath.Join(x.dir, "online.tar")
	st, err := fetchArchive(cfg, url.Values{"all": {"1"}}, out)
	if err != nil || len(st.Roots) != 12 {
		t.Fatalf("%+v: %v", st, err)
	}
	df158SameFile(t, "online", name, out)
	if _, err := fetchArchive(cfg, url.Values{"all": {"1"}}, out); err == nil {
		t.Fatal("an existing file was replaced")
	}
	for q, says := range map[string]string{"snapshot=" + newUUIDv7(): "NoSuchSnapshot", "volume=" + x.vol + "@77": "NoSuchVolume", "tree=" + newUUIDv7() + "@all": "500", "volume=x": "InvalidArgument", "": "InvalidArgument",
		"all=1&compression=zstd": "InvalidArgument"} {
		v, _ := url.ParseQuery(q)
		if _, err := fetchArchive(cfg, v, filepath.Join(x.dir, "no")); err == nil || !strings.Contains(err.Error(), says) {
			t.Fatalf("%q: %v", q, err)
		}
	}
	if m, _ := filepath.Glob(filepath.Join(x.dir, "no*")); len(m) > 0 {
		t.Fatalf("left behind: %v", m)
	}
	pinned := false
	_, err = writeArchive(x.s, nil, st.Roots, io.Discard, archiveOptions{codec: archRaw, pinned: func() {
		pinned = true
		if err := x.s.deleteSnapshot(x.snaps[0]); !errors.Is(err, errSnapshotBusy) {
			t.Errorf("a snapshot being archived: %v", err)
		}
		if err := x.s.VolumeDeleteGeneration(x.vol, 1); !errors.Is(err, errVolumeBusy) {
			t.Errorf("a volume generation being archived: %v", err)
		}
		if err := x.s.FileTreeDeleteGeneration(x.tree, 1); !errors.Is(err, errVolumeBusy) {
			t.Errorf("a tree generation being archived: %v", err)
		}
	}})
	if err != nil || !pinned {
		t.Fatal(err)
	}
	ts.Close()
	mustOK(t, x.s.Close())

	bin := buildZeros3Binary(t)
	run := func(ok bool, args ...string) string {
		t.Helper()
		b, err := exec.Command(bin, append([]string{"archive"}, args...)...).Output()
		if (err == nil) != ok {
			t.Fatalf("%v: %v\n%s", args, err, b)
		}
		return string(b)
	}
	store, at := filepath.Join(x.dir, "store"), func(n string) string { return filepath.Join(x.dir, n) }
	run(true, "create", "-store", store, "-all", "-out", at("cli.tar"))
	df158SameFile(t, "cli", name, at("cli.tar"))
	run(true, "create", "-store", store, "-snapshot", x.snaps[0], "-tree", x.tree+"@1", "-out", at("one.tar"))
	run(true, "create", "-store", store, "-snapshot", x.snaps[1], "-volume", x.vol+"@all", "-tree", x.tree, "-base", at("one.tar"), "-out", at("two.tar"))
	run(false, "inspect", at("two.tar"))
	if s := run(true, "inspect", at("two.tar"), at("one.tar")); strings.Count(s, `"archive":`) != 2 {
		t.Fatal(s)
	}
	run(true, "verify", at("two.tar"), at("one.tar"))
	if got := run(true, "cat", "-snapshot", x.snaps[1], "-key", "d/new", at("two.tar"), at("one.tar")); got != "one" {
		t.Fatalf("cat: %q", got)
	}
	if got := run(true, "create", "-from", at("two.tar"), "-from", at("one.tar"), "-snapshot", x.snaps[1], "-out", "-"); !strings.HasPrefix(got, archivePrefix) {
		t.Fatal("no archive on stdout")
	}
	run(true, "import", "-store", at("cli-store"), at("one.tar"), at("two.tar"))
	run(false, "create", "-store", store, "-out", at("nothing.tar"))
	run(false, "create", "-store", store, "-volume", newUUIDv7()+"@all", "-out", at("nothing.tar"))
	df158Verify(t, at("cli-store"))
}

// TestDF158Rows: rows a snapshot's manifests do not give, and an odd history, survive.
func TestDF158Rows(t *testing.T) {
	x := &df158Set{dir: t.TempDir()}
	s, err := OpenStore(filepath.Join(x.dir, "s"))
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for i := range 6 {
		_, err := s.PutObject("b", fmt.Sprint(i), fmt.Appendf(nil, "body %d", i), "a/b", nil)
		mustOK(t, err)
	}
	ents, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	ents[2].ContentType, ents[3].ETag = "other/type", "other"
	at := time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC)
	want := map[string][]byte{}
	add := func(e []snapshotEntryV1, at time.Time) {
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: at, SourceBucket: "b", Entries: e}
		mustOK(t, s.publishSnapshot(d))
		_, want[d.SnapshotID], err = s.readSnapshotFrame(d.SnapshotID)
		mustOK(t, err)
	}
	add(ents, at)
	add(ents, at)                                       // the same time and content
	add(ents[1:], at.Add(1))                            //
	add(append(ents[:1:1], ents[2:]...), at.Add(2))     // a key that comes back
	add(ents[:0:0], at.Add(3))                          //
	add(nil, at.Add(4))                                 // null instead of an empty list
	add(ents, at.Add(5).In(time.FixedZone("", 2*3600))) // written with its zone
	name, st := x.write(t, "a.tar", s, nil, nil, archLZMA)
	if len(st.Roots) != 7 || st.Roots[1].Base == "" {
		t.Fatalf("%+v", st)
	}
	_, err = verifyArchives([]string{name})
	mustOK(t, err)
	v := df158Open(t, name)
	for _, id := range append(slices.Sorted(maps.Keys(want)), slices.Sorted(maps.Keys(want))...) {
		if _, got, err := v.readSnapshotFrame(id); err != nil || !bytes.Equal(got, want[id]) {
			t.Fatalf("%s: %v\n%s\n%s", id, err, got, want[id])
		}
	}
}

// FuzzDF158Archive: whatever the file, opening it fails or gives a view that returns only bytes with the digest they
// were asked for.
func FuzzDF158Archive(f *testing.F) {
	dir := f.TempDir()
	ok := func(err error) {
		if err != nil {
			f.Fatal(err)
		}
	}
	s, err := OpenStore(filepath.Join(dir, "s"))
	ok(err)
	ok(s.CreateBucket("b"))
	_, err = s.PutObject("b", "k", bytes.Repeat([]byte("content "), 100), "", nil)
	ok(err)
	ents, err := s.captureSnapshotEntries("b", "")
	ok(err)
	ok(s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ents}))
	roots, err := s.archiveRoots()
	ok(err)
	var b bytes.Buffer
	_, err = writeArchive(s, nil, roots, &b, archiveOptions{codec: archLZMA, workers: 1})
	ok(err)
	ok(s.Close())
	whole := b.Bytes()
	a, err := openArchive(bytes.NewReader(whole), int64(len(whole)), "x")
	ok(err)
	// The input replaces the content of one member; the digests over it are made to fit, so that what is behind them is reached.
	for i, r := range a.rows {
		f.Add(uint8(i), whole[r.off:r.off+r.stored])
	}
	var index []byte
	for i := range a.rows {
		index = a.rows[i].append(index)
	}
	f.Add(uint8(len(a.rows)), index)
	f.Fuzz(func(t *testing.T, member uint8, data []byte) {
		file := slices.Clone(whole)
		rows := slices.Clone(a.rows)
		idx := slices.Clone(index)
		if int(member) < len(rows) {
			r := &rows[member]
			r.off, r.stored, r.sha = int64(len(file)), int64(len(data)), sha256.Sum256(data)
			if r.codec == archRaw {
				r.raw = r.stored
			}
			file = append(file, data...)
			file = append(file, make([]byte, -len(file)&511)...)
			moved := *r
			rows = append(slices.Delete(rows, int(member), int(member)+1), moved)
			idx = nil
			for i := range rows {
				idx = rows[i].append(idx)
			}
		} else {
			idx = data
		}
		file = append(file, make([]byte, 512)...)
		id := sha256.Sum256(idx)
		end, _ := json.Marshal(archiveEnd{archiveFormat, int64(len(file)), int64(len(idx)), hex.EncodeToString(id[:])})
		file = append(append(file, idx...), make([]byte, -len(idx)&511+512)...)
		file = append(append(file, end...), bytes.Repeat([]byte{' '}, archiveEndSize-len(end))...)
		file = append(file, make([]byte, 1024)...)
		name := filepath.Join(t.TempDir(), "x")
		mustOK(t, os.WriteFile(name, file, 0o644))
		s, err := openBundles([]string{name}, false)
		if err != nil {
			return
		}
		defer closeBundles(s)
		x := s.bundles.archives[0]
		for i := range int(x.hdr.Records) {
			if b, err := x.record(i); err == nil && sha256.Sum256(b) != [32]byte(x.rec(i)) {
				t.Fatal("a record with another digest")
			}
		}
		for id, sn := range s.bundles.snaps {
			if _, frame, err := s.readSnapshotFrame(id); err == nil && sha256.Sum256(frame) != sn.sha {
				t.Fatal("a descriptor with another digest")
			}
		}
		verifyArchives([]string{name})
	})
}
