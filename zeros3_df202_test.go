package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math/big"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func df202GoRoot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Skipf("no Go toolchain here: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// TestDF202CompilesElsewhere type-checks the engine for the systems it left when nobody looked: v0.1.1 compiled for
// them and the engine of DF199 did not.
func TestDF202CompilesElsewhere(t *testing.T) {
	root := df202GoRoot(t)
	for _, target := range []string{"darwin/arm64", "freebsd/amd64"} {
		t.Run(strings.ReplaceAll(target, "/", "_"), func(t *testing.T) {
			was := build.Default
			defer func() { build.Default = was }()
			build.Default.GOROOT, build.Default.CgoEnabled = root, false
			build.Default.GOOS, build.Default.GOARCH, _ = strings.Cut(target, "/")
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "zeros3.go", nil, parser.SkipObjectResolution)
			mustOK(t, err)
			n := 0
			conf := types.Config{
				Importer: importer.ForCompiler(fset, "source", nil),
				Sizes:    types.SizesFor("gc", build.Default.GOARCH),
				Error: func(err error) {
					if n++; n <= 20 {
						t.Error(err)
					}
				},
			}
			conf.Check("main", fset, []*ast.File{f}, nil)
		})
	}
}

// TestDF202LinuxCallNumbers compares every number with the tables of package syscall, for all processors at once.
func TestDF202LinuxCallNumbers(t *testing.T) {
	dir := filepath.Join(df202GoRoot(t), "src", "syscall")
	line := regexp.MustCompile(`(?m)^\s*SYS_([A-Z0-9_]+)\s*=\s*(\d+)`)
	for arch, c := range linuxCallNumbers {
		b, err := os.ReadFile(filepath.Join(dir, "zsysnum_linux_"+arch+".go"))
		mustOK(t, err)
		have := map[string]uintptr{}
		for _, m := range line.FindAllStringSubmatch(string(b), -1) {
			n, _ := strconv.Atoi(m[2])
			have[m[1]] = uintptr(n)
		}
		for name, n := range map[string]uintptr{
			"FALLOCATE": c.fallocate, "FDATASYNC": c.fdatasync, "FADVISE64": c.fadvise64, "MOUNT": c.mount, "SETXATTR": c.setxattr,
			"GETXATTR": c.getxattr, "LISTXATTR": c.listxattr, "REMOVEXATTR": c.removexattr, "IOCTL": c.ioctl,
		} {
			if have[name] != n || n == 0 {
				t.Errorf("%s: %s is %d, not %d", arch, name, have[name], n)
			}
		}
		for name, n := range map[string]uintptr{"SYNCFS": c.syncfs, "RENAMEAT2": c.renameat2} { // newer than some tables
			if h, ok := have[name]; ok && h != n || n == 0 {
				t.Errorf("%s: %s is %d, not %d", arch, name, h, n)
			}
		}
	}
	if hostCallsOf("darwin", "arm64") != (linuxCalls{}) || hostCallsOf("freebsd", "amd64") != (linuxCalls{}) {
		t.Error("a Linux number on another system")
	}
}

func TestDF202HostConstants(t *testing.T) {
	if d, h := hostWhences("darwin"); d != 4 || h != 3 {
		t.Errorf("macOS: SEEK_DATA %d, SEEK_HOLE %d", d, h)
	}
	if d, h := hostWhences("freebsd"); d != 3 || h != 4 {
		t.Errorf("FreeBSD: SEEK_DATA %d, SEEK_HOLE %d", d, h)
	}
	for _, c := range []struct {
		goos       string
		dev, linux uint64
	}{
		{"linux", 0x1234, 0x1234},
		{"darwin", 3<<24 | 2, 0x302}, // /dev/null
		{"darwin", 1<<24 | 0x12345, 0x12300145},
		{"freebsd", 8<<8 | 1, 0x801},
		{"freebsd", 0x12<<32 | 0x3400<<24 | 0x56<<8 | 0x78, 0}, // converted there and back only
		{"freebsd", 0, 0},
		{"darwin", 0, 0},
	} {
		l := linuxDevice(c.goos, c.dev)
		if c.linux != 0 && l != c.linux {
			t.Errorf("%s device %#x is %#x, not %#x", c.goos, c.dev, l, c.linux)
		}
		if back := hostDevice(c.goos, l); back != c.dev {
			t.Errorf("%s device %#x comes back as %#x", c.goos, c.dev, back)
		}
	}
	// What this host really does: a hole of 1 MiB, then data.
	f, err := os.Create(filepath.Join(t.TempDir(), "sparse"))
	mustOK(t, err)
	defer f.Close()
	_, err = f.WriteAt([]byte("data"), 1<<20)
	mustOK(t, err)
	if d, err := f.Seek(0, seekData); err == nil && d != 0 && d != 1<<20 {
		t.Errorf("data at %d", d)
	}
	if h, err := f.Seek(1<<20, seekHole); err == nil && h != 1<<20+4 {
		t.Errorf("a hole at %d", h)
	}
	if id := hostBootID(); currentBootID() == [16]byte{} && (len(id) > 0 || runtime.GOOS != "linux") {
		t.Errorf("no boot ID, of %q", id)
	}
	var st syscall.Stat_t
	mustOK(t, syscall.Stat(f.Name(), &st))
	fi, err := f.Stat()
	mustOK(t, err)
	if m, c := hostTimes(&st); m.Nano() != fi.ModTime().UnixNano() || c.Nano() < m.Nano() {
		t.Errorf("times %v %v, not %v", m, c, fi.ModTime())
	}
}

// TestDF202CopiesWithSwappedWhences is what macOS did to an engine that only compiled: with the two whences exchanged
// a sparse copy loses its data. It checks that copies go by hostWhences and nothing else.
func TestDF202CopiesWithSwappedWhences(t *testing.T) {
	dir := t.TempDir()
	src, err := os.Create(filepath.Join(dir, "src"))
	mustOK(t, err)
	defer src.Close()
	want := append(make([]byte, 1<<20), bytes.Repeat([]byte("data"), 40<<10)...)
	_, err = src.WriteAt(want[1<<20:], 1<<20)
	mustOK(t, err)
	mustOK(t, src.Truncate(2<<20))
	want = append(want, make([]byte, 2<<20-len(want))...)
	copied := func(name string) []byte {
		dst, err := os.Create(filepath.Join(dir, name))
		mustOK(t, err)
		defer dst.Close()
		mustOK(t, dst.Truncate(2<<20))
		mustOK(t, copySparse(dst, src, 2<<20, discardHash{}))
		b, err := os.ReadFile(dst.Name())
		mustOK(t, err)
		return b
	}
	if !bytes.Equal(copied("right"), want) {
		t.Fatal("a sparse copy differs")
	}
	if d, _ := src.Seek(0, seekData); d != 1<<20 {
		t.Skip("this file system reports no holes")
	}
	defer func(d, h int) { seekData, seekHole = d, h }(seekData, seekHole)
	seekData, seekHole = seekHole, seekData
	if bytes.Equal(copied("swapped"), want) {
		t.Fatal("the whences do not reach the copy")
	}
}

func df202Fill(rng *rand.Rand, b []byte) {
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
}

type discardHash struct{}

func (discardHash) Write(b []byte) (int, error) { return len(b), nil }
func (discardHash) Sum(b []byte) []byte         { return b }
func (discardHash) Reset()                      {}
func (discardHash) Size() int                   { return 0 }
func (discardHash) BlockSize() int              { return 1 }

// df202Bare makes this host one without any call of its own for the time of a test.
func df202Bare(t *testing.T) {
	if runtime.GOOS != "linux" {
		return
	}
	was := hostCalls
	hostCalls = linuxCalls{}
	t.Cleanup(func() { hostCalls = was })
}

// TestDF202BareHost runs what has a call of its own on Linux without it: a tree with attributes, links and a device
// goes out and comes back, a volume keeps what it flushed, a restore replaces a directory, and a mount says why not.
func TestDF202BareHost(t *testing.T) {
	df202Bare(t)
	dir := t.TempDir()
	s := newTestStore(t)

	src := filepath.Join(dir, "src")
	mustOK(t, os.MkdirAll(filepath.Join(src, "d"), 0o755))
	mustOK(t, os.WriteFile(filepath.Join(src, "d", "f"), bytes.Repeat([]byte("zeros3"), 50000), 0o640))
	mustOK(t, os.Symlink("d/f", filepath.Join(src, "l")))
	w := df150New(t, s)
	_, err := w.SyncDir(src, "", FileTreeSyncOptions{})
	mustOK(t, err)
	r, err := s.FileTreeOpenReader(df150Commit(t, w).Tree, 0)
	mustOK(t, err)
	out := filepath.Join(dir, "out")
	_, err = r.Export("", out, false)
	mustOK(t, err)
	got, err := os.ReadFile(filepath.Join(out, "l"))
	mustOK(t, err)
	if !bytes.Equal(got, bytes.Repeat([]byte("zeros3"), 50000)) {
		t.Fatal("the exported tree differs")
	}
	if err := setHostXattr(out, false, "user.a", []byte("b"), false); !errors.Is(err, syscall.EOPNOTSUPP) {
		t.Fatalf("an attribute was set: %v", err)
	}
	if x, err := hostXattrs(out, false); err != nil || len(x) != 0 {
		t.Fatalf("attributes %v, %v", x, err)
	}

	for _, n := range []string{"a", "b"} {
		mustOK(t, os.Mkdir(filepath.Join(dir, n), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(dir, n, "name"), []byte(n), 0o644))
	}
	gone, err := exchangeDirs(filepath.Join(dir, "a"), filepath.Join(dir, "b"))
	mustOK(t, err)
	if b, _ := os.ReadFile(filepath.Join(dir, "b", "name")); string(b) != "a" {
		t.Fatalf("b holds %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(gone, "name")); string(b) != "b" {
		t.Fatalf("%s holds %q", gone, b)
	}

	f, err := os.OpenFile(filepath.Join(dir, "log"), os.O_CREATE|os.O_WRONLY, 0o644) // call 0 would be a read, which it refuses
	mustOK(t, err)
	defer f.Close()
	mustOK(t, hostDatasync(f))
	if runtime.GOOS != "freebsd" {
		if err := hostPunch(f, 0, 4096); err == nil {
			t.Fatal("a hole without a call for it")
		}
	}
	if err := (&Mount{Dir: out}).attach(); err == nil || !strings.Contains(err.Error(), "needs Linux") {
		t.Fatalf("mount: %v", err)
	}
}

// TestDF202NamesThatAreOne exports, as a restored capture does, into a directory that is there already, names that differ in
// case and in Unicode form. A file system that tells them apart gets them all; another one an error, never a file less.
// ZEROS3_DF202_FOLDS says that TMPDIR is of the second kind (DF202/README.md has how one is made).
func TestDF202NamesThatAreOne(t *testing.T) {
	folds := os.Getenv("ZEROS3_DF202_FOLDS") != ""
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	for i, names := range [][]string{{"x/a", "x/A"}, {"x/\u00e9", "x/e\u0301"}, {"d/f", "D/g"}, {"x/a", "x/b"}} {
		same := folds && i < 3
		dir := t.TempDir()
		w := df150New(t, s)
		src := t.TempDir()
		pfx := fmt.Sprintf("p%d/", i)
		for _, n := range names {
			mustPutObject(t, s, "b", pfx+n, []byte(n), "", nil)
			h, err := w.OpenFile(n, os.O_CREATE|os.O_RDWR, 0o644)
			if errors.Is(err, os.ErrNotExist) {
				mustOK(t, w.Mkdir(filepath.Dir(n), 0o755))
				h, err = w.OpenFile(n, os.O_CREATE|os.O_RDWR, 0o644)
			}
			mustOK(t, err)
			_, err = h.WriteAt([]byte(n), 0)
			mustOK(t, err)
			mustOK(t, h.Close())
		}
		rd, err := s.FileTreeOpenReader(df150Commit(t, w).Tree, 0)
		mustOK(t, err)
		snap := df140Snap(t, s, "b")
		for kind, export := range map[string]func(out, stage string) error{
			"tree": func(out, stage string) error { _, err := rd.export("", out, stage, false); return err },
			"snapshot": func(out, stage string) error {
				_, err := s.snapshotExport(snap, out, stage, SnapshotExportOptions{Prefix: pfx})
				return err
			},
		} {
			for _, stage := range []string{"", filepath.Join(src, kind)} {
				if stage != "" {
					mustOK(t, os.Mkdir(stage, 0o700))
				}
				out := filepath.Join(dir, kind+strconv.FormatBool(stage != ""))
				err := export(out, stage)
				if same != (err != nil) {
					t.Errorf("%s of %q, stage %q: %v", kind, names, stage, err)
				}
				if _, lerr := os.Lstat(out); (lerr == nil) != (err == nil) {
					t.Errorf("%s of %q: %v, and %v", kind, names, err, lerr)
				}
				for _, n := range names {
					if b, rerr := os.ReadFile(filepath.Join(out, n)); err == nil && string(b) != n {
						t.Errorf("%s: %q holds %q, %v", kind, n, b, rerr)
					}
				}
			}
		}
	}
}

// TestDF202HostCall passes each kind of argument to the kernel.
func TestDF202HostCall(t *testing.T) {
	if _, err := hostCall(0, "x"); err != syscall.ENOSYS {
		t.Fatalf("no number: %v", err)
	}
	if hostCalls.setxattr == 0 {
		t.Skip("not Linux")
	}
	p := filepath.Join(t.TempDir(), "f")
	mustOK(t, os.WriteFile(p, nil, 0o644))
	if _, err := hostCall(hostCalls.setxattr, p+"\x00", "user.a", []byte("b"), 1, 0); err != syscall.EINVAL {
		t.Fatalf("a name with a NUL: %v", err)
	}
	for _, v := range []string{"value", ""} {
		if _, err := hostCall(hostCalls.setxattr, p, "user.df202", []byte(v), len(v), 0); err != nil {
			t.Skipf("no extended attributes here: %v", err)
		}
		b := make([]byte, 64)
		if n, err := hostCall(hostCalls.getxattr, p, "user.df202", b, len(b)); err != nil || string(b[:n]) != v {
			t.Fatalf("%q, %v, not %q", b[:n], err, v)
		}
	}
	if _, err := hostCall(hostCalls.getxattr, p, "user.none", make([]byte, 8), 8); err != errNoAttr {
		t.Fatalf("an attribute that is not there: %v", err)
	}
}

// TestDF202RestoreWithoutExchange cuts updates of a directory on a host that takes two renames for them. The old directory
// comes back or the new one is there, the next run finishes, also one that asks for something else, and nothing stays.
func TestDF202RestoreWithoutExchange(t *testing.T) {
	df202Bare(t)
	state := df162Make(rand.New(rand.NewPCG(202, 6)))
	s := df163Open(t, t.TempDir())
	direct := df145Serve(t, s)
	host, id := t.TempDir(), ""
	var dirs []string
	for _, kind := range []int{0, 4} {
		d := state.layout(t, host, kind)
		res, err := s.CheckpointSave(d, id, 0, nil, false, false)
		mustOK(t, err)
		id, dirs = res.Root.Tree, append(dirs, d)
	}
	for _, point := range []string{hookRestoreReady, hookRestoreAside, hookRestorePublished} {
		work := t.TempDir()
		r := &df178Run{t, s, direct, true, 0, 0}
		cfg := treeRestoreConfig{Tree: id, Gen: 1, Out: filepath.Join(work, "out")}
		r.ok(cfg)
		mustOK(t, os.WriteFile(filepath.Join(cfg.Out, "mine"), []byte("kept"), 0o644))
		cfg.Gen, cfg.Update, cfg.Delete = 2, true, true
		func() {
			defer func() { testHook = nil; recover() }()
			testHook = func(p string) {
				if p == point {
					panic("cut")
				}
			}
			r.restore(cfg)
			t.Fatalf("%s was not reached", point)
		}()
		if _, err := os.Lstat(cfg.Out); (err != nil) != (point == hookRestoreAside) {
			t.Fatalf("%s: %v", point, err)
		}
		if point != hookRestorePublished { // a run that must not replace anything finds the old directory in its place
			fresh := cfg
			fresh.Update, fresh.Delete = false, false
			if _, err := r.restore(fresh); !errors.Is(err, os.ErrExist) {
				t.Fatalf("%s: a restore over the old directory: %v", point, err)
			}
			if b, err := os.ReadFile(filepath.Join(cfg.Out, "mine")); string(b) != "kept" {
				t.Fatalf("%s: a file of the old directory: %q, %v", point, b, err)
			}
		}
		r.ok(cfg)
		df178Same(t, cfg.Out, dirs[1], nil)
		df178Alone(t, work)
	}
}

// df202Poly is polyTag from its definition.
func df202Poly(r0, r1 uint64, b []byte) (t stagedTag) {
	le := func(b []byte) *big.Int {
		x := new(big.Int)
		for i := len(b) - 1; i >= 0; i-- {
			x.Or(x.Lsh(x, 8), big.NewInt(int64(b[i])))
		}
		return x
	}
	key := binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, r0&0x0ffffffc0fffffff), r1&0x0ffffffc0ffffffc)
	r, h := le(key), new(big.Int)
	p := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 130), big.NewInt(5))
	for len(b) > 0 {
		n := min(16, len(b))
		h.Add(h, le(append(bytes.Clone(b[:n]), 1)))
		h.Mod(h.Mul(h, r), p)
		b = b[n:]
	}
	for i := range t {
		t[i] = byte(new(big.Int).Rsh(h, uint(8*i)).Uint64())
	}
	return t
}

func TestDF202PolyTag(t *testing.T) {
	// RFC 8439, 2.5.2; the tag there has s added.
	key, _ := hex.DecodeString("85d6be7857556d337f4452fe42d506a80103808afb0db2fd4abff6af4149f51b")
	k0, k1 := binary.LittleEndian.Uint64(key), binary.LittleEndian.Uint64(key[8:])
	tag := polyTag(k0, k1, []byte("Cryptographic Forum Research Group"))
	sum := new(big.Int)
	for _, x := range [][]byte{tag[:], key[16:]} {
		v := new(big.Int)
		for i := 15; i >= 0; i-- {
			v.Or(v.Lsh(v, 8), big.NewInt(int64(x[i])))
		}
		sum.Add(sum, v)
	}
	want, _ := new(big.Int).SetString("a927010caf8b2bc2c6365130c11d06a8", 16)
	if sum.And(sum, new(big.Int).SetBytes(bytes.Repeat([]byte{255}, 16))).Cmp(want) != 0 {
		t.Fatalf("RFC 8439: %x, not %x", sum, want)
	}
	// All lengths near blocks, and messages and keys that carry through every limb.
	rng := rand.New(rand.NewPCG(202, 0))
	fills := []func([]byte){
		func(b []byte) { df202Fill(rng, b) },
		func(b []byte) { copy(b, bytes.Repeat([]byte{0xff}, len(b))) },
		func(b []byte) {},
	}
	for n := range 70 {
		for i, fill := range fills {
			b := make([]byte, n)
			fill(b)
			for _, r := range [][2]uint64{{rng.Uint64(), rng.Uint64()}, {^uint64(0), ^uint64(0)}, {1, 0}, {2, 0}} {
				if got, want := polyTag(r[0], r[1], b), df202Poly(r[0], r[1], b); got != want {
					t.Fatalf("%d bytes of kind %d at %x: %x, not %x", n, i, r, got, want)
				}
			}
		}
	}
	// h ends between p and 2^130: r = 1 leaves the message itself.
	b := bytes.Repeat([]byte{0xff}, 16)
	b[0] = 0xfb
	for _, m := range [][]byte{b, append(bytes.Clone(b), b...), append(append(bytes.Clone(b), b...), 1)} {
		if got, want := polyTag(1, 0, m), df202Poly(1, 0, m); got != want {
			t.Fatalf("at the modulus: %x, not %x", got, want)
		}
	}
}

// TestDF202StagedTags proves a staged pack with either tag, and finds one changed bit, and a tail that moved, with both.
func TestDF202StagedTags(t *testing.T) {
	k := newStagedKey()
	poly := k
	poly.gmac = nil
	rng := rand.New(rand.NewPCG(202, 1))
	was := stagedMAC
	defer func() { stagedMAC = was }()
	for name, k := range map[string]stagedKey{"gmac": k, "poly": poly} {
		stagedMAC = func() stagedKey { return k }
		seen := map[stagedTag]string{}
		add := func(b []byte, what string) {
			g := stagedTagOf(b)
			if w, ok := seen[g]; ok {
				t.Fatalf("%s: %s and %s have one tag", name, what, w)
			}
			seen[g] = what
		}
		b := make([]byte, 4099)
		df202Fill(rng, b)
		add(b, "the record")
		for i := range len(b) * 8 {
			b[i/8] ^= 1 << (i % 8)
			add(b, fmt.Sprintf("bit %d", i))
			b[i/8] ^= 1 << (i % 8)
		}
		for i := range 40 {
			add(b[:len(b)-1-i], fmt.Sprintf("%d fewer", i+1))
		}
		add(append(bytes.Clone(b), 0), "a zero more")
		s := newTestStore(t)
		data := make([]byte, 20<<20)
		df202Fill(rng, data)
		mustOK(t, s.CreateBucket("b"))
		mustPutObject(t, s, "b", "k", data, "", nil)
		if _, got, err := s.GetObject("b", "k"); err != nil || !bytes.Equal(got, data) {
			t.Fatalf("%s: the object differs, %v", name, err)
		}
	}
}
