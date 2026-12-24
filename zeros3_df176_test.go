package main

import (
	"bytes"
	"cmp"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df176Cluster is golden.py's generator (testing-harnesses/deep-frontier/DF176/code).
func df176Cluster(kind, n int, seed uint64) []byte {
	x, out := seed, []byte{}
	r := func() int { x = x*6364136223846793005 + 1442695040888963407; return int(x >> 40) }
	words := make([][]byte, 300)
	for i := range words {
		for k := 2 + r()%9; k > 0; k-- {
			words[i] = append(words[i], byte(97+r()%26))
		}
	}
	for len(out) < n {
		k, run := kind, n
		if kind == 6 {
			k = r() % 6
			run = 200 + r()%30000
		}
		end := min(n, len(out)+run)
		for len(out) < end {
			switch k {
			case 0:
				out = append(append(out, words[r()%300]...), ' ')
			case 1:
				out = append(out, byte(r()))
			case 2:
				out = append(out, byte(r()&3))
			case 3:
				out = append(out, make([]byte, 64)...)
			case 4:
				b := byte(r() & 1)
				out = append(out, bytes.Repeat([]byte{b}, 1+r()%700)...)
			default:
				out = binary.LittleEndian.AppendUint32(out, uint32(len(out)/7*1103515245))
			}
		}
		out = out[:end]
	}
	return out
}

// What zlib 1.3 makes of these clusters (golden.py).
var df176Golden = []struct {
	kind, n int
	seed    uint64
	size    int
	sum     string
}{
	{0, 1, 1, 3, "f9ba40b295c7bbbb"},
	{1, 1, 1, 3, "ff9b8c4686f1126e"},
	{2, 1, 1, 3, "859ab5b5d5450994"},
	{3, 1, 1, 3, "e9238ddb2b450e58"},
	{4, 1, 1, 3, "e9238ddb2b450e58"},
	{5, 1, 1, 3, "e9238ddb2b450e58"},
	{6, 1, 1, 3, "e9238ddb2b450e58"},
	{0, 3, 1, 5, "ef93bcbfb5ebd43f"},
	{1, 3, 1, 5, "e1fb6af1bc337f13"},
	{2, 3, 1, 5, "b88bff9dc2a65b2f"},
	{3, 3, 1, 5, "467aa266c7622d9b"},
	{4, 3, 1, 5, "467aa266c7622d9b"},
	{5, 3, 1, 5, "467aa266c7622d9b"},
	{6, 3, 1, 5, "467aa266c7622d9b"},
	{0, 512, 1, 306, "e3c4168a9b1aebe6"},
	{1, 512, 1, 517, "6f24e3ff04f6546e"},
	{2, 512, 1, 187, "8ff3167ce1f499ad"},
	{3, 512, 1, 8, "5121e3fdef4b7b95"},
	{4, 512, 1, 8, "5121e3fdef4b7b95"},
	{5, 512, 1, 373, "08aa09d7e365fb96"},
	{6, 512, 1, 11, "a6c1ac8b068b661b"},
	{0, 4096, 1, 1831, "998a1d0e0132be86"},
	{0, 4096, 2, 1806, "6cbf03667016ee00"},
	{1, 4096, 1, 4101, "7ca4c0fe017daa69"},
	{1, 4096, 2, 4101, "c6c6ca9039ab48d9"},
	{2, 4096, 1, 1334, "24dd8fa6381e1808"},
	{2, 4096, 2, 1345, "c39f6dd61984c76c"},
	{3, 4096, 1, 20, "a9cab773fb06f82a"},
	{3, 4096, 2, 20, "a9cab773fb06f82a"},
	{4, 4096, 1, 42, "10c85e7b4e2e7f97"},
	{4, 4096, 2, 49, "f775aa51c3041b52"},
	{5, 4096, 1, 2671, "52563edf203ef5b1"},
	{5, 4096, 2, 2671, "52563edf203ef5b1"},
	{6, 4096, 1, 42, "f119278bf12b0d00"},
	{6, 4096, 2, 20, "a9cab773fb06f82a"},
	{6, 4096, 3, 20, "a9cab773fb06f82a"},
	{6, 4096, 4, 20, "a9cab773fb06f82a"},
	{6, 4096, 5, 20, "a9cab773fb06f82a"},
	{6, 4096, 6, 4101, "89f8d0cf708bfc8b"},
	{0, 65536, 1, 23252, "1085f0d888e54be7"},
	{0, 65536, 2, 22699, "12c2305bc46c173a"},
	{1, 65536, 1, 65621, "cc07bb965adb5410"},
	{1, 65536, 2, 65623, "5069dd2b3575756e"},
	{2, 65536, 1, 19543, "e56f7b0f98d05cc0"},
	{2, 65536, 2, 19582, "4270f2145aa07f36"},
	{3, 65536, 1, 78, "66e67866f6186b1c"},
	{3, 65536, 2, 78, "66e67866f6186b1c"},
	{4, 65536, 1, 336, "fb1e4223a184cd1f"},
	{4, 65536, 2, 341, "6bc0555fc969b4e0"},
	{5, 65536, 1, 42224, "b930a187b30ca12d"},
	{5, 65536, 2, 42224, "b930a187b30ca12d"},
	{6, 65536, 1, 7752, "4964d6901744e1c3"},
	{6, 65536, 2, 34533, "169fe6bc5b6a6258"},
	{6, 65536, 3, 9726, "36af31258a80fb67"},
	{6, 65536, 4, 34223, "c3804f4ccd4d8bf6"},
	{6, 65536, 5, 28030, "09e8e02ab3188825"},
	{6, 65536, 6, 11808, "9a14932f97067f71"},
	{0, 2097152, 1, 721921, "2c8cb8192ce30845"},
	{1, 2097152, 1, 2099847, "70a1e19f6667365a"},
	{2, 2097152, 1, 619869, "e1152c2c4627bee9"},
	{3, 2097152, 1, 2049, "95f4c40500c8deb9"},
	{4, 2097152, 1, 11084, "19663cc54f7385bf"},
	{5, 2097152, 1, 1350444, "037088d8e2be09eb"},
	{6, 2097152, 1, 801736, "250819c89952ce6f"},
}

func TestDF176Zlib(t *testing.T) {
	z := new(imgZlib) // one for all, as the pool uses it
	stored, blocks := 0, 0
	for _, g := range df176Golden {
		p := df176Cluster(g.kind, g.n, g.seed)
		b, ok := z.encode(p)
		if sum := sha256.Sum256(b); !ok || len(b) != g.size || hex.EncodeToString(sum[:8]) != g.sum {
			t.Errorf("kind %d, %d bytes, seed %d: ok %v, %d bytes %x; zlib makes %d, %s", g.kind, g.n, g.seed, ok, len(b), sum[:8], g.size, g.sum)
			continue
		}
		out := make([]byte, len(p))
		n, err := inflatePrefix(out, append(bytes.Clone(b), 1, 2, 3)) // what follows is not the stream's
		if err != nil || n != len(b) || !bytes.Equal(out, p) {
			t.Errorf("kind %d, %d bytes: decoded %d of %d bytes: %v", g.kind, g.n, n, len(b), err)
		}
		if b[0]&1 == 0 {
			blocks++
		}
		if b[0]>>1&3 == 0 {
			stored++
		}
	}
	if stored == 0 || blocks == 0 {
		t.Fatalf("the vectors have %d stored and %d further blocks", stored, blocks)
	}
}

func BenchmarkDF176Zlib(b *testing.B) {
	p, err := os.ReadFile(os.Getenv("DF176_RAW"))
	if err != nil {
		b.Skip("DF176_RAW names no file")
	}
	z := new(imgZlib)
	b.SetBytes(64 << 10)
	for i := 0; b.Loop(); i = (i + 1) % (len(p) >> 16) {
		z.encode(p[i<<16:][:1<<16])
	}
}

func df176Read(t *testing.T, s *Store, vol string, gen uint64) []byte {
	t.Helper()
	rd, err := s.VolumeOpenReader(vol, gen)
	mustOK(t, err)
	defer rd.Close()
	b := make([]byte, rd.Size())
	_, err = io.ReadFull(io.NewSectionReader(rd, 0, rd.Size()), b)
	mustOK(t, err)
	return b
}

func TestDF176Notes(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	r, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	if slices.Contains(s.format.Features, volNoteFeature) || r.ver != volRootVersion {
		t.Fatal("a volume without a note is not written as before")
	}
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	for _, bad := range []string{"[]", "7", "{", `{"a":"` + strings.Repeat("x", volNoteMax) + `"}`, "{\"a\":\"\xff\"}"} {
		if _, err := w.CommitNote([]byte(bad)); !errors.Is(err, errVolumeArgument) {
			t.Fatalf("note %.20q: %v", bad, err)
		}
	}
	w.WriteAt([]byte("x"), 5)
	r2, err := w.CommitNote([]byte("{ \"a\": 1 }"))
	mustOK(t, err)
	r3, err := w.CommitNote([]byte(`{"a":2}`)) // nothing changed, and still a generation
	mustOK(t, err)
	w.WriteAt([]byte("y"), 5)
	r4, err := w.Commit()
	mustOK(t, err)
	w.Close()
	if string(r2.Note) != `{"a":1}` || string(r3.Note) != `{"a":2}` || r3.Gen != 3 || r4.Note != nil || !slices.Contains(s.format.Features, volNoteFeature) {
		t.Fatalf("notes %q %q %q", r2.Note, r3.Note, r4.Note)
	}
	if back, err := parseVolumeRoot(r3.raw); err != nil || string(back.Note) != string(r3.Note) || back.commit != r3.commit {
		t.Fatalf("parsed %v, %v", back, err)
	}
	for i := len(r3.raw) - 4 - len(r3.Note) - 2; i < len(r3.raw)-4; i++ { // damage with a valid checksum
		b := bytes.Clone(r3.raw)
		b[i] ^= 0x80
		b = binary.LittleEndian.AppendUint32(b[:len(b)-4], crc32Castagnoli(b[:len(b)-4]))
		if _, err := parseVolumeRoot(b); err == nil {
			t.Fatalf("a root with byte %d of its note changed was accepted", i)
		}
	}

	// A session: with a note always a generation, and only that one has it.
	d, err := s.VolumeOpenSession(r.Volume, 0, [16]byte{1})
	mustOK(t, err)
	d.WriteAt([]byte("z"), 9)
	p1, _, err := d.PublishNote([]byte(`{"s":1}`))
	mustOK(t, err)
	p2, _, err := d.Publish()
	mustOK(t, err)
	p3, _, err := d.PublishNote([]byte(`{"s":2}`))
	mustOK(t, err)
	d.WriteAt([]byte("zz"), 9)
	mustOK(t, d.Close())
	head, err := s.VolumeRootAt(r.Volume, 0)
	mustOK(t, err)
	if string(p1.Note) != `{"s":1}` || p2.Gen != p1.Gen || p3.Gen != p1.Gen+1 || string(p3.Note) != `{"s":2}` || head.Gen != p3.Gen+1 || head.Note != nil {
		t.Fatalf("generations %d %q, %d, %d %q, head %d %q", p1.Gen, p1.Note, p2.Gen, p3.Gen, p3.Note, head.Gen, head.Note)
	}

	// Copies keep it: a fork, a bundle.
	fk, err := s.VolumeFork(r.Volume, 3)
	mustOK(t, err)
	var b bytes.Buffer
	_, err = s.VolumeBundleExport(r.Volume, 3, 0, &b)
	mustOK(t, err)
	s2 := df163Open(t, t.TempDir())
	res, err := s2.VolumeBundleImport(&b, false)
	mustOK(t, err)
	if string(fk.Note) != `{"a":2}` || string(res.Root.Note) != `{"a":2}` || res.Root.commit != r3.commit || !slices.Contains(s2.format.Features, volNoteFeature) {
		t.Fatalf("fork %q, import %q", fk.Note, res.Root.Note)
	}
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	if x, err := s.VolumeRootAt(r.Volume, 3); err != nil || string(x.Note) != `{"a":2}` {
		t.Fatalf("reopened: %v, %v", x, err)
	}
}

func crc32Castagnoli(b []byte) uint32 { return crc32.Checksum(b, castagnoliTable) }

// TestDF176Changes compares VolumeChanges with byte models of random generations: what it leaves out is equal, and what
// it names differs in state, or at least in its chunk.
func TestDF176Changes(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(176, 1))
	const size = 300 << 12
	r, err := s.VolumeCreate(size, VolumeGeometry{Fanout: 16})
	mustOK(t, err)
	gens, model := [][]byte{make([]byte, size)}, make([]byte, size)
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	for g := 0; g < 24; g++ {
		for k := rng.IntN(6); k >= 0; k-- {
			off := rng.Int64N(int64(len(model)))
			n := min(1+rng.Int64N(1<<uint(1+rng.IntN(18))), int64(len(model))-off)
			switch rng.IntN(5) {
			case 0:
				mustOK(t, w.Discard(off, n))
				clear(model[off : off+n])
			case 1:
				mustOK(t, w.WriteZeroes(off, n))
				clear(model[off : off+n])
			default:
				b := df150Bytes(rng, int(n))
				_, err := w.WriteAt(b, off)
				mustOK(t, err)
				copy(model[off:], b)
			}
		}
		if g%7 == 6 {
			n := size/2 + rng.Int64N(size)
			mustOK(t, w.Resize(n))
			model = append(model[:min(n, int64(len(model)))], make([]byte, max(0, n-int64(len(model))))...)
		}
		_, err := w.CommitNote([]byte("{}"))
		mustOK(t, err)
		gens = append(gens, bytes.Clone(model))
	}
	w.Close()
	total, exact := int64(0), int64(0)
	for k := 0; k < 120; k++ {
		i, j := rng.IntN(len(gens)), rng.IntN(len(gens))
		all, next, err := s.VolumeChanges(r.Volume, uint64(i+1), uint64(j+1), 0, 0)
		mustOK(t, err)
		var paged []VolumeRange
		for off := int64(0); ; off = next {
			var part []VolumeRange
			part, next, err = s.VolumeChanges(r.Volume, uint64(i+1), uint64(j+1), off, 1+k%5)
			mustOK(t, err)
			if paged = append(paged, part...); next == 0 {
				break
			}
		}
		if paged = imgUnion(paged, nil); !slices.Equal(paged, all) {
			t.Fatalf("%d to %d: %v in pages, %v at once", i+1, j+1, paged, all)
		}
		a, b := gens[i], gens[j]
		at := int64(0)
		same := func(lo, hi int64) {
			if hi > lo && (hi > int64(min(len(a), len(b))) || !bytes.Equal(a[lo:hi], b[lo:hi])) {
				t.Fatalf("%d to %d: [%d, %d) differs and is not named", i+1, j+1, lo, hi)
			}
		}
		for _, r := range all {
			same(at, r.Off)
			at = r.Off + r.Len
			total += r.Len
		}
		same(at, int64(max(len(a), len(b))))
		for o := 0; o < max(len(a), len(b)); o += 4096 {
			get := func(x []byte) []byte { return x[min(o, len(x)):min(o+4096, len(x))] }
			if !bytes.Equal(get(a), get(b)) {
				exact += 4096
			}
		}
	}
	if total > exact*3/2 {
		t.Fatalf("%d bytes named, %d differ", total, exact)
	}
	if _, _, err := s.VolumeChanges(r.Volume, 0, 1, 0, 0); !errors.Is(err, errVolumeArgument) {
		t.Fatal(err)
	}
}

func df176Fixture(t *testing.T) (dir string, want map[string]string) {
	t.Helper()
	dir, want = t.TempDir(), map[string]string{}
	at := time.Date(2026, 12, 24, 12, 0, 0, 123456789, time.UTC)
	for _, f := range []string{"base.qcow2", "over.qcow2", "v2.qcow2", "zstd.qcow2"} {
		b, err := os.ReadFile(filepath.Join("testdata/df176", f))
		mustOK(t, err)
		mustOK(t, os.WriteFile(filepath.Join(dir, f), b, 0o644))
		mustOK(t, os.Chtimes(filepath.Join(dir, f), at, at))
	}
	b, err := os.ReadFile("testdata/df176/states.txt")
	mustOK(t, err)
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Fields(l)
		want[f[0]] = f[1]
	}
	return dir, want
}

func df176Name(n *ImageNote) string {
	x := strings.TrimSuffix(n.File, ".qcow2") + ":"
	if n.Snapshot != nil {
		x += n.Snapshot.Name
	}
	return x
}

func df176Sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// df176Stores runs fn against an offline store and against a server.
func df176Stores(t *testing.T, fn func(t *testing.T, s *Store, to imgStore)) {
	t.Run("store", func(t *testing.T) { s := df163Open(t, t.TempDir()); fn(t, s, imgLocal{s}) })
	t.Run("server", func(t *testing.T) {
		s := df163Open(t, t.TempDir())
		fn(t, s, imgRemote{newDF149Lab(t, s).c})
	})
}

// TestDF176QemuImages captures images that qemu made. Every state must read as qemu read it, every original must come
// back byte for byte after its state's volume and the image are gone, and what is written must be the same again.
func TestDF176QemuImages(t *testing.T) {
	df176Stores(t, func(t *testing.T, s *Store, to imgStore) {
		dir, want := df176Fixture(t)
		over := filepath.Join(dir, "over.qcow2")
		if _, err := imgCapture(to, over, ImageCapture{}); err == nil || !strings.Contains(err.Error(), "-chain") {
			t.Fatalf("a backing file was followed without being asked to: %v", err)
		}
		o := ImageCapture{Chain: true, Original: true, Verify: true, By: "test", Declared: []ImageDeclaration{{"two", "application"}, {"", "filesystem"}}}
		res, err := imgCapture(to, over, o)
		mustOK(t, err)
		var names []string
		for i, c := range res.States {
			name := df176Name(c.Note)
			names = append(names, name)
			if df176Sum(df176Read(t, s, res.Volume, c.Generation)) != want[name] {
				t.Errorf("state %s differs from what qemu read", name)
			}
			level := map[string]string{"base:two": "application", "over:": "filesystem"}[name]
			if c.Note.Consistency != cmp.Or(level, "unspecified") || (c.Note.DeclaredBy != "") != (level != "") {
				t.Errorf("%s is recorded as %q by %q", name, c.Note.Consistency, c.Note.DeclaredBy)
			}
			if i > 0 && c.Changed > 220<<10 {
				t.Errorf("%s: %d bytes were taken for changed", name, c.Changed)
			}
		}
		if !slices.Equal(names, []string{"base:one", "base:two", "base:", "over:three", "over:"}) {
			t.Fatalf("states %v", names)
		}
		if again, err := imgCapture(to, over, ImageCapture{Volume: res.Volume, Chain: true}); err != nil || len(again.States) != 0 || again.Present != 5 {
			t.Fatalf("captured again: %+v, %v", again, err)
		}
		if n, err := imgVerify(to, res.Volume, over, "", true); err != nil || len(n) != 5 {
			t.Fatalf("verified %v, %v", n, err)
		}

		// Restores: raw, a whole qcow2, and only the changes over the base image.
		out := filepath.Join(dir, "out")
		read := func(path string) []byte {
			st, done, err := imgOpenStates(path, "", true, true)
			mustOK(t, err)
			defer done()
			x := st[len(st)-1]
			b := make([]byte, x.size)
			mustOK(t, x.read([]VolumeRange{{0, x.size}}, func(batch []imgChunk) error {
				for _, c := range batch {
					copy(b[c.off:], c.b)
				}
				return nil
			}))
			return b
		}
		base := res.States[2].Generation
		for i, r := range []ImageRestore{{}, {State: "two"}, {Format: "qcow2"}, {Format: "qcow2", State: "three"},
			{Format: "qcow2", Gen: res.States[4].Generation, Base: base, Backing: filepath.Join(dir, "base.qcow2")}} {
			name := []string{"over:", "base:two", "over:", "over:three", "over:"}[i]
			_, err := imgRestore(to, res.Volume, out, r)
			mustOK(t, err)
			if df176Sum(read(out)) != want[name] {
				t.Errorf("restore %d is not %s", i, name)
			}
			if fi, _ := os.Stat(out); r.Base != 0 && fi.Size() > 700<<10 {
				t.Errorf("an overlay of %d bytes", fi.Size())
			}
			mustOK(t, os.Remove(out))
		}
		if _, err := imgRestore(to, res.Volume, out, ImageRestore{Format: "qcow2", Gen: res.States[4].Generation, Base: 1, Backing: filepath.Join(dir, "base.qcow2")}); !errors.Is(err, errImageDiff) {
			t.Fatalf("an overlay over the wrong state: %v", err)
		}

		// Originals of the chain and of single images, from volumes of their own.
		type orig struct {
			vol, file string
		}
		var os2 []orig
		for _, x := range res.Originals {
			os2 = append(os2, orig{x.Volume, x.Note.File})
		}
		if len(os2) != 2 || os2[0].file != "base.qcow2" || os2[1].file != "over.qcow2" || res.Originals[0].Cloned < 50<<10 {
			t.Fatalf("originals %+v", res.Originals)
		}
		if again, err := imgCapture(to, over, ImageCapture{Volume: res.Volume, Chain: true, Original: true}); err != nil || len(again.Originals) != 2 ||
			!again.Originals[0].Present || again.Originals[1].Volume != os2[1].vol {
			t.Fatalf("originals again: %+v, %v", again, err)
		}
		for _, f := range []string{"v2.qcow2", "zstd.qcow2"} {
			r2, err := imgCapture(to, filepath.Join(dir, f), ImageCapture{Original: true, Verify: true})
			mustOK(t, err)
			if df176Sum(df176Read(t, s, r2.Volume, r2.States[0].Generation)) != want[strings.TrimSuffix(f, ".qcow2")+":"] {
				t.Errorf("%s differs from what qemu read", f)
			}
			os2 = append(os2, orig{r2.Originals[0].Volume, f})
			mustOK(t, s.VolumeDelete(r2.Volume))
		}
		mustOK(t, s.VolumeDelete(res.Volume))
		if _, ok := to.(imgLocal); ok {
			mustOK(t, s.Close())
			_, err := gcCollect(s.root, true)
			mustOK(t, err)
			s = df163Open(t, s.root)
			to = imgLocal{s}
		}
		for _, x := range os2 {
			_, err := imgRestore(to, x.vol, out, ImageRestore{Original: true})
			mustOK(t, err)
			got, _ := os.ReadFile(out)
			raw, _ := os.ReadFile(filepath.Join(dir, x.file))
			if !bytes.Equal(got, raw) {
				t.Errorf("%s did not come back", x.file)
			}
			mustOK(t, os.Remove(out))
			r, err := s.VolumeRootAt(x.vol, 0)
			mustOK(t, err)
			if n := parseImageNote(r.Note); (n.Clusters > 0) == (x.file == "zstd.qcow2" || x.file == "over.qcow2") {
				t.Errorf("%s: %d clusters are rebuilt", x.file, n.Clusters)
			}
		}
		v, err := s.Verify(true)
		if err != nil || !v.OK() {
			t.Fatal(v.Issues, err)
		}
	})
}

// df176Disk writes qcow2 images on its own: guest clusters in a host file that is appended to, written in place only while
// no snapshot shares the cluster, as qemu does. Its model is the bytes of each state.
type df176Disk struct {
	rng   *rand.Rand
	cl    uint
	size  int
	host  []byte // data clusters, from cluster 1 on
	tail  int    // where the next compressed cluster goes (0: a new cluster)
	at    []uint64
	refs  map[uint64]int // by host cluster
	data  []byte
	snaps []df176Snap
	below []byte // what unallocated clusters read as
	back  string
	made  int
	when  time.Time
}

type df176Snap struct {
	name string
	at   []uint64
	data []byte
	when time.Time
}

func newDF176Disk(rng *rand.Rand, cl uint, size int, back string, below []byte) *df176Disk {
	d := &df176Disk{rng: rng, cl: cl, size: size, back: back, below: make([]byte, size), refs: map[uint64]int{}, when: time.Unix(1_800_000_000, 0)}
	copy(d.below, below)
	d.host = make([]byte, 1<<cl)
	d.at, d.data = make([]uint64, (size+1<<cl-1)>>cl), bytes.Clone(d.below)
	return d
}

func (d *df176Disk) cs() int { return 1 << d.cl }

func (d *df176Disk) hosts(e uint64) (out []uint64) {
	if e>>62&1 != 0 {
		x := 62 - (d.cl - 8)
		off := e & (1<<x - 1)
		for o := off &^ 511; o < off&^511+(e>>x&(1<<(d.cl-8)-1)+1)*512; o += 512 {
			if c := o >> d.cl; len(out) == 0 || out[len(out)-1] != c {
				out = append(out, c)
			}
		}
	} else if o := e &^ 1; o != 0 {
		out = []uint64{o >> d.cl}
	}
	return out
}

func (d *df176Disk) set(c int, e uint64) {
	for _, h := range d.hosts(d.at[c]) {
		d.refs[h]--
	}
	d.at[c] = e
	for _, h := range d.hosts(e) {
		d.refs[h]++
	}
}

func (d *df176Disk) grow() uint64 { // a new cluster
	d.host = append(d.host, make([]byte, (d.cs()-len(d.host)%d.cs())%d.cs())...)
	off := len(d.host)
	d.host = append(d.host, make([]byte, d.cs())...)
	return uint64(off)
}

// step changes one cluster.
func (d *df176Disk) step() {
	c, cs := d.rng.IntN(len(d.at)), d.cs()
	lo, hi := c*cs, min(c*cs+cs, d.size)
	switch k := d.rng.IntN(8); {
	case k == 0:
		d.set(c, 1) // zeros
		clear(d.data[lo:hi])
	case k == 1:
		d.set(c, 0)
		copy(d.data[lo:hi], d.below[lo:hi])
	case k < 5:
		p := make([]byte, cs)
		copy(p, df176Cluster(d.rng.IntN(7), cs, d.rng.Uint64()))
		var b []byte
		if k == 2 { // a compressor that qemu does not use
			var w bytes.Buffer
			f, _ := flate.NewWriter(&w, 1)
			f.Write(p)
			f.Close()
			b = w.Bytes()
		} else {
			z := new(imgZlib)
			b, _ = z.encode(p)
		}
		if len(b) >= cs || len(b) == 0 {
			return
		}
		if d.tail == 0 || d.tail%cs == 0 || d.tail%cs+len(b) > cs {
			d.tail = int(d.grow())
		}
		off := uint64(d.tail)
		copy(d.host[off:], b)
		d.tail += len(b)
		d.set(c, 1<<62|uint64((int(off)&511+len(b)-1)>>9)<<(62-(d.cl-8))|off)
		copy(d.data[lo:hi], p)
	default:
		e := d.at[c]
		if e>>62 != 0 || e&^1 == 0 || d.refs[e>>d.cl] > 1 {
			e = d.grow()
			d.tail = 0
			copy(d.host[e:], d.data[lo:hi])
		}
		n := 1 + d.rng.IntN(cs)
		at := d.rng.IntN(cs - n + 1)
		copy(d.host[int(e&^1)+at:], df150Bytes(d.rng, n))
		d.set(c, e&^1)
		copy(d.data[lo:hi], d.host[e&^1:])
	}
}

func (d *df176Disk) snap() string {
	d.made++
	d.when = d.when.Add(time.Second)
	s := df176Snap{fmt.Sprint("s", d.made), slices.Clone(d.at), bytes.Clone(d.data), d.when}
	for _, e := range s.at {
		for _, h := range d.hosts(e) {
			d.refs[h]++
		}
	}
	d.snaps = append(d.snaps, s)
	return s.name
}

// save writes the file: header, data, then all tables; equal L2 tables are shared.
func (d *df176Disk) save(t *testing.T, path string) {
	t.Helper()
	be, cs := binary.BigEndian, d.cs()
	b := bytes.Clone(d.host)
	pad := func() int { b = append(b, make([]byte, (cs-len(b)%cs)%cs)...); return len(b) }
	pad()
	l2s := map[string]int{}
	table := func(at []uint64) (off, n int) {
		per := cs / 8
		var l1 []byte
		for lo := 0; lo < len(at); lo += per {
			t2, some := make([]byte, cs), false
			for i, e := range at[lo:min(lo+per, len(at))] {
				if some = some || e != 0; e != 0 && e>>62&1 == 0 && d.refs[e>>d.cl] == 1 && e&^1 != 0 {
					e |= 1 << 63
				}
				be.PutUint64(t2[8*i:], e)
			}
			o := 0
			if some {
				if o = l2s[string(t2)]; o == 0 {
					o = pad()
					l2s[string(t2)] = o
					b = append(b, t2...)
				}
			}
			l1 = be.AppendUint64(l1, uint64(o))
		}
		off = pad()
		b = append(b, l1...)
		return off, len(l1) / 8
	}
	l1, n := table(d.at)
	var st []byte
	for i, s := range d.snaps {
		o, k := table(s.at)
		st = be.AppendUint64(st, uint64(o))
		st = be.AppendUint32(st, uint32(k))
		id := fmt.Sprint(i + 1)
		st = be.AppendUint16(st, uint16(len(id)))
		st = be.AppendUint16(st, uint16(len(s.name)))
		st = be.AppendUint32(st, uint32(s.when.Unix()))
		st = append(st, make([]byte, 4+8+4)...)
		st = be.AppendUint32(st, 16)
		st = be.AppendUint64(st, uint64(7*i))
		st = be.AppendUint64(st, uint64(len(s.data)))
		st = append(append(st, id...), s.name...)
		if i < len(d.snaps)-1 { // qemu does not write the padding of the last entry
			st = append(st, make([]byte, (8-len(st)%8)%8)...)
		}
	}
	so := 0
	if len(st) > 0 {
		so = pad()
		b = append(b, st...)
	}
	copy(b, "QFI\xfb")
	be.PutUint32(b[4:], 3)
	be.PutUint32(b[20:], uint32(d.cl))
	be.PutUint64(b[24:], uint64(d.size))
	be.PutUint32(b[36:], uint32(n))
	be.PutUint64(b[40:], uint64(l1))
	be.PutUint32(b[60:], uint32(len(d.snaps)))
	be.PutUint64(b[64:], uint64(so))
	be.PutUint32(b[96:], 4)
	be.PutUint32(b[100:], 104)
	if d.back != "" {
		be.PutUint32(b[104:], 0xE2792ACA)
		be.PutUint32(b[108:], 5)
		copy(b[112:], "qcow2")
		be.PutUint64(b[8:], 128)
		be.PutUint32(b[16:], uint32(len(d.back)))
		copy(b[128:], d.back)
	}
	d.when = d.when.Add(time.Second)
	mustOK(t, os.WriteFile(path, b, 0o644))
	mustOK(t, os.Chtimes(path, d.when, d.when))
}

// TestDF176Histories captures images again and again while they change, with snapshots deleted, the volume written by
// others and generations retired in between: every state is exact, and no more is read than what the tables cannot
// prove equal.
func TestDF176Histories(t *testing.T) {
	df176Stores(t, func(t *testing.T, s *Store, to imgStore) {
		for i, cl := range []uint{9, 12, 14, 16} {
			rng := rand.New(rand.NewPCG(176, uint64(i)))
			dir := t.TempDir()
			size := (40 + rng.IntN(120)) << 12
			d := newDF176Disk(rng, cl, size, "", nil)
			path := filepath.Join(dir, "disk.qcow2")
			vol := ""
			want := map[uint64][]byte{}
			for round := 0; round < 9; round++ {
				for k := rng.IntN(12); k >= 0; k-- {
					d.step()
				}
				for k := rng.IntN(3); k > 0; k-- {
					d.snap()
					d.step()
				}
				if round == 5 { // an overlay takes over; its backing file is not written any more
					d.save(t, path)
					d = newDF176Disk(rng, max(9, cl-uint(rng.IntN(2))), size+rng.IntN(3)*20480, "disk.qcow2", d.data)
					d.when = d.when.Add(time.Hour)
					path = filepath.Join(dir, "over.qcow2")
					d.step()
				}
				if len(d.snaps) > 2 && rng.IntN(3) == 0 {
					k := rng.IntN(len(d.snaps))
					for _, e := range d.snaps[k].at {
						for _, h := range d.hosts(e) {
							d.refs[h]--
						}
					}
					d.snaps = slices.Delete(d.snaps, k, k+1)
				}
				d.save(t, path)
				res, err := imgCapture(to, path, ImageCapture{Volume: vol, Chain: true, Original: round%3 == 2, Verify: rng.IntN(3) == 0})
				mustOK(t, err)
				vol = res.Volume
				for _, c := range res.States {
					data := d.data
					if x := c.Note.Snapshot; x != nil && c.Note.File == filepath.Base(path) {
						data = d.snaps[slices.IndexFunc(d.snaps, func(s df176Snap) bool { return s.name == x.Name })].data
					} else if c.Note.File != filepath.Base(path) {
						continue // the states below an overlay were checked before
					}
					if got := df176Read(t, s, vol, c.Generation); !bytes.Equal(got, data) {
						t.Fatalf("clusters of %d, round %d: generation %d is not %s", 1<<cl, round, c.Generation, df176Name(c.Note))
					}
					want[c.Generation] = bytes.Clone(data)
				}
				if again, err := imgCapture(to, path, ImageCapture{Volume: vol, Chain: true}); err != nil || len(again.States) > 0 {
					t.Fatalf("captured twice: %+v, %v", again, err)
				}
				switch rng.IntN(4) {
				case 0: // somebody else writes, and says nothing about it
					w, err := to.writer(vol, 0)
					mustOK(t, err)
					mustOK(t, w.writeAll([]imgPart{{int64(rng.IntN(size - 9000)), df150Bytes(rng, 9000)}}))
					w.Discard(int64(rng.IntN(size-9000)), 9000)
					if l, ok := w.(imgLocalWriter); ok {
						_, err = l.Commit()
						mustOK(t, err)
					}
					mustOK(t, w.Close())
				case 1:
					_, err := s.VolumeRetain(vol, 3)
					mustOK(t, err)
				}
				if round%3 == 2 {
					out := filepath.Join(dir, fmt.Sprint("out", round))
					_, err := imgRestore(to, vol, out, ImageRestore{Original: true})
					mustOK(t, err)
					a, _ := os.ReadFile(out)
					b, _ := os.ReadFile(path)
					if !bytes.Equal(a, b) {
						t.Fatalf("clusters of %d, round %d: the image file did not come back", 1<<cl, round)
					}
				}
			}
			gens, err := s.VolumeGenerations(vol)
			mustOK(t, err)
			last := uint64(0)
			for _, g := range gens {
				data := want[g]
				if data == nil {
					continue
				}
				if !bytes.Equal(df176Read(t, s, vol, g), data) {
					t.Fatalf("generation %d changed", g)
				}
				if last > 0 { // only what changed, over the state before: also where it became a hole
					back, out := filepath.Join(dir, fmt.Sprint("back", g)), filepath.Join(dir, fmt.Sprint("delta", g))
					mustOK(t, os.WriteFile(back, want[last], 0o644))
					_, err := imgRestore(to, vol, out, ImageRestore{Format: "qcow2", Gen: g, Base: last, Backing: back, Trust: g%2 == 0})
					mustOK(t, err)
					st, done, err := imgOpenStates(out, "", true, true)
					mustOK(t, err)
					got := make([]byte, st[1].size)
					mustOK(t, st[1].fill(got, 0))
					if done(); !bytes.Equal(got, data) {
						t.Fatalf("generation %d as changes over %d differs", g, last)
					}
				}
				last = g
			}
		}
	})
}

// TestDF176Grown: an overlay that was smaller than its backing file and grows shows what the backing file has there.
func TestDF176Grown(t *testing.T) {
	df176Stores(t, func(t *testing.T, s *Store, to imgStore) {
		dir := t.TempDir()
		rng := rand.New(rand.NewPCG(176, 3))
		base := newDF176Disk(rng, 12, 60<<12, "", nil)
		for range 90 {
			base.step()
		}
		base.save(t, filepath.Join(dir, "base.qcow2"))
		d := newDF176Disk(rng, 12, 30<<12, "base.qcow2", base.data)
		path := filepath.Join(dir, "over.qcow2")
		d.when = base.when.Add(time.Hour)
		d.step()
		d.snap()
		d.save(t, path)
		res, err := imgCapture(to, path, ImageCapture{Chain: true})
		mustOK(t, err)
		d.size, d.below = 60<<12, bytes.Clone(base.data)
		d.data = append(d.data, base.data[30<<12:]...)
		d.at = append(d.at, make([]uint64, 30)...)
		d.snap()
		d.save(t, path)
		res2, err := imgCapture(to, path, ImageCapture{Volume: res.Volume, Chain: true, Verify: true})
		mustOK(t, err)
		if res2.Base == 0 || len(res2.States) != 2 {
			t.Fatalf("captured %+v", res2)
		}
		for i, c := range res2.States {
			if !bytes.Equal(df176Read(t, s, res.Volume, c.Generation), d.data) {
				t.Errorf("state %d differs", i)
			}
		}
	})
}

// TestDF176Interrupted cuts captures at every write of the second state. What is published stays exact, the rest is no
// state, and the next capture completes it.
func TestDF176Interrupted(t *testing.T) {
	df176Stores(t, func(t *testing.T, s *Store, to imgStore) {
		dir, want := df176Fixture(t)
		for cut := 0; cut < 60; cut++ {
			vol, w, err := to.create(1 << 20)
			mustOK(t, err)
			mustOK(t, w.Close())
			path := filepath.Join(dir, "base.qcow2")
			first := 0
			if _, ok := to.(imgLocal); ok { // an uncommitted volume is gone
				r, err := s.VolumeCreate(1<<20, VolumeGeometry{})
				mustOK(t, err)
				vol = r.Volume
			}
			res, err := imgCapture(df176Cut{to, &cut, new(atomic.Int64)}, path, ImageCapture{Volume: vol})
			if err == nil {
				if cut == 0 {
					t.Fatal("nothing was cut")
				}
				break
			}
			if first = len(res.States); !errors.Is(err, errDF176Cut) {
				t.Fatal(err)
			}
			res2, err := imgCapture(to, path, ImageCapture{Volume: vol})
			mustOK(t, err)
			if first+len(res2.States) != 3 || res2.Present != first {
				t.Fatalf("cut %d: %d and %d states", cut, first, len(res2.States))
			}
			for _, c := range append(res.States, res2.States...) {
				if name := df176Name(c.Note); df176Sum(df176Read(t, s, vol, c.Generation)) != want[name] {
					t.Fatalf("cut %d: generation %d is not %s", cut, c.Generation, name)
				}
			}
		}
	})
}

var errDF176Cut = errors.New("cut")

type df176Cut struct {
	imgStore
	at *int
	n  *atomic.Int64
}

type df176CutWriter struct {
	imgWriter
	c df176Cut
}

func (c df176Cut) writer(vol string, expect uint64) (imgWriter, error) {
	w, err := c.imgStore.writer(vol, expect)
	return df176CutWriter{w, c}, err
}

func (w df176CutWriter) step() error {
	if w.c.n.Add(1) > int64(*w.c.at) {
		return errDF176Cut
	}
	return nil
}

func (w df176CutWriter) writeAll(parts []imgPart) error {
	for _, x := range parts {
		if err := w.step(); err != nil {
			w.imgWriter.writeAll([]imgPart{{x.off, x.b[:len(x.b)/2]}})
			return err
		}
		if err := w.imgWriter.writeAll([]imgPart{x}); err != nil {
			return err
		}
	}
	return nil
}

func (w df176CutWriter) WriteZeroes(off, n int64) error {
	return cmp.Or(w.step(), w.imgWriter.WriteZeroes(off, n))
}

func (w df176CutWriter) publish(note []byte) (uint64, string, error) {
	if err := w.step(); err != nil {
		return 0, "", err
	}
	return w.imgWriter.publish(note)
}

// TestDF176Refusals: what is not supported or in use is said, and publishes nothing.
func TestDF176Refusals(t *testing.T) {
	s := df163Open(t, t.TempDir())
	to := imgLocal{s}
	dir, _ := df176Fixture(t)
	path := filepath.Join(dir, "base.qcow2")
	raw, err := os.ReadFile(path)
	mustOK(t, err)
	be := binary.BigEndian
	l1 := int(be.Uint64(raw[40:]))
	l2 := int(be.Uint64(raw[l1:]) & q2Offset)
	for _, c := range []struct {
		name string
		busy bool
		edit func(b []byte) []byte
	}{
		{"dirty", true, func(b []byte) []byte { b[79] |= 1; return b }},
		{"corrupt", false, func(b []byte) []byte { b[79] |= 2; return b }},
		{"external data", false, func(b []byte) []byte { b[79] |= 4; return b }},
		{"subclusters", false, func(b []byte) []byte { b[79] |= 16; return b }},
		{"an unknown feature", false, func(b []byte) []byte { b[76] |= 1; return b }},
		{"encryption", false, func(b []byte) []byte { b[35] = 2; return b }},
		{"version 4", false, func(b []byte) []byte { b[7] = 4; return b }},
		{"cluster size", false, func(b []byte) []byte { b[23] = 30; return b }},
		{"virtual size", false, func(b []byte) []byte { b[24] = 1; return b }},
		{"L1 too short", false, func(b []byte) []byte { b[39] = 0; return b }},
		{"L1 outside", false, func(b []byte) []byte { be.PutUint64(b[40:], uint64(len(b))); return b }},
		{"L1 entry", false, func(b []byte) []byte { be.PutUint64(b[l1:], uint64(len(b))); return b }},
		{"L2 entry outside", false, func(b []byte) []byte { be.PutUint64(b[l2:], uint64(len(b))); return b }},
		{"L2 entry reserved", false, func(b []byte) []byte { be.PutUint64(b[l2:], 4096|2); return b }},
		{"compressed cluster", false, func(b []byte) []byte { clear(b[4096*8 : len(b)-4096*20]); return b }},
		{"snapshot table", false, func(b []byte) []byte { be.PutUint32(b[60:], 4000); return b }},
		{"cut", false, func(b []byte) []byte { return b[:5000] }},
		{"header", false, func(b []byte) []byte { return b[:40] }},
		{"empty", false, func(b []byte) []byte { return nil }},
	} {
		p := filepath.Join(dir, "bad")
		mustOK(t, os.WriteFile(p, c.edit(bytes.Clone(raw)), 0o644))
		res, err := imgCapture(to, p, ImageCapture{Original: true})
		if want := errImage; c.busy && !errors.Is(err, errImageBusy) || !c.busy && !errors.Is(err, want) {
			t.Errorf("%s: %v", c.name, err)
		}
		if len(res.States) > 0 && c.name != "compressed cluster" {
			t.Errorf("%s: published %d states", c.name, len(res.States))
		}
	}

	// A backing file without a format, or with a name that is no file.
	over, err := os.ReadFile(filepath.Join(dir, "over.qcow2"))
	mustOK(t, err)
	i := bytes.Index(over, []byte("\xE2\x79\x2A\xCA"))
	b := bytes.Clone(over)
	b[i] ^= 0x40 // an extension that a reader ignores
	p := filepath.Join(dir, "unsaid.qcow2")
	mustOK(t, os.WriteFile(p, b, 0o644))
	if _, err := imgCapture(to, p, ImageCapture{Chain: true}); !errors.Is(err, errImage) || !strings.Contains(err.Error(), "format") {
		t.Errorf("a backing file of unknown format: %v", err)
	}
	b = bytes.Replace(over, []byte("base.qcow2"), []byte("nbd:a:1234"), 1)
	mustOK(t, os.WriteFile(p, b, 0o644))
	if _, err := imgCapture(to, p, ImageCapture{Chain: true}); !errors.Is(err, errImage) {
		t.Errorf("a backing file behind a protocol: %v", err)
	}

	// In use: a lock as qemu takes it for a disk that a guest writes. And we keep such a writer off.
	h, err := os.OpenFile(path, os.O_RDWR, 0)
	mustOK(t, err)
	defer h.Close()
	lk := syscall.Flock_t{Type: syscall.F_RDLCK, Start: 101, Len: 1}
	if err := syscall.FcntlFlock(h.Fd(), 37, &lk); err != nil {
		t.Skip("no open file description locks:", err)
	}
	if _, err := imgCapture(to, path, ImageCapture{}); !errors.Is(err, errImageBusy) {
		t.Errorf("an image that a guest may write: %v", err)
	}
	lk.Type = syscall.F_UNLCK
	mustOK(t, syscall.FcntlFlock(h.Fd(), 37, &lk))
	f, err := imgOpenFile(path, "", true)
	mustOK(t, err)
	lk = syscall.Flock_t{Type: syscall.F_WRLCK, Start: 201, Len: 1}
	mustOK(t, syscall.FcntlFlock(h.Fd(), 36, &lk))
	if lk.Type == syscall.F_UNLCK {
		t.Error("an open image does not keep writers off")
	}
	f.close()
	if vols, err := s.Volumes(); err != nil || len(vols) > 1 { // that of the damaged cluster's image
		for _, v := range vols {
			if r, err := s.VolumeRootAt(v, 0); err == nil && parseImageNote(r.Note) == nil {
				t.Errorf("a volume %s without a state is left", v)
			}
		}
	}

	// Raw images, and one that changes while it is read.
	p = filepath.Join(dir, "raw")
	data := append(make([]byte, 100<<10), df176Cluster(6, 70001, 3)...)
	mustOK(t, os.WriteFile(p, data, 0o644))
	res, err := imgCapture(to, p, ImageCapture{Original: true, Verify: true})
	mustOK(t, err)
	if !bytes.Equal(df176Read(t, s, res.Volume, 1), data) {
		t.Error("the raw image differs")
	}
	mustOK(t, os.Truncate(p, 50<<10))
	res2, err := imgCapture(to, p, ImageCapture{Volume: res.Volume})
	mustOK(t, err)
	if len(res2.States) != 1 || !bytes.Equal(df176Read(t, s, res.Volume, 2), data[:50<<10]) {
		t.Error("the smaller raw image differs")
	}
	mustOK(t, os.WriteFile(p, data, 0o644))
	if _, err := imgCapture(df176Touch{to, p}, p, ImageCapture{Volume: res.Volume}); !errors.Is(err, errImageBusy) {
		t.Errorf("an image that changed while it was read: %v", err)
	}
	if r, err := s.VolumeRootAt(res.Volume, 0); err != nil || r.Gen != 2 {
		t.Errorf("the head is %v, %v", r, err)
	}
}

// df176Touch changes the image once the capture has opened the volume.
type df176Touch struct {
	imgLocal
	path string
}

func (d df176Touch) writer(vol string, expect uint64) (imgWriter, error) {
	if err := os.Chtimes(d.path, time.Unix(1, 0), time.Unix(1, 0)); err != nil {
		return nil, err
	}
	return d.imgLocal.writer(vol, expect)
}

// FuzzDF176Image: no file makes the reader fail otherwise than with an error, read past a buffer or use unbounded memory.
func FuzzDF176Image(f *testing.F) {
	for _, n := range []string{"base.qcow2", "over.qcow2", "v2.qcow2", "zstd.qcow2"} {
		b, err := os.ReadFile(filepath.Join("testdata/df176", n))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(uint32(0), uint64(0), b)
		l1 := uint32(binary.BigEndian.Uint64(b[40:]))
		f.Add(l1, uint64(5), b)
	}
	f.Fuzz(func(t *testing.T, at uint32, x uint64, b []byte) {
		if len(b) > 1<<20 {
			return
		}
		b = bytes.Clone(b)
		if int(at)+8 <= len(b) {
			binary.BigEndian.PutUint64(b[at:], binary.BigEndian.Uint64(b[at:])^x)
		}
		file := &imgFile{name: "fuzz", src: bytes.NewReader(b), size: int64(len(b))}
		if file.parse("") != nil {
			return
		}
		states, err := imgStates(file, 1, func(f *imgFile) (*imgFile, error) {
			return &imgFile{name: "none", src: bytes.NewReader(make([]byte, 4096)), size: 4096, vsize: 4096, cl: 16}, nil
		})
		if err != nil {
			return
		}
		for i, st := range states[:min(3, len(states))] {
			n := int64(0)
			errFar := errors.New("far")
			st.read([]VolumeRange{{0, min(st.size, 1<<30)}}, func(batch []imgChunk) error {
				for _, c := range batch {
					if c.off != n || c.n <= 0 || c.kind == volData && int64(len(c.b)) != c.n {
						t.Fatalf("a part [%d, +%d) with %d bytes after %d", c.off, c.n, len(c.b), n)
					}
					if n += c.n; n > 8<<20 {
						return errFar
					}
				}
				return nil
			})
			if i > 0 {
				st.since(states[i-1])
			}
		}
		file.packedClusters()
		file.metadata()
	})
}

// TestDF176Clone clones random ranges between generations, through the writer and through a session that other edits use
// at the same time, against byte models.
func TestDF176Clone(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(176, 2))
	const bs, blocks = 4096, 700
	src := df176Cluster(6, blocks*bs-1000, 9)
	r, err := s.VolumeImport(bytes.NewReader(src), int64(len(src)), VolumeGeometry{})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	mustOK(t, w.Discard(20*bs, 30*bs))
	mustOK(t, w.WriteZeroes(100*bs, 9*bs))
	_, err = w.Commit()
	mustOK(t, err)
	w.Close()
	clear(src[20*bs : 50*bs])
	clear(src[100*bs : 109*bs])
	rd, err := s.VolumeOpenReader(r.Volume, 0)
	mustOK(t, err)
	defer rd.Close()

	d, err := s.VolumeCreate(int64(len(src)), VolumeGeometry{})
	mustOK(t, err)
	model := make([]byte, len(src))
	pick := func() (out []VolumeClone) {
		for range 1 + rng.IntN(9) {
			n := 1 + rng.IntN(90)
			from, to := rng.IntN(blocks-n), rng.IntN(blocks-n)
			out = append(out, VolumeClone{int64(from * bs), int64(to * bs), int64(n * bs)})
		}
		if rng.IntN(3) == 0 {
			out = append(out, VolumeClone{int64((blocks - 3) * bs), int64((blocks - 3) * bs), int64(len(src) - (blocks-3)*bs)})
		}
		return out
	}
	apply := func(parts []VolumeClone) {
		for _, p := range parts {
			copy(model[p.Off:p.Off+p.Len], src[p.From:p.From+p.Len])
		}
	}
	w, err = s.VolumeOpenWriter(d.Volume, 0)
	mustOK(t, err)
	for range 20 {
		parts := pick()
		mustOK(t, w.Clone(rd, parts))
		apply(parts)
		b := df150Bytes(rng, 5000)
		off := rng.IntN(len(model) - len(b))
		w.WriteAt(b, int64(off))
		copy(model[off:], b)
	}
	for _, bad := range []VolumeClone{{1, 0, bs}, {0, 1, bs}, {0, 0, 5}, {0, 0, 0}, {-bs, 0, bs}, {0, int64(blocks * bs), bs}, {0, 0, 1 << 62}} {
		if err := w.Clone(rd, []VolumeClone{bad}); err == nil {
			t.Fatalf("%+v was cloned", bad)
		}
	}
	// Until the commit nothing but the writer names what it cloned: the source may go, and a collection may run.
	src2, err := s.VolumeImport(bytes.NewReader(df176Cluster(1, 64<<10, 77)), 64<<10, VolumeGeometry{})
	mustOK(t, err)
	rd2, err := s.VolumeOpenReader(src2.Volume, 0)
	mustOK(t, err)
	mustOK(t, w.Clone(rd2, []VolumeClone{{0, 0, 64 << 10}}))
	copy(model, df176Cluster(1, 64<<10, 77))
	rows, err := rd2.view.rows(0, 16)
	mustOK(t, err)
	live := s.captureVolumes(nil).blocks // what a collection now takes for live beside the committed generations
	for _, r := range rows {
		if r.kind != volData || !slices.Contains(live, chunkSum{r.sum, int64(r.clen)}) {
			t.Fatalf("a cloned chunk of blocks [%d, %d) is not registered", r.start, r.end())
		}
	}
	rd2.Close()
	mustOK(t, s.VolumeDelete(src2.Volume))
	for range 3 {
		_, err = s.maintainOnline(context.Background(), b4Opts())
		mustOK(t, err)
	}
	root, err := w.Commit()
	mustOK(t, err)
	stored := w.LastCommit().BlockBytes
	w.Close()
	if !bytes.Equal(df176Read(t, s, d.Volume, root.Gen), model) || stored > 20*4*bs {
		t.Fatalf("the clone differs, or stored %d bytes", stored)
	}

	// A session: others change parts of blocks meanwhile, each in a range of its own.
	x, err := s.VolumeOpenSession(d.Volume, 0, [16]byte{7})
	mustOK(t, err)
	var wg sync.WaitGroup
	const lanes = 3
	for lane := range lanes {
		seed := rng.Uint64()
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(seed, 1))
			for range 200 {
				off := (blocks-10+lane)*bs + rng.IntN(bs-600)
				b := df150Bytes(rng, 500)
				x.WriteAt(b, int64(off))
				copy(model[off:], b)
			}
		}()
	}
	for range 15 {
		p := VolumeClone{int64(rng.IntN(300) * bs), int64(rng.IntN(300) * bs), 200 * bs}
		_, err := x.Clone(rd, []VolumeClone{p})
		mustOK(t, err)
		apply([]VolumeClone{p})
		got := make([]byte, 200*bs)
		x.ReadAt(got, p.Off)
		if !bytes.Equal(got, src[p.From:][:len(got)]) {
			t.Fatal("a clone that returned does not read back")
		}
	}
	wg.Wait()
	// Parts of cloned blocks: the rest of each must be the clone's.
	for k := range 40 {
		p := VolumeClone{int64(k * bs), int64(k * bs), 3 * bs}
		done := make(chan struct{})
		b := df150Bytes(rng, 100)
		go func() { x.WriteAt(b, p.Off+3*bs+50); close(done) }()
		_, err := x.Clone(rd, []VolumeClone{p, {p.Off + 10*bs, p.Off + 3*bs, bs}})
		mustOK(t, err)
		<-done
		apply([]VolumeClone{p, {p.Off + 10*bs, p.Off + 3*bs, bs}})
		got := make([]byte, bs)
		x.ReadAt(got, p.Off+3*bs)
		if !bytes.Equal(got, model[p.Off+3*bs:][:bs]) { // the write came second
			copy(model[p.Off+3*bs+50:], b)
			if !bytes.Equal(got, model[p.Off+3*bs:][:bs]) {
				t.Fatal("a partial write beside a clone kept old bytes")
			}
		}
	}
	mustOK(t, x.Close())
	if !bytes.Equal(df176Read(t, s, d.Volume, 0), model) {
		t.Fatal("the session's result differs")
	}
	// The source goes away; the clone does not need it.
	rd.Close()
	mustOK(t, s.VolumeDelete(r.Volume))
	mustOK(t, s.Close())
	_, err = gcCollect(s.root, true)
	mustOK(t, err)
	s = df163Open(t, s.root)
	if !bytes.Equal(df176Read(t, s, d.Volume, 0), model) {
		t.Fatal("the clone lost chunks with its source")
	}
	v, err := s.Verify(true)
	if err != nil || !v.OK() {
		t.Fatal(v.Issues, err)
	}
}

// TestDF176API: the new requests refuse what they do not understand, and do exactly what they say.
func TestDF176API(t *testing.T) {
	s := df163Open(t, t.TempDir())
	l := newDF149Lab(t, s)
	r, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	h, err := l.c.open(r.Volume, "write", 0)
	mustOK(t, err)
	be := binary.BigEndian
	vector := func(n int, parts ...any) (b []byte) { // offset, bytes, ...
		b = be.AppendUint32(nil, uint32(n))
		for i := 0; i < len(parts); i += 2 {
			b = be.AppendUint64(b, uint64(parts[i].(int)))
			b = be.AppendUint32(b, uint32(len(parts[i+1].(string))))
		}
		for i := 1; i < len(parts); i += 2 {
			b = append(b, parts[i].(string)...)
		}
		return b
	}
	hq := "handle=" + h.Handle
	for _, c := range []struct {
		method, op, q string
		body          any
		status        int
	}{
		{"PUT", "write", hq + "&vector=1", vector(2, 5, "abc", 9000, "defg"), 200},
		{"PUT", "write", hq + "&vector=1", vector(3, 5, "abc", 9000, "defg"), 400},
		{"PUT", "write", hq + "&vector=1", vector(1, 5, "abc", 9000, "defg"), 400},
		{"PUT", "write", hq + "&vector=1", vector(0), 400},
		{"PUT", "write", hq + "&vector=1", vector(1, 5, ""), 400},
		{"PUT", "write", hq + "&vector=1", []byte{1, 2}, 400},
		{"PUT", "write", hq + "&vector=1&offset=3", vector(1, 5, "abc"), 400},
		{"PUT", "write", hq + "&vector=2", vector(1, 5, "abc"), 400},
		{"PUT", "write", hq + "&vector=1", vector(1, 1<<20-1, "xy"), 416},
		{"PUT", "write", hq, []byte("abc"), 400}, // an ordinary write still needs its offset
		{"POST", "publish", hq + "&note=1", []byte(`{"k": [1, 2]}`), 200},
		{"POST", "publish", hq, []byte(`{"k":1}`), 400},
		{"POST", "publish", hq + "&note=1", nil, 400},
		{"POST", "publish", hq + "&note=1", []byte(`[1]`), 400},
		{"POST", "clone", hq, map[string]any{"volume": r.Volume, "generation": 2, "parts": []VolumeClone{{8192, 40960, 4096}}}, 200},
		{"POST", "clone", hq, map[string]any{"volume": r.Volume, "generation": 2, "parts": []VolumeClone{{8192, 40961, 4096}}}, 400},
		{"POST", "clone", hq, map[string]any{"volume": r.Volume, "generation": 2, "parts": []VolumeClone{{8192, 1 << 20, 4096}}}, 416},
		{"POST", "clone", hq, map[string]any{"volume": r.Volume, "generation": 9, "parts": []VolumeClone{{0, 0, 4096}}}, 404},
		{"POST", "clone", hq, map[string]any{"volume": r.Volume, "generation": 2}, 400},
		{"GET", "changes", "volume=" + r.Volume + "&from=1", nil, 200},
		{"GET", "changes", "volume=" + r.Volume, nil, 400},
		{"GET", "changes", "volume=" + r.Volume + "&from=0", nil, 400},
		{"GET", "changes", "volume=" + r.Volume + "&from=77", nil, 404},
	} {
		if status, code, body := l.call(c.method, c.op, c.q, c.body); status != c.status {
			t.Errorf("%s %s %s: %d %s %.200s, want %d", c.method, c.op, strings.TrimPrefix(c.q, hq), status, code, body, c.status)
		}
	}
	mustOK(t, l.c.close(h.Handle, nil))
	want := make([]byte, 1<<20)
	copy(want[5:], "abc")
	copy(want[9000:], "defg")
	copy(want[40960:], want[8192:12288])
	if !bytes.Equal(df176Read(t, s, r.Volume, 0), want) {
		t.Error("the volume is not what the accepted requests make of it")
	}
	if x, err := s.VolumeRootAt(r.Volume, 2); err != nil || string(x.Note) != `{"k":[1,2]}` {
		t.Errorf("generation 2: %q, %v", x.Note, err)
	}
}
