package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"net/http"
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

// df151Tree reads a directory tree: path to content ("/" for a directory).
func df151Tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	mustOK(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			out[rel] = "/"
			return nil
		}
		b, err := os.ReadFile(p)
		out[rel] = string(b)
		return err
	}))
	return out
}

func df151Same(t *testing.T, what string, got, want map[string]string) {
	t.Helper()
	for k := range want {
		if g, ok := got[k]; !ok || g != want[k] {
			t.Fatalf("%s: %q: present %v, %d bytes, want %d", what, k, ok, len(g), len(want[k]))
		}
	}
	if len(got) != len(want) {
		t.Fatalf("%s: %d entries, want %d", what, len(got), len(want))
	}
}

// df151NoCatalog is a tree without the part that names the time of the export.
func df151NoCatalog(m map[string]string) map[string]string {
	m = maps.Clone(m)
	delete(m, ".zeros3/catalog.json")
	return m
}

func df151Blocks(t *testing.T, name string) int64 {
	t.Helper()
	out, err := exec.Command("stat", "-c", "%b", name).Output()
	mustOK(t, err)
	var n int64
	fmt.Sscan(string(out), &n)
	return n * 512
}

type df151Set struct {
	dir   string
	files map[string]string            // bundle name to path
	trees map[string]map[string]string // snapshot name to its tree, built from the bodies
	ids   map[string]string
	vol   string
	gens  map[uint64][]byte
}

// df151Bundles (a log of 40 MiB has a paged chunk list) writes three snapshots and three volume generations of a store as bundles and deletes the store.
func df151Bundles(t *testing.T, logSize int) df151Set {
	t.Helper()
	x := df151Set{dir: t.TempDir(), files: map[string]string{}, trees: map[string]map[string]string{}, ids: map[string]string{}, gens: map[uint64][]byte{}}
	src := filepath.Join(x.dir, "src")
	s, err := OpenStore(src)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(151, 1))
	noise := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		return b
	}
	sparse := make([]byte, 5<<20+100) // holes between data that ends anywhere
	copy(sparse[1<<20:], noise(70_001))
	copy(sparse[3<<20+77:], noise(33_333))
	long := []byte{}
	df145Append(t, s, "long.log", &long, b4Body(1511, logSize))
	objs := map[string][]byte{"a.txt": []byte("one"), "d/e/f.bin": noise(700_000), "d/empty": {}, "d/dir/": {}, "disk.img": sparse, "zeros": make([]byte, 1<<20), "long.log": long}
	for _, k := range slices.Sorted(maps.Keys(objs)) {
		if k != "long.log" {
			_, err := s.PutObject("b", k, objs[k], "text/x", map[string]string{"k": k})
			mustOK(t, err)
		}
	}
	snap := func(name string) {
		x.ids[name] = df140Snap(t, s, "b")
		tree := map[string]string{".zeros3": "/", "d": "/", "d/e": "/", "d/dir": "/"}
		for k, v := range objs {
			if !strings.HasSuffix(k, "/") {
				tree[k] = string(v)
			}
		}
		x.trees[name] = tree
	}
	put := func(k string, b []byte) {
		_, err := s.PutObject("b", k, b, "text/x", nil)
		mustOK(t, err)
		objs[k] = b
	}
	write := func(name string, fn func(w io.Writer) error) {
		var b bytes.Buffer
		mustOK(t, fn(&b))
		x.files[name] = filepath.Join(x.dir, name)
		mustOK(t, os.WriteFile(x.files[name], b.Bytes(), 0o644))
	}
	snap("s0")
	put("a.txt", []byte("two"))
	put("d/new", noise(300_000))
	df145Append(t, s, "long.log", &long, noise(200_000))
	objs["long.log"] = long
	snap("s1")
	put("d/e/f.bin", append(slices.Clone(objs["d/e/f.bin"]), "tail"...))
	snap("s2")
	write("s0.full", func(w io.Writer) error { _, err := s.exportBundle(x.ids["s0"], w, true); return err })
	write("s1.delta", func(w io.Writer) error { _, err := s.exportDelta(x.ids["s0"], x.ids["s1"], w, true); return err })
	write("s2.changes", func(w io.Writer) error {
		_, err := s.exportDeltaMode(x.ids["s1"], x.ids["s2"], w, false, true)
		return err
	})
	img := make([]byte, 6<<20+4096)
	w, err := s.volumeCreateWriter(int64(len(img)), VolumeGeometry{4096, 16})
	mustOK(t, err)
	for g := uint64(1); g <= 3; g++ {
		for range 3 {
			p, off := noise(1+rng.IntN(90_000)), rng.IntN(5<<20)
			copy(img[off:], p)
			_, err := w.WriteAt(p, int64(off))
			mustOK(t, err)
		}
		mustOK(t, w.WriteZeroes(2<<20, 64<<10))
		clear(img[2<<20 : 2<<20+64<<10])
		r, err := w.Commit()
		mustOK(t, err)
		x.vol, x.gens[g] = r.Volume, slices.Clone(img)
		name, base := "v1.full", g-1
		if g > 1 {
			name = fmt.Sprintf("v%d.delta", g)
		}
		write(name, func(w io.Writer) error { _, err := s.VolumeBundleExport(x.vol, g, base, w); return err })
	}
	mustOK(t, w.Close())
	mustOK(t, s.Close())
	mustOK(t, os.RemoveAll(src))
	return x
}

func (x df151Set) paths(names ...string) (out []string) {
	for _, n := range names {
		out = append(out, x.files[n])
	}
	return out
}

// TestDF151BundlesInPlace: with the store gone, a full bundle and its deltas give every snapshot and generation,
// in any file order, as a directory, a tar and single reads; nothing else is left behind.
func TestDF151BundlesInPlace(t *testing.T) {
	x := df151Bundles(t, 40<<20)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	s, err := openBundles(x.paths("v3.delta", "s2.changes", "v1.full", "s1.delta", "v2.delta", "s0.full"), true)
	mustOK(t, err)
	if len(s.bundles.nodes) == 0 {
		t.Fatal("the fixture has no paged chunk list")
	}
	if rows := s.bundles.list(); len(rows) != 6 {
		t.Fatalf("listed %+v", rows)
	}
	for name, want := range x.trees {
		out := filepath.Join(x.dir, "out-"+name)
		res, err := s.SnapshotExport(x.ids[name], out, SnapshotExportOptions{})
		mustOK(t, err)
		if res.Files != len(want)-4 || res.Dirs != 4 {
			t.Fatalf("%s: %+v", name, res)
		}
		df151Same(t, name, df151NoCatalog(df151Tree(t, out)), want)
		df140ViewRestore(t, out) // the catalog agrees with the files
		if n := df151Blocks(t, filepath.Join(out, "disk.img")); n > 200<<10 {
			t.Fatalf("disk.img takes %d bytes", n)
		}
		if n := df151Blocks(t, filepath.Join(out, "zeros")); n > 8<<10 {
			t.Fatalf("zeros takes %d bytes", n)
		}
		var b bytes.Buffer
		_, err = s.SnapshotTar(x.ids[name], SnapshotExportOptions{}, &b, nil)
		mustOK(t, err)
		if b.Len() > 47<<20 {
			t.Fatalf("the tar holds the zeros: %d bytes", b.Len())
		}
		mustOK(t, os.RemoveAll(out))
		mustOK(t, os.Mkdir(out, 0o755))
		cmd := exec.Command("tar", "-xf", "-", "-C", out)
		cmd.Stdin = bytes.NewReader(b.Bytes())
		if msg, err := cmd.CombinedOutput(); err != nil || len(msg) > 0 {
			t.Fatalf("tar: %v: %s", err, msg)
		}
		df151Same(t, name+" by the system's tar", df151NoCatalog(df151Tree(t, out)), want)
		if n := df151Blocks(t, filepath.Join(out, "disk.img")); n > 1200<<10 {
			t.Fatalf("disk.img takes %d bytes after tar", n)
		}
		mustOK(t, os.RemoveAll(out))
		_, err = extractTar(&b, out)
		mustOK(t, err)
		df151Same(t, name+" by tar", df151NoCatalog(df151Tree(t, out)), want)
		mustOK(t, os.RemoveAll(out))
	}
	f, err := s.SnapshotOpenFile(x.ids["s2"], "d/e/f.bin")
	mustOK(t, err)
	p := make([]byte, 1000)
	_, err = f.ReadAt(p, 555_555)
	if err != nil || string(p) != x.trees["s2"]["d/e/f.bin"][555_555:556_555] {
		t.Fatalf("ranged read: %v", err)
	}
	for g, want := range x.gens {
		sum, _, err := s.VolumeDigest(x.vol, g)
		if err != nil || sum != sha256.Sum256(want) {
			t.Fatalf("generation %d differs: %v", g, err)
		}
		out := filepath.Join(x.dir, "raw")
		_, _, err = s.VolumeExportRaw(x.vol, g, out)
		mustOK(t, err)
		if b, err := os.ReadFile(out); err != nil || !bytes.Equal(b, want) {
			t.Fatalf("raw image of generation %d differs: %v", g, err)
		}
		mustOK(t, os.Remove(out))
	}
	// It is read-only.
	if _, err := s.VolumeCreate(1<<20, VolumeGeometry{}); err == nil {
		t.Fatal("a volume was created in a view of bundles")
	}
	mustOK(t, closeBundles(s))
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
}

// TestDF151BundleRefusals: a missing base, damage anywhere and a short file are refused, or, when only a payload
// is damaged and the files were opened without the whole check, exactly the reads that need it fail.
func TestDF151BundleRefusals(t *testing.T) {
	x := df151Bundles(t, 1<<20)
	for _, set := range [][]string{{"s1.delta"}, {"s0.full", "s2.changes"}, {"v1.full", "v3.delta"}, {"v2.delta", "s0.full"}} {
		if _, err := openBundles(x.paths(set...), false); !errors.Is(err, errBundleBase) {
			t.Fatalf("%v: %v", set, err)
		}
	}
	bad := filepath.Join(x.dir, "bad")
	for _, name := range []string{"s0.full", "s1.delta", "s2.changes", "v1.full", "v2.delta"} {
		good, err := os.ReadFile(x.files[name])
		mustOK(t, err)
		open := func(b []byte, verify bool) (*Store, error) {
			mustOK(t, os.WriteFile(bad, b, 0o644))
			names := []string{bad}
			switch name {
			case "s1.delta":
				names = append(names, x.files["s0.full"])
			case "s2.changes":
				names = append(names, x.files["s0.full"], x.files["s1.delta"])
			case "v2.delta":
				names = append(names, x.files["v1.full"])
			}
			return openBundles(names, verify)
		}
		s, err := open(good, true)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		recs := s.bundles.files[0].recs
		mustOK(t, closeBundles(s))
		for _, n := range []int{1, 40, len(good) / 2} {
			for _, verify := range []bool{false, true} {
				if s, err := open(good[:len(good)-n], verify); err == nil {
					closeBundles(s)
					t.Fatalf("%s without its last %d bytes was opened (verify %v)", name, n, verify)
				}
			}
		}
		rng := rand.New(rand.NewPCG(151, 2))
		for range 40 {
			b := bytes.Clone(good)
			b[rng.IntN(len(b))] ^= 1 << rng.IntN(8)
			if s, err := open(b, true); err == nil {
				closeBundles(s)
				t.Fatalf("%s: a flipped bit was accepted", name)
			}
		}
		for range 10 { // a payload, without the whole check
			r := recs[rng.IntN(len(recs))]
			b := bytes.Clone(good)
			b[r.off+rng.Int64N(int64(r.stored))] ^= 0x10
			s, err := open(b, false)
			mustOK(t, err)
			failed := 0
			for _, sum := range s.bundles.files[0].sums {
				data, err := s.casRead(sum)
				if err != nil {
					failed++
				} else if sha256.Sum256(data) != sum {
					t.Fatalf("%s: wrong bytes returned", name)
				}
			}
			if failed != 1 {
				t.Fatalf("%s: %d chunks failed, want 1", name, failed)
			}
			mustOK(t, closeBundles(s))
		}
	}
}

// TestDF151ExportNames: raw names in a directory and in a tar, checked with an independent reader; a refused or
// failed export leaves nothing at the destination or beside it.
func TestDF151ExportNames(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	long := strings.Repeat("ü", 120) + "/" + strings.Repeat("x", 200) + "/f"
	objs := map[string]string{"plain": "1", "a": "file", "a/b": "under", "x//y": "2", "../up": "3", long: "4", "caf\u00e9": "5", "cafe\u0301": "6",
		"con.txt": "7", "dir/trailing.": "8", "q?": "9", "Q/lower": "10", "q/upper": "11", "lpt1": "12", "com10": "13", ".zeros3/catalog.json": "14", "new\nline": "15"}
	for k, v := range objs {
		_, err := s.PutObject("b", k, []byte(v), "", nil)
		mustOK(t, err)
	}
	id := df140Snap(t, s, "b")
	for _, c := range []struct {
		portable bool
		opaque   []string
	}{
		{false, []string{"a", "x//y", "../up", ".zeros3/catalog.json"}},
		{true, []string{"a", "x//y", "../up", ".zeros3/catalog.json", "con.txt", "dir/trailing.", "q?", "Q/lower", "q/upper", "lpt1", "new\nline"}},
	} {
		dir := t.TempDir()
		opt := SnapshotExportOptions{Portable: c.portable}
		for _, tarred := range []bool{false, true} {
			var err error
			out := filepath.Join(dir, "strict")
			if tarred {
				var b bytes.Buffer
				_, err = s.SnapshotTar(id, opt, &b, func() { t.Fatal("a refused export was started") })
				if b.Len() != 0 {
					t.Fatal("a refused tar has bytes")
				}
			} else {
				_, err = s.SnapshotExport(id, out, opt)
			}
			if !errors.Is(err, errSnapExportConflict) {
				t.Fatalf("strict: %v", err)
			}
		}
		opt.Catalog = true
		_, err := s.SnapshotExport(id, filepath.Join(dir, "one"), opt)
		mustOK(t, err)
		var b bytes.Buffer
		_, err = s.SnapshotTar(id, opt, &b, nil)
		mustOK(t, err)
		archive := b.Bytes()
		res, err := extractTar(bytes.NewReader(archive), filepath.Join(dir, "two"))
		mustOK(t, err)
		if res.Opaque != len(c.opaque) {
			t.Fatalf("portable %v: %d opaque, want %d: %q", c.portable, res.Opaque, len(c.opaque), res.Conflicts)
		}
		for _, d := range []string{"one", "two"} {
			got := df140ViewRestore(t, filepath.Join(dir, d))
			for k, v := range objs {
				if string(got[k]) != v {
					t.Fatalf("%s: %q is %q, want %q", d, k, got[k], v)
				}
				if b, err := os.ReadFile(filepath.Join(dir, d, k)); !slices.Contains(c.opaque, k) && (err != nil || string(b) != v) {
					t.Fatalf("%s: %q is not at its path: %v", d, k, err)
				}
			}
			if len(got) != len(objs) {
				t.Fatalf("%d keys", len(got))
			}
		}
		df151Same(t, "tar and directory", df151NoCatalog(df151Tree(t, filepath.Join(dir, "two"))), df151NoCatalog(df151Tree(t, filepath.Join(dir, "one"))))
		// The system's tar agrees with ours.
		sys := filepath.Join(dir, "sys")
		mustOK(t, os.Mkdir(sys, 0o755))
		cmd := exec.Command("tar", "-xf", "-", "-C", sys)
		cmd.Stdin = bytes.NewReader(archive)
		if out, err := cmd.CombinedOutput(); err != nil || len(out) > 0 {
			t.Fatalf("tar: %v: %s", err, out)
		}
		df151Same(t, "system tar", df151Tree(t, sys), df151Tree(t, filepath.Join(dir, "two")))
		// Cut anywhere, or with a changed byte in a file, nothing appears.
		rng := rand.New(rand.NewPCG(151, 3))
		for i := range 40 {
			a := bytes.Clone(archive)
			if i%2 == 0 {
				a = a[:rng.IntN(len(a)-1024)]
			} else {
				at := bytes.Index(a, []byte("under\x00")) // the content of a/b
				a[at+rng.IntN(5)] ^= 1
			}
			if _, err := extractTar(bytes.NewReader(a), filepath.Join(dir, "cut")); err == nil {
				t.Fatalf("damaged archive %d accepted", i)
			}
		}
		if ents, _ := os.ReadDir(dir); len(ents) != 3 {
			t.Fatalf("left behind: %v", ents)
		}
	}
	// An archive with a member outside the destination is refused before it is written.
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	mustOK(t, tw.WriteHeader(&tar.Header{Name: "../out", Mode: 0o644}))
	mustOK(t, tw.Close())
	if _, err := extractTar(&b, filepath.Join(t.TempDir(), "o")); err == nil {
		t.Fatal("a path outside was accepted")
	}
}

// TestDF151SparseTar: a volume is one sparse member that archive/tar and the system's tar restore exactly.
func TestDF151SparseTar(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	const size = 20<<30 + 1000 // a size the ustar field cannot hold
	w, err := s.volumeCreateWriter(size, VolumeGeometry{})
	mustOK(t, err)
	want := map[int64]string{0: "start", 5 << 30: strings.Repeat("middle ", 3000), size - 3: "end"}
	for off, v := range want {
		_, err := w.WriteAt([]byte(v), off)
		mustOK(t, err)
	}
	mustOK(t, w.WriteZeroes(7<<30, 1<<20))
	r1, err := w.Commit()
	mustOK(t, err)
	mustOK(t, w.Discard(size-5000, 5000)) // now the image ends in a hole
	r2, err := w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	empty, err := s.VolumeCreate(1<<30, VolumeGeometry{})
	mustOK(t, err)
	for _, r := range []*VolumeRoot{r1, r2, empty} {
		var b bytes.Buffer
		_, err := s.VolumeTar(r.Volume, r.Gen, "dir/disk é.raw", &b)
		mustOK(t, err)
		if b.Len() > 64<<10 {
			t.Fatalf("%d bytes for a nearly empty volume", b.Len())
		}
		dir := t.TempDir()
		cmd := exec.Command("tar", "-xf", "-", "-C", dir)
		cmd.Stdin = bytes.NewReader(b.Bytes())
		if out, err := cmd.CombinedOutput(); err != nil || len(out) > 0 {
			t.Fatalf("tar: %v: %s", err, out)
		}
		name := filepath.Join(dir, "dir", "disk é.raw")
		f, err := os.Open(name)
		mustOK(t, err)
		fi, _ := f.Stat()
		if fi.Size() != r.Size || !fi.ModTime().Equal(r.Created) || df151Blocks(t, name) > 64<<10 {
			t.Fatalf("size %d, time %v (want %v), %d bytes allocated", fi.Size(), fi.ModTime(), r.Created, df151Blocks(t, name))
		}
		rd, err := s.VolumeOpenReader(r.Volume, r.Gen)
		mustOK(t, err)
		// Every data region of the file, and what the volume holds there and around it.
		mustOK(t, volDataRegions(f, fi.Size(), func(off, n int64) error {
			a, b := make([]byte, n), make([]byte, n)
			f.ReadAt(a, off)
			rd.ReadAt(b, off)
			if !bytes.Equal(a, b) {
				return fmt.Errorf("%d+%d differs", off, n)
			}
			return nil
		}))
		if r != empty {
			for off, v := range want {
				p := make([]byte, len(v))
				f.ReadAt(p, off)
				if r == r2 && off > 6<<30 {
					v = strings.Repeat("\x00", len(v))
				}
				if string(p) != v {
					t.Fatalf("at %d: %.20q", off, p)
				}
			}
		}
		mustOK(t, rd.Close())
		f.Close()
		tr := tar.NewReader(&b)
		h, err := tr.Next()
		if err != nil || h.Size != r.Size || h.Name != "dir/disk é.raw" {
			t.Fatalf("archive/tar: %+v %v", h, err)
		}
	}
}

// TestDF151OnlineExport: a server streams a snapshot while its source is overwritten, history is pruned and
// packs are rewritten; the snapshot cannot be deleted meanwhile; maintenance does not wait for the stream; a
// broken stream leaves no file.
func TestDF151OnlineExport(t *testing.T) {
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(151, 4))
	want := map[string]string{".zeros3": "/", "d": "/"}
	for i := range 120 { // 30 MB: more than the sockets hold
		b := make([]byte, 1+rng.IntN(500_000))
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		k := fmt.Sprintf("d/%03d", i)
		_, err := s.PutObject("b", k, b, "text/x", nil)
		mustOK(t, err)
		want[k] = string(b)
	}
	id := df140Snap(t, s, "b")
	for i := range 40 { // packs that die once these are gone, so maintenance has files to remove
		b := make([]byte, 400_000)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		_, err := s.PutObject("b", fmt.Sprintf("x/%d", i), b, "", nil)
		mustOK(t, err)
	}
	creds := Credentials{AccessKeyID: "a", SecretAccessKey: "s"}
	srv := NewServer(s, creds, defaultRegion)
	var cut int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cut > 0 && strings.Contains(r.URL.Path, "/export") {
			w = &df151Cut{w, cut}
		}
		srv.ServeHTTP(w, r)
	}))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: defaultRegion, HTTPClient: ts.Client()}

	body, err := openExport(cfg, url.Values{"snapshot": {id}, "format": {"tar"}})
	mustOK(t, err)
	defer body.Close()            // before the server, which waits for its streams
	head := make([]byte, 100_000) // the server is now in the middle of the stream, held by the socket
	_, err = io.ReadFull(body, head)
	mustOK(t, err)
	if err := s.deleteSnapshot(id); !errors.Is(err, errSnapshotBusy) {
		t.Fatalf("delete during the export: %v", err)
	}
	if err := deleteSnapshotRemote(cfg, id); err == nil || !strings.Contains(err.Error(), "SnapshotBusy") {
		t.Fatalf("remote delete during the export: %v", err)
	}
	for k := range want {
		if want[k] != "/" {
			_, err := s.PutObject("b", k, []byte("new"), "", nil)
			mustOK(t, err)
		}
	}
	for i := range 40 {
		mustOK(t, s.DeleteObject("b", fmt.Sprintf("x/%d", i)))
	}
	zero := 0
	plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&plan))
	opt := b4Opts()
	opt.Wait = 5 * time.Second
	s.sealSegments()
	before := df140Files(t, dir)
	for range 2 {
		if _, err := s.maintainOnline(context.Background(), opt); err != nil {
			t.Fatalf("maintenance during the export: %v", err)
		}
	}
	gone := 0
	for f := range before {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			gone++
		}
	}
	if gone == 0 {
		t.Fatalf("maintenance removed none of %d files", len(before))
	}
	out := filepath.Join(t.TempDir(), "out")
	_, err = extractTar(io.MultiReader(bytes.NewReader(head), body), out)
	mustOK(t, err)
	body.Close()
	df151Same(t, "online tar", df151NoCatalog(df151Tree(t, out)), want)

	bun := filepath.Join(t.TempDir(), "x.zs3b")
	_, err = fetchBundle(cfg, url.Values{"snapshot": {id}, "format": {"bundle"}}, bun)
	mustOK(t, err)
	if _, err := verifyBundleFile(bun); err != nil {
		t.Fatal(err)
	}
	id2 := df140Snap(t, s, "b")
	delta := bun + ".d"
	_, err = fetchBundle(cfg, url.Values{"snapshot": {id2}, "format": {"bundle"}, "base": {id}, "changes_only": {"1"}}, delta)
	mustOK(t, err)
	v, err := openBundles([]string{delta, bun}, true)
	mustOK(t, err)
	if f, err := v.SnapshotOpenFile(id2, "d/007"); err != nil || f.Size != 3 {
		t.Fatalf("delta: %v", err)
	}
	mustOK(t, closeBundles(v))

	cut = 300_000
	for _, format := range []string{"bundle", "tar"} {
		to := filepath.Join(filepath.Dir(bun), "broken")
		var err error
		if format == "bundle" {
			_, err = fetchBundle(cfg, url.Values{"snapshot": {id}, "format": {format}}, to)
		} else if body, berr := openExport(cfg, url.Values{"snapshot": {id}, "format": {format}}); berr == nil {
			_, err = extractTar(body, to)
			body.Close()
		}
		if err == nil {
			t.Fatalf("%s: a broken stream was taken", format)
		}
		if ents, _ := os.ReadDir(filepath.Dir(bun)); len(ents) != 2 {
			t.Fatalf("%s: left behind %v", format, ents)
		}
	}
	cut = 0
	// Content that turns out to be unreadable breaks the stream too.
	f, err := s.SnapshotOpenFile(id, "d/119")
	mustOK(t, err)
	if sum := f.sm.sum(f.sm.chunkCount() - 1); os.Getenv("ZEROS3_G1_RETIRE_ALL") != "1" { // there the body is not in chunks
		df140Damage(t, s, sum)
		for _, format := range []string{"bundle", "tar"} {
			body, err := openExport(cfg, url.Values{"snapshot": {id}, "format": {format}})
			mustOK(t, err)
			if n, err := io.Copy(io.Discard, body); err == nil {
				t.Fatalf("%s: a stream over damaged content ended normally after %d bytes", format, n)
			}
			body.Close()
		}
	}
	for q, code := range map[string]string{"snapshot=" + id + "&format=zip": "InvalidArgument", "snapshot=&format=bundle": "NoSuchSnapshot", "snapshot=" + newUUIDv7() + "&format=tar": "NoSuchSnapshot",
		"snapshot=" + id + "&format=bundle&base=" + newUUIDv7(): "NoSuchSnapshot"} {
		v, _ := url.ParseQuery(q)
		if _, err := openExport(cfg, v); err == nil || !strings.Contains(err.Error(), code) {
			t.Fatalf("%s: %v", q, err)
		}
	}
	for i := 0; ; i++ { // the broken streams' pins go when their handlers return
		s.snapshotMu.Lock()
		n := len(s.snapPins)
		s.snapshotMu.Unlock()
		if n == 0 {
			break
		}
		if i > 200 {
			t.Fatal("pins left")
		}
		time.Sleep(10 * time.Millisecond)
	}
	mustOK(t, deleteSnapshotRemote(cfg, id))
}

// df151Cut ends the connection after n bytes.
type df151Cut struct {
	http.ResponseWriter
	n int64
}

func (c *df151Cut) Write(p []byte) (int, error) {
	if c.n -= int64(len(p)); c.n < 0 {
		panic(http.ErrAbortHandler)
	}
	return c.ResponseWriter.Write(p)
}

func TestDF151CLI(t *testing.T) {
	x := df151Bundles(t, 1<<20)
	bin, dir := buildZeros3Binary(t), t.TempDir()
	run := func(ok bool, args ...string) string {
		t.Helper()
		cmd := exec.Command(bin, args...)
		out, err := cmd.Output()
		if (err == nil) != ok {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	var rows []bundleListRow
	mustOK(t, json.Unmarshal([]byte(run(true, append([]string{"bundle", "list"}, x.paths("s0.full", "s1.delta", "v1.full")...)...)), &rows))
	if len(rows) != 3 || !rows[2].Default || rows[2].Kind != "volume" {
		t.Fatalf("%+v", rows)
	}
	out := filepath.Join(dir, "tree") // the last file named decides
	run(true, append([]string{"bundle", "extract", "-out", out}, x.paths("s0.full", "s1.delta")...)...)
	df151Same(t, "extract", df151NoCatalog(df151Tree(t, out)), x.trees["s1"])
	run(false, append([]string{"bundle", "extract", "-out", out}, x.paths("s0.full")...)...) // it exists
	if got := run(true, append([]string{"bundle", "cat", "-snapshot", x.ids["s0"], "-key", "a.txt", "-offset", "1"}, x.paths("s0.full", "s1.delta")...)...); got != "ne" {
		t.Fatalf("cat %q", got)
	}
	raw := filepath.Join(dir, "raw")
	run(true, append([]string{"bundle", "extract", "-out", raw}, x.paths("v2.delta", "v1.full", "v3.delta")...)...)
	if b, err := os.ReadFile(raw); err != nil || !bytes.Equal(b, x.gens[3]) {
		t.Fatalf("raw: %v", err)
	}
	if got := run(true, append([]string{"bundle", "extract", "-volume", x.vol, "-gen", "1", "-tar", "-"}, x.paths("v2.delta", "v1.full")...)...); !strings.Contains(got, "GNU.sparse.major") {
		t.Fatal("no sparse member")
	}
}

// FuzzDF151BundleIndex: whatever the file, opening it fails or gives a view that returns only bytes that match
// the digest they were asked for.
func FuzzDF151BundleIndex(f *testing.F) {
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
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ents}
	ok(s.publishSnapshot(d))
	var b, v bytes.Buffer
	_, err = s.exportBundle(d.SnapshotID, &b, true)
	ok(err)
	w, err := s.volumeCreateWriter(1<<20, VolumeGeometry{})
	ok(err)
	w.WriteAt([]byte("x"), 5000)
	r, err := w.Commit()
	ok(err)
	_, err = s.VolumeBundleExport(r.Volume, 1, 0, &v)
	ok(err)
	ok(w.Close())
	ok(s.Close())
	f.Add(b.Bytes())
	f.Add(v.Bytes())
	name := filepath.Join(dir, "x")
	f.Fuzz(func(t *testing.T, data []byte) {
		mustOK(t, os.WriteFile(name, data, 0o644))
		h, err := os.Open(name)
		mustOK(t, err)
		defer h.Close()
		bv := &bundleView{snaps: map[string]*bundleSnap{}, mans: map[string]bundleSpan{}, nodes: map[[32]byte][]byte{}, vols: map[string][]*VolumeRoot{}}
		bf := &bundleFile{f: h, name: name}
		bv.files = append(bv.files, bf)
		if _, err := bv.add(bf, string(data[:min(8, len(data))])); err != nil {
			return
		}
		for _, sum := range bf.sums {
			if got, err := bv.chunk(sum); err == nil && sha256.Sum256(got) != sum {
				t.Fatal("wrong bytes")
			}
		}
	})
}
