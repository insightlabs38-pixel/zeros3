package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// df209Gen is a generation with the bytes it must have.
type df209Gen struct {
	vol string
	gen uint64
	b   []byte
}

// df209History makes generations of a volume and of forks of it: writes, holes, zeros, moved and restored content, other sizes, compactions.
func df209History(t *testing.T, s *Store, rng *rand.Rand, n int) (out []df209Gen) {
	t.Helper()
	const size = 400 << 12
	r, err := s.VolumeCreate(size, VolumeGeometry{Fanout: 16})
	mustOK(t, err)
	out = append(out, df209Gen{r.Volume, r.Gen, make([]byte, size)})
	heads := map[string]df209Gen{r.Volume: out[0]}
	vols := []string{r.Volume}
	for len(out) < n {
		if len(vols) < 4 && rng.IntN(5) == 0 {
			g := out[rng.IntN(len(out))]
			r, err := s.VolumeFork(g.vol, g.gen)
			mustOK(t, err)
			f := df209Gen{r.Volume, 1, g.b}
			out, vols, heads[r.Volume] = append(out, f), append(vols, r.Volume), f
			continue
		}
		vol := vols[rng.IntN(len(vols))]
		b := bytes.Clone(heads[vol].b)
		if rng.IntN(8) == 0 {
			res, err := s.VolumeCompact(vol, 90)
			mustOK(t, err)
			if g := (df209Gen{vol, res.Root.Gen, b}); g.gen != heads[vol].gen {
				out, heads[vol] = append(out, g), g
			}
			continue
		}
		w, err := s.VolumeOpenWriter(vol, 0)
		mustOK(t, err)
		for k := rng.IntN(5); k >= 0; k-- {
			off := rng.Int64N(int64(len(b)))
			m := min(1+rng.Int64N(1<<uint(1+rng.IntN(19))), int64(len(b))-off)
			switch rng.IntN(7) {
			case 0:
				mustOK(t, w.Discard(off, m))
				clear(b[off : off+m])
			case 1:
				mustOK(t, w.WriteZeroes(off, m))
				clear(b[off : off+m])
			case 2: // what another generation has there or elsewhere
				old := out[rng.IntN(len(out))].b
				at := rng.Int64N(int64(len(old))) &^ 4095
				p := old[at:min(at+m, int64(len(old)))]
				off &^= 4095
				p = p[:min(int64(len(p)), int64(len(b))-off)]
				_, err := w.WriteAt(p, off)
				mustOK(t, err)
				copy(b[off:], p)
			default:
				p := df150Bytes(rng, int(m))
				_, err := w.WriteAt(p, off)
				mustOK(t, err)
				copy(b[off:], p)
			}
		}
		if rng.IntN(5) == 0 {
			m := size/2 + rng.Int64N(size)
			mustOK(t, w.Resize(m))
			b = append(b[:min(m, int64(len(b)))], make([]byte, max(0, m-int64(len(b))))...)
		}
		r, err := w.CommitNote([]byte("{}"))
		mustOK(t, err)
		mustOK(t, w.Close())
		g := df209Gen{vol, r.Gen, b}
		out, heads[vol] = append(out, g), g
	}
	return out
}

// df209Differ returns the blocks in which two contents differ, and where only one has any.
func df209Differ(a, b []byte) (out []VolumeRange) {
	both, all := int64(min(len(a), len(b))), int64(max(len(a), len(b)))
	for o := int64(0); o < both; o += 4096 {
		if e := min(o+4096, both); !bytes.Equal(a[o:e], b[o:e]) {
			out = imgAddRange(out, o, e-o)
		}
	}
	if both < all {
		out = imgAddRange(out, both, all-both)
	}
	return out
}

// TestDF209Changes compares generations across forks with byte models: exactly the blocks that differ, in pages and at once, here and
// from a server; and the maps' answer contains them.
func TestDF209Changes(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(209, 1))
	gens := df209History(t, s, rng, 40)
	l := newDF149Lab(t, s)
	defer func(n int64) { volExactBytes = n }(volExactBytes)
	volExactBytes = 300 << 10
	for k := 0; k < 150; k++ {
		a, b := gens[rng.IntN(len(gens))], gens[rng.IntN(len(gens))]
		want := df209Differ(a.b, b.b)
		if len(want) == 0 {
			want = []VolumeRange{}
		}
		all, _, err := s.VolumeChangesFrom(a.vol, a.gen, b.vol, b.gen, 0, 0, false)
		mustOK(t, err)
		if u := imgUnion(all, want); !slices.Equal(u, imgUnion(all, nil)) {
			t.Fatalf("%v to %v: the maps name %v, the bytes differ in %v", a.gen, b.gen, all, want)
		}
		exact, next, err := s.VolumeChangesFrom(a.vol, a.gen, b.vol, b.gen, 0, 0, true)
		mustOK(t, err)
		if !slices.Equal(exact, want) || next != 0 {
			t.Fatalf("%d to %d: %v (next %d), want %v", a.gen, b.gen, exact, next, want)
		}
		var paged []VolumeRange
		for off, steps := int64(0), 0; ; steps++ {
			p, next, err := s.VolumeChangesFrom(a.vol, a.gen, b.vol, b.gen, off, 1+k%4, true)
			mustOK(t, err)
			for _, r := range p {
				paged = imgAddRange(paged, r.Off, r.Len)
			}
			if next == 0 {
				break
			}
			if next <= off || steps > 2000 {
				t.Fatalf("no progress at %d", off)
			}
			off = next
		}
		if !slices.Equal(append([]VolumeRange{}, paged...), want) {
			t.Fatalf("%d to %d: %v in pages, want %v", a.gen, b.gen, paged, want)
		}
		if k%10 == 0 {
			far, err := l.c.changesFrom(a.vol, a.gen, b.vol, b.gen, k%20 == 0)
			mustOK(t, err)
			if k%20 == 0 && !slices.Equal(append([]VolumeRange{}, far...), want) || k%20 != 0 && !slices.Equal(append([]VolumeRange{}, far...), all) {
				t.Fatalf("from the server: %v", far)
			}
		}
	}
	other, err := s.VolumeCreate(1<<20, VolumeGeometry{Block: 8192})
	mustOK(t, err)
	if _, _, err := s.VolumeChangesFrom(other.Volume, 1, gens[0].vol, 1, 0, 0, true); !errors.Is(err, errVolumeConflict) {
		t.Fatal(err)
	}
	if _, err := l.c.changesFrom(newUUIDv7(), 1, gens[0].vol, 1, false); !errors.Is(err, errNoSuchVolume) {
		t.Fatal(err)
	}
}

// TestDF209ChangesOfOwners: below an owner's path the volume that is compared with must be the owner's too.
func TestDF209ChangesOfOwners(t *testing.T) {
	s := df163Open(t, t.TempDir())
	l := newDF149Lab(t, s)
	mine, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	theirs, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	df184Do(t, s, OwnerRequest{Op: "create", Name: "me"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "me", Roots: []string{"volume:" + mine.Volume}})
	c := l.c
	c.cfg.Endpoint += zeros3OwnerPrefix + "me"
	if _, err := c.changesFrom(mine.Volume, 1, mine.Volume, 1, false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.changesFrom(theirs.Volume, 1, mine.Volume, 1, false); !errors.Is(err, errNoSuchVolume) {
		t.Fatalf("a volume of somebody else was compared: %v", err)
	}
	// Since DF231 roots and chunks are served below an owner's path by what the owner has had: its own volume checks out, another's not.
	src := c.volAway().src(1, 0)
	defer src.close()
	if _, err = checkoutDisk(context.Background(), DiskCheckout{Volume: mine.Volume, Out: filepath.Join(t.TempDir(), "d"), Source: src}); err != nil {
		t.Fatalf("checkout of the owner's volume below its path: %v", err)
	}
	other := c.volAway().src(1, 0)
	defer other.close()
	if _, err = checkoutDisk(context.Background(), DiskCheckout{Volume: theirs.Volume, Out: filepath.Join(t.TempDir(), "e"), Source: other}); err == nil {
		t.Fatal("checkout of a volume of somebody else below an owner's path")
	}
}

// df209Lab runs checkouts of one file.
type df209Lab struct {
	t   *testing.T
	out string
	src func() volSource
}

func df209Stores(t *testing.T, fn func(t *testing.T, s *Store, l *df209Lab)) {
	for _, far := range []bool{false, true} {
		t.Run(map[bool]string{false: "store", true: "server"}[far], func(t *testing.T) {
			s := df163Open(t, t.TempDir())
			l := &df209Lab{t: t, out: filepath.Join(t.TempDir(), "disk.raw"), src: func() volSource { return s.volAway().src(0, 0) }}
			if far {
				c := newDF149Lab(t, s).c
				l.src = func() volSource { return c.volAway().src(3, 0) }
			}
			fn(t, s, l)
		})
	}
}

func (l *df209Lab) run(g df209Gen, opt ...string) (DiskCheckoutResult, error) {
	src := l.src()
	defer src.close()
	return checkoutDisk(context.Background(), DiskCheckout{Volume: g.vol, Gen: g.gen, Out: l.out, Source: src,
		Overwrite: slices.Contains(opt, "overwrite"), Check: slices.Contains(opt, "check")})
}

func (l *df209Lab) ok(g df209Gen, opt ...string) DiskCheckoutResult {
	l.t.Helper()
	res, err := l.run(g, opt...)
	mustOK(l.t, err)
	l.holds(g)
	if names, _ := os.ReadDir(filepath.Dir(l.out)); len(names) != 2 {
		l.t.Fatalf("beside the disk and its receipt: %v", names)
	}
	return res
}

func (l *df209Lab) holds(g df209Gen) {
	l.t.Helper()
	b, err := os.ReadFile(l.out)
	mustOK(l.t, err)
	if d := df209Differ(b, g.b); len(d) > 0 {
		l.t.Fatalf("the disk does not hold generation %d of %s: %v", g.gen, g.vol, d)
	}
}

func (l *df209Lab) refused(want error, g df209Gen, opt ...string) {
	l.t.Helper()
	before, _ := os.ReadFile(l.out)
	if _, err := l.run(g, opt...); !errors.Is(err, want) {
		l.t.Fatalf("got %v, want %v", err, want)
	}
	if after, _ := os.ReadFile(l.out); !bytes.Equal(before, after) {
		l.t.Fatal("a refused checkout wrote to the disk")
	}
}

// TestDF209Checkout walks one file through generations of a volume and its forks. From a proven base it does not read what the maps share.
func TestDF209Checkout(t *testing.T) {
	df209Stores(t, func(t *testing.T, s *Store, l *df209Lab) {
		rng := rand.New(rand.NewPCG(209, 2))
		gens := df209History(t, s, rng, 40)
		if res := l.ok(gens[0]); res.How != "new" {
			t.Fatalf("%+v", res)
		}
		at := gens[0]
		for k := 0; k < 60; k++ {
			g := gens[rng.IntN(len(gens))]
			var opt []string
			if g.vol != at.vol {
				opt = []string{"overwrite"} // not all forks are of each other
			}
			if k%9 == 8 {
				opt = append(opt, "check")
			}
			named, _, err := s.VolumeChangesFrom(at.vol, at.gen, g.vol, g.gen, 0, 0, false)
			mustOK(t, err)
			sum := int64(0)
			for _, r := range named {
				sum += r.Len
			}
			res := l.ok(g, opt...)
			how := "changes"
			switch {
			case g.vol == at.vol && g.gen == at.gen && k%9 != 8:
				how = "current"
			case k%9 == 8:
				how = "compared"
			}
			if res.How != how {
				t.Fatalf("%s, want %s", res.How, how)
			}
			if how == "changes" && (res.Mapped > sum || res.Read > 2*sum || res.Written+res.Cleared+res.Equal > sum) {
				t.Fatalf("the maps differ in %d bytes: %+v", sum, res)
			}
			at = g
		}
	})
}

// TestDF209Holes: what a generation has as holes or zeros takes no room in the disk.
func TestDF209Holes(t *testing.T) {
	df209Stores(t, func(t *testing.T, s *Store, l *df209Lab) {
		rng := rand.New(rand.NewPCG(209, 3))
		r, err := s.VolumeCreate(64<<20, VolumeGeometry{})
		mustOK(t, err)
		m := make([]byte, 64<<20)
		edit := func(fn func(w *VolumeWriter)) df209Gen {
			w, err := s.VolumeOpenWriter(r.Volume, 0)
			mustOK(t, err)
			defer w.Close()
			fn(w)
			r, err := w.Commit()
			mustOK(t, err)
			return df209Gen{r.Volume, r.Gen, bytes.Clone(m)}
		}
		full := edit(func(w *VolumeWriter) {
			b := df150Bytes(rng, 8<<20)
			copy(m[16<<20:], b)
			_, err := w.WriteAt(b, 16<<20)
			mustOK(t, err)
		})
		less := edit(func(w *VolumeWriter) {
			mustOK(t, w.Discard(17<<20, 3<<20))
			mustOK(t, w.WriteZeroes(21<<20, 3<<20))
			clear(m[17<<20 : 20<<20])
			clear(m[21<<20 : 24<<20])
		})
		room := func() int64 {
			var st syscall.Stat_t
			mustOK(t, syscall.Stat(l.out, &st))
			return st.Blocks * 512
		}
		l.ok(full)
		if n := room(); n < 8<<20 || n > 9<<20 {
			t.Fatalf("8 MiB of data take %d", n)
		}
		res := l.ok(less)
		if n := room(); runtime.GOOS == "linux" && n > 3<<20 {
			t.Fatalf("2 MiB of data take %d", n)
		}
		if res.Cleared != 6<<20 || res.Fetched != 0 || res.Written != 0 {
			t.Fatalf("%+v", res)
		}
		if res = l.ok(full); res.Written != 6<<20 {
			t.Fatalf("%+v", res)
		}
	})
}

// TestDF209Moved: content that moved inside the disk, over its own old place too, is not fetched.
func TestDF209Moved(t *testing.T) {
	df209Stores(t, func(t *testing.T, s *Store, l *df209Lab) {
		rng := rand.New(rand.NewPCG(209, 4))
		const size = 8 << 20
		b := df150Bytes(rng, size)
		r, err := s.VolumeImport(bytes.NewReader(b), size, VolumeGeometry{})
		mustOK(t, err)
		a := df209Gen{r.Volume, 1, b}
		w, err := s.VolumeOpenWriter(r.Volume, 0)
		mustOK(t, err)
		rd, err := s.VolumeOpenReader(r.Volume, 1)
		mustOK(t, err)
		const by = 256 << 10
		mustOK(t, w.Clone(rd, []VolumeClone{{From: 0, Off: by, Len: size - by}}))
		rd.Close()
		_, err = w.WriteAt(b[:by], 0) // the first part again: known by its content, wherever the disk has it
		mustOK(t, err)
		_, err = w.Commit()
		mustOK(t, err)
		w.Close()
		moved := df209Gen{r.Volume, 2, append(bytes.Clone(b[:by]), b[:size-by]...)}
		l.ok(a)
		if res := l.ok(moved); res.Fetched > size/16 || res.Local < size*7/8 {
			t.Fatalf("moved by %d: %+v", by, res)
		}
		if res := l.ok(a); res.Fetched > by+(256<<10) {
			t.Fatalf("moved back: %+v", res)
		}
	})
}

// TestDF209Refused: files that hold something nobody proved are left alone, and brought to the generation when that is asked for.
func TestDF209Refused(t *testing.T) {
	df209Stores(t, func(t *testing.T, s *Store, l *df209Lab) {
		rng := rand.New(rand.NewPCG(209, 5))
		size := 1 << 20
		make1 := func() (a, b df209Gen) {
			x := df150Bytes(rng, size)
			r, err := s.VolumeImport(bytes.NewReader(x), int64(size), VolumeGeometry{})
			mustOK(t, err)
			w, err := s.VolumeOpenWriter(r.Volume, 0)
			mustOK(t, err)
			defer w.Close()
			y := bytes.Clone(x)
			copy(y[300000:], "changed")
			_, err = w.WriteAt([]byte("changed"), 300000)
			mustOK(t, err)
			_, err = w.Commit()
			mustOK(t, err)
			return df209Gen{r.Volume, 1, x}, df209Gen{r.Volume, 2, y}
		}
		a, b := make1()
		other, _ := make1()

		mustOK(t, os.WriteFile(l.out, []byte("somebody's"), 0o600))
		l.refused(errDiskUnknown, a)
		l.ok(a, "overwrite")
		if fi, _ := os.Stat(l.out); fi.Mode().Perm() != 0o600 {
			t.Fatalf("mode %v", fi.Mode())
		}

		// A guest's write shows, however short after the checkout and even if the time is set back.
		for _, back := range []bool{false, true} {
			fi, err := os.Stat(l.out)
			mustOK(t, err)
			f, err := os.OpenFile(l.out, os.O_RDWR, 0)
			mustOK(t, err)
			_, err = f.WriteAt([]byte{b.b[500000] ^ 1}, 500000)
			mustOK(t, err)
			f.Close()
			if back {
				mustOK(t, os.Chtimes(l.out, fi.ModTime(), fi.ModTime()))
				res := l.ok(b) // no ordinary write: compared, whatever it was
				if res.How != "compared" || res.Fetched > 512<<10 {
					t.Fatalf("%+v", res)
				}
				break
			}
			l.refused(errDiskChanged, b)
			l.refused(errDiskChanged, a)
			if res := l.ok(b, "overwrite"); res.How != "compared" || res.Fetched > 512<<10 {
				t.Fatalf("%+v", res)
			}
		}
		mustOK(t, os.Chmod(l.out, 0o640)) // the content is the same
		if res := l.ok(b); res.How != "compared" || res.Written != 0 {
			t.Fatalf("%+v", res)
		}

		// Another volume is refused; a fork is the same disk's.
		l.refused(errDiskOther, other)
		r, err := s.VolumeFork(a.vol, 1)
		mustOK(t, err)
		if res := l.ok(df209Gen{r.Volume, 1, a.b}); res.How != "changes" || res.Fetched > 256<<10 {
			t.Fatalf("%+v", res)
		}
		l.ok(b)
		l.ok(other, "overwrite")

		// In use: by a checkout, by qemu's locks.
		f, err := os.OpenFile(l.out, os.O_RDWR, 0)
		mustOK(t, err)
		mustOK(t, syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB))
		l.refused(errDiskBusy, a, "overwrite")
		mustOK(t, syscall.Flock(int(f.Fd()), syscall.LOCK_UN))
		if runtime.GOOS == "linux" {
			lk := syscall.Flock_t{Type: syscall.F_RDLCK, Start: 101, Len: 1} // "I may write"
			mustOK(t, syscall.FcntlFlock(f.Fd(), 37, &lk))
			l.refused(errDiskBusy, a, "overwrite")
		}
		f.Close()

		// A damaged receipt is no proof and no reason to guess.
		p := filepath.Join(filepath.Dir(l.out), ".disk.raw.zeros3")
		x, err := os.ReadFile(p)
		mustOK(t, err)
		mustOK(t, os.WriteFile(p, bytes.Replace(x, []byte(`"generation":1`), []byte(`"generation":2`), 1), 0o644))
		if _, err := l.run(other); err == nil || !strings.Contains(err.Error(), "damaged") {
			t.Fatal(err)
		}
		mustOK(t, os.Remove(p))
		l.refused(errDiskUnknown, other)
		mustOK(t, os.Remove(l.out))
		mustOK(t, os.Symlink("elsewhere", l.out))
		if _, err := l.run(other, "overwrite"); err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Fatal(err)
		}
		mustOK(t, os.Remove(l.out))
		if _, err := l.run(df209Gen{vol: newUUIDv7(), gen: 1}); !errors.Is(err, errNoSuchVolume) {
			t.Fatal(err)
		}
		if names, _ := os.ReadDir(filepath.Dir(l.out)); len(names) != 0 {
			t.Fatalf("left behind: %v", names)
		}
	})
}

// TestDF209BaseGone: without the base's generation, or with another geometry, the disk is read instead, and little is fetched.
func TestDF209BaseGone(t *testing.T) {
	df209Stores(t, func(t *testing.T, s *Store, l *df209Lab) {
		rng := rand.New(rand.NewPCG(209, 6))
		size := 4 << 20
		m := df150Bytes(rng, size)
		r, err := s.VolumeImport(bytes.NewReader(m), int64(size), VolumeGeometry{})
		mustOK(t, err)
		l.ok(df209Gen{r.Volume, 1, m})
		for i := range 3 {
			w, err := s.VolumeOpenWriter(r.Volume, 0)
			mustOK(t, err)
			p := df150Bytes(rng, 4096)
			copy(m[(100+i)*4096:], p)
			_, err = w.WriteAt(p, int64(100+i)*4096)
			mustOK(t, err)
			_, err = w.Commit()
			mustOK(t, err)
			w.Close()
		}
		_, err = s.VolumeRetain(r.Volume, 1)
		mustOK(t, err)
		res := l.ok(df209Gen{r.Volume, 4, m})
		if res.How != "compared" || res.Fetched > int64(size/8) || res.Read < int64(size)/2 {
			t.Fatalf("%+v", res)
		}
		o, err := s.VolumeImport(bytes.NewReader(m), int64(size), VolumeGeometry{Block: 8192})
		mustOK(t, err)
		if res := l.ok(df209Gen{o.Volume, 1, m}, "overwrite"); res.How != "compared" {
			t.Fatalf("%+v", res)
		}
	})
}

// TestDF209Cuts ends checkouts at every point. Until the receipt announces the change the disk is as it was; from there on the next
// run completes it without the source. Whatever generation is asked for next, the result is exact, and what was collected is used.
func TestDF209Cuts(t *testing.T) {
	defer func() { diskTestHook = nil }()
	stop := errors.New("cut")
	df209Stores(t, func(t *testing.T, s *Store, l *df209Lab) {
		rng := rand.New(rand.NewPCG(209, 7))
		const size = 6 << 20
		m := df150Bytes(rng, size)
		r, err := s.VolumeImport(bytes.NewReader(m), size, VolumeGeometry{})
		mustOK(t, err)
		gens := []df209Gen{{r.Volume, 1, bytes.Clone(m)}}
		for range 2 {
			w, err := s.VolumeOpenWriter(r.Volume, 0)
			mustOK(t, err)
			for range 24 {
				off := int64(rng.IntN(size/4096)) * 4096
				p := df150Bytes(rng, int(min(40<<10, size-off)))
				copy(m[off:], p)
				_, err := w.WriteAt(p, off)
				mustOK(t, err)
				off = int64(rng.IntN(size/4096)) * 4096
				mustOK(t, w.Discard(off, 4096))
				clear(m[off : off+4096])
			}
			r, err := w.Commit()
			mustOK(t, err)
			w.Close()
			gens = append(gens, df209Gen{r.Volume, r.Gen, bytes.Clone(m)})
		}
		points := []string{"copied", "fetched", "fetched+", "collected", "announced", "placing", "placing+", "placed", "recorded"}
		for _, fresh := range []bool{false, true} {
			for _, point := range points {
				for next := range gens {
					name := fmt.Sprintf("%s fresh=%v next=%d", point, fresh, next)
					if fresh {
						os.Remove(l.out)
					} else {
						l.ok(gens[0], "overwrite")
					}
					at, late := strings.CutSuffix(point, "+")
					var mu sync.Mutex
					seen, hit := 0, false
					diskTestHook = func(p string) error {
						if p != at {
							return nil
						}
						mu.Lock()
						defer mu.Unlock()
						if seen++; late && seen < 6 {
							return nil
						}
						hit = true
						return stop
					}
					was, err := l.run(gens[1])
					diskTestHook = nil
					if !hit { // a new disk is not put in place piece by piece
						mustOK(t, err)
						continue
					}
					if !errors.Is(err, stop) {
						t.Fatalf("%s: %v", name, err)
					}
					announced := !slices.Contains([]string{"copied", "fetched", "collected"}, at)
					if _, err := os.Lstat(l.out); !announced && fresh && err == nil {
						t.Fatalf("%s: a disk that is not complete has its name", name)
					} else if !announced && !fresh {
						l.holds(gens[0])
					}
					if announced && at != "recorded" && next == 1 {
						// The source is gone: the disk is completed all the same.
						src := l.src
						l.src = func() volSource { return df209Gone{} }
						_, err := l.run(gens[1])
						if l.src = src; err == nil || !strings.Contains(err.Error(), "gone") {
							t.Fatalf("%s: %v", name, err)
						}
						l.holds(gens[1])
					}
					res := l.ok(gens[next])
					if res.Finished != (announced && at != "recorded" && next != 1) {
						t.Fatalf("%s: %+v", name, res)
					}
					if next == 1 && (late && at == "fetched" || at == "collected") && (res.Resumed == 0 || res.Fetched > was.Fetched && at == "collected") {
						t.Fatalf("%s: nothing of the cut run was used: first %+v, then %+v", name, was, res)
					}
				}
			}
		}
	})
}

type df209Gone struct{}

func (df209Gone) root(string, uint64) (*VolumeRoot, error) {
	return nil, errors.New("the source is gone")
}
func (df209Gone) fetch(context.Context, []chunkSum, func(int, []byte) error) error {
	return errors.New("the source is gone")
}
func (df209Gone) counts() (int64, int64) { return 0, 0 }
func (df209Gone) close()                 {}

// TestDF209Lies: histories, receipts, disks and logs that are not what they say do not make a wrong disk.
func TestDF209Lies(t *testing.T) {
	defer func() { diskTestHook = nil }()
	df209Stores(t, func(t *testing.T, s *Store, l *df209Lab) {
		rng := rand.New(rand.NewPCG(209, 12))
		const size, by = 4 << 20, 256 << 10
		edit := func(s *Store, vol string, fn func(w *VolumeWriter) error) {
			w, err := s.VolumeOpenWriter(vol, 0)
			mustOK(t, err)
			mustOK(t, fn(w))
			_, err = w.Commit()
			mustOK(t, err)
			mustOK(t, w.Close())
		}
		b := df150Bytes(rng, size)
		r, err := s.VolumeImport(bytes.NewReader(b), size, VolumeGeometry{})
		mustOK(t, err)
		one := df209Gen{r.Volume, 1, b}

		// Another store has the same volume with another second generation.
		other := df163Open(t, t.TempDir())
		var bundle bytes.Buffer
		_, err = s.VolumeBundleExport(r.Volume, 1, 0, &bundle)
		mustOK(t, err)
		_, err = other.VolumeBundleImport(&bundle, false)
		mustOK(t, err)
		put := func(s *Store, seed byte) df209Gen {
			x := bytes.Clone(b)
			p := bytes.Repeat([]byte{seed}, 9000)
			copy(x[1<<20:], p)
			edit(s, r.Volume, func(w *VolumeWriter) error { _, err := w.WriteAt(p, 1<<20); return err })
			return df209Gen{r.Volume, 2, x}
		}
		here, there := put(s, 1), put(other, 2)
		far := &df209Lab{t: t, out: l.out, src: func() volSource { return other.volAway().src(0, 0) }}
		far.ok(there)
		if res := l.ok(here); res.How != "compared" {
			t.Fatalf("a generation of another history was the base: %+v", res)
		}

		// Everything moves. The disk has rotted since, which its times do not say: chunks from there are proved like any others.
		l.ok(one)
		edit(s, r.Volume, func(w *VolumeWriter) error {
			rd, err := s.VolumeOpenReader(r.Volume, 1)
			mustOK(t, err)
			defer rd.Close()
			_, err = w.WriteAt(b[size-by:], 0)
			return cmp.Or(w.Clone(rd, []VolumeClone{{From: 0, Off: by, Len: size - by}}), err)
		})
		moved := df209Gen{r.Volume, 3, append(bytes.Clone(b[size-by:]), b[:size-by]...)}
		f, err := os.OpenFile(l.out, os.O_RDWR, 0)
		mustOK(t, err)
		_, err = f.WriteAt([]byte("rot"), 2<<20)
		mustOK(t, err)
		f.Close()
		receipt := filepath.Join(filepath.Dir(l.out), ".disk.raw.zeros3")
		rc, err := readDiskReceipt(receipt)
		mustOK(t, err)
		rc.File, err = diskSettled(l.out)
		mustOK(t, err)
		mustOK(t, rc.write(receipt))
		if res := l.ok(moved); res.How != "changes" || res.Local == 0 {
			t.Fatalf("%+v", res)
		}

		// Collected chunks that were damaged are collected again.
		stop := errors.New("cut")
		cut := func(at string, g df209Gen) {
			diskTestHook = func(p string) error {
				if p == at {
					return stop
				}
				return nil
			}
			_, err := l.run(g)
			if diskTestHook = nil; !errors.Is(err, stop) {
				t.Fatal(err)
			}
		}
		cut("collected", one)
		log, err := os.ReadFile(receipt + "-new")
		mustOK(t, err)
		log[len(log)/2] ^= 1
		mustOK(t, os.WriteFile(receipt+"-new", log, 0o600))
		if res := l.ok(one); res.Resumed == 0 || res.Resumed > size*3/4 {
			t.Fatalf("%+v", res)
		}

		// Somebody writes to a disk that is half changed, where the change does not reach.
		cut("placing", here)
		f, err = os.OpenFile(l.out, os.O_RDWR, 0)
		mustOK(t, err)
		_, err = f.WriteAt([]byte("lost anyway"), 3<<20)
		mustOK(t, err)
		f.Close()
		if res := l.ok(here); !res.Finished || res.How != "compared" {
			t.Fatalf("%+v", res)
		}
	})
}

// TestDF209Damage: a source that sends other bytes, maps or roots changes nothing.
func TestDF209Damage(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(209, 8))
	m := df150Bytes(rng, 1<<20)
	r, err := s.VolumeImport(bytes.NewReader(m), 1<<20, VolumeGeometry{})
	mustOK(t, err)
	l := &df209Lab{t: t, out: filepath.Join(t.TempDir(), "disk.raw"), src: func() volSource { return s.volAway().src(0, 0) }}
	a := df209Gen{r.Volume, 1, m}
	l.ok(a)
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	m2 := df150Bytes(rng, 1<<20)
	_, err = w.WriteAt(m2, 0)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	w.Close()
	src := l.src
	n := 0
	l.src = func() volSource { return &df209Fails{volSource: src(), after: 2, n: &n} }
	if _, err := l.run(df209Gen{r.Volume, 2, m2}); err == nil {
		t.Fatal("a failing source went unnoticed")
	}
	l.holds(a)
	l.src = src
	l.ok(df209Gen{r.Volume, 2, m2})
}

type df209Fails struct {
	volSource
	after int
	n     *int
}

func (f *df209Fails) fetch(ctx context.Context, want []chunkSum, emit func(int, []byte) error) error {
	if *f.n++; *f.n > f.after {
		return io.ErrUnexpectedEOF
	}
	return f.volSource.fetch(ctx, want, emit)
}

// TestDF209Collected: while a checkout reads, old generations are deleted and the store is collected and repacked. It has what it began with.
func TestDF209Collected(t *testing.T) {
	defer func() { diskTestHook = nil }()
	df209Stores(t, func(t *testing.T, s *Store, l *df209Lab) {
		rng := rand.New(rand.NewPCG(209, 9))
		var gens []df209Gen
		var vol string
		for i := range 4 {
			b := df150Bytes(rng, 3<<20)
			if i == 0 {
				r, err := s.VolumeImport(bytes.NewReader(b), 3<<20, VolumeGeometry{})
				mustOK(t, err)
				vol = r.Volume
			} else {
				w, err := s.VolumeOpenWriter(vol, 0)
				mustOK(t, err)
				_, err = w.WriteAt(b, 0)
				mustOK(t, err)
				_, err = w.Commit()
				mustOK(t, err)
				w.Close()
			}
			gens = append(gens, df209Gen{vol, uint64(i + 1), b})
		}
		l.ok(gens[0])
		once := false
		diskTestHook = func(p string) error {
			if p == "copied" && !once {
				once = true
				s.VolumeRetain(vol, 1) // passes over what is read: the base and the wanted one
				if left, _ := s.VolumeGenerations(vol); !slices.Contains(left, 1) || !slices.Contains(left, 2) {
					return fmt.Errorf("only %v are left", left)
				}
				_, err := s.maintainOnline(context.Background(), MaintOptions{})
				return err
			}
			return nil
		}
		res := l.ok(gens[1])
		if diskTestHook = nil; !once || res.How != "changes" {
			t.Fatalf("%v %+v", once, res)
		}
		if _, err := s.VolumeRetain(vol, 1); err != nil {
			t.Fatal(err)
		}
		if left, _ := s.VolumeGenerations(vol); len(left) != 1 {
			t.Fatalf("a finished checkout still holds generations: %v", left)
		}
	})
}

// df209Apply is a reader of RBD's format that shares no code with the engine.
func df209Apply(t *testing.T, diff, disk []byte) (from, to string, out []byte) {
	t.Helper()
	le := binary.LittleEndian
	p, ok := bytes.CutPrefix(diff, []byte("rbd diff v1\n"))
	if !ok {
		t.Fatal("header")
	}
	take := func(n int) []byte { b := p[:n]; p = p[n:]; return b }
	last := uint64(0)
	for {
		switch tag := take(1)[0]; tag {
		case 'f':
			from = string(take(int(le.Uint32(take(4)))))
		case 't':
			to = string(take(int(le.Uint32(take(4)))))
		case 's':
			n := int(le.Uint64(take(8)))
			out = append(disk[:min(n, len(disk)):min(n, len(disk))], make([]byte, max(0, n-len(disk)))...)
		case 'w', 'z':
			off, n := le.Uint64(take(8)), le.Uint64(take(8))
			if off < last {
				t.Fatal("records out of order")
			}
			if last = off + n; tag == 'z' {
				clear(out[off:last])
			} else {
				copy(out[off:last], take(int(n)))
			}
		case 'e':
			if len(p) > 0 {
				t.Fatal("bytes after the end")
			}
			return from, to, out
		default:
			t.Fatalf("record %q", tag)
		}
	}
}

// TestDF209Streams: differences in RBD's format, applied by an independent reader and imported as generations.
func TestDF209Streams(t *testing.T) {
	s := df163Open(t, t.TempDir())
	to := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(209, 10))
	gens := df209History(t, s, rng, 30)
	c := newDF149Lab(t, s).c
	export := func(a *df209Gen, b df209Gen, far, exact bool) []byte {
		v := s.volAway()
		if far {
			v = c.volAway()
		}
		out := filepath.Join(t.TempDir(), "x.diff")
		args := volArgs{gen: b.gen, out: out, exact: exact}
		if a != nil {
			args.from = fmt.Sprintf("%s@%d", a.vol, a.gen)
		}
		mustOK(t, v.run("export-diff", b.vol, args))
		x, err := os.ReadFile(out)
		mustOK(t, err)
		return x
	}
	at := gens[0]
	r, _, err := to.VolumeDiffImport(bytes.NewReader(export(nil, at, false, false)), "", 0, VolumeGeometry{})
	mustOK(t, err)
	vol := r.Volume
	for k := 0; k < 40; k++ {
		g := gens[rng.IntN(len(gens))]
		x := export(&at, g, k%3 == 0, k%2 == 0)
		from, name, b := df209Apply(t, x, bytes.Clone(at.b))
		if from != volDiffName(at.vol, at.gen) || name != volDiffName(g.vol, g.gen) || !bytes.Equal(b, g.b) {
			t.Fatalf("%s to %s does not give the generation", from, name)
		}
		r, res, err := to.VolumeDiffImport(bytes.NewReader(x), vol, 0, VolumeGeometry{})
		mustOK(t, err)
		if !bytes.Equal(df176Read(t, to, vol, r.Gen), g.b) || res.Size != int64(len(g.b)) {
			t.Fatal("imported otherwise")
		}
		if g.vol != at.vol || g.gen != at.gen { // the head is not the base any more
			if _, _, err := to.VolumeDiffImport(bytes.NewReader(x), vol, 0, VolumeGeometry{}); !errors.Is(err, errVolumeConflict) {
				t.Fatal(err)
			}
		}
		at = g
	}
	if _, _, err := to.VolumeDiffImport(bytes.NewReader(export(&gens[0], at, false, false)), "", 0, VolumeGeometry{}); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("a difference became a volume of its own: %v", err)
	}
	// A whole stream replaces what is there; a fork holds what it was forked from.
	r, _, err = to.VolumeDiffImport(bytes.NewReader(export(nil, gens[3], false, false)), vol, 0, VolumeGeometry{})
	mustOK(t, err)
	if !bytes.Equal(df176Read(t, to, vol, r.Gen), gens[3].b) {
		t.Fatal("a whole stream left something")
	}
	f, err := s.VolumeFork(gens[5].vol, gens[5].gen)
	mustOK(t, err)
	r, _, err = s.VolumeDiffImport(bytes.NewReader(export(&gens[5], gens[6], false, false)), f.Volume, 1, VolumeGeometry{})
	mustOK(t, err)
	if !bytes.Equal(df176Read(t, s, f.Volume, r.Gen), gens[6].b) {
		t.Fatal("onto a fork")
	}
}

// TestDF209StreamEnds: a stream that ends early or says something impossible publishes nothing. Version 2 is read as well.
func TestDF209StreamEnds(t *testing.T) {
	s := df163Open(t, t.TempDir())
	le := binary.LittleEndian
	name := func(tag byte, x string, v2 bool) (b []byte) {
		if b = []byte{tag}; v2 {
			b = le.AppendUint64(b, uint64(4+len(x)))
		}
		return append(le.AppendUint32(b, uint32(len(x))), x...)
	}
	size := func(n uint64, v2 bool) (b []byte) {
		if b = []byte{'s'}; v2 {
			b = le.AppendUint64(b, 8)
		}
		return le.AppendUint64(b, n)
	}
	data := func(tag byte, off, n uint64, x string, v2 bool) (b []byte) {
		if b = []byte{tag}; v2 {
			b = le.AppendUint64(b, uint64(16+len(x)))
		}
		return append(le.AppendUint64(le.AppendUint64(b, off), n), x...)
	}
	cat := func(x ...any) (b []byte) {
		for _, p := range x {
			switch p := p.(type) {
			case string:
				b = append(b, p...)
			case []byte:
				b = append(b, p...)
			}
		}
		return b
	}
	for _, v2 := range []bool{false, true} {
		magic := map[bool]string{false: "rbd diff v1\n", true: "rbd diff v2\n"}[v2]
		more := ""
		if v2 {
			more = string(cat("p", le.AppendUint64(nil, 1), "\x01")) // protection status, which nothing here has
		}
		first := cat(magic, name('t', "one", v2), more, size(10000, v2), data('w', 5000, 5, "hello", v2), data('z', 0, 100, "", v2), "e")
		r, _, err := s.VolumeDiffImport(bytes.NewReader(first), "", 0, VolumeGeometry{})
		mustOK(t, err)
		want := make([]byte, 10000)
		copy(want[5000:], "hello")
		if !bytes.Equal(df176Read(t, s, r.Volume, r.Gen), want) {
			t.Fatal("content")
		}
		head := func() uint64 { h, err := s.VolumeRootAt(r.Volume, 0); mustOK(t, err); return h.Gen }
		second := cat(magic, name('f', "one", v2), name('t', "two", v2), size(20000, v2), data('w', 5001, 3, "ELL", v2), data('w', 15000, 1, "x", v2), "e")
		at := head()
		for n := range second {
			if _, _, err := s.VolumeDiffImport(bytes.NewReader(second[:n]), r.Volume, 0, VolumeGeometry{}); !errors.Is(err, errVolumeDiff) {
				t.Fatalf("cut at %d of %d: %v", n, len(second), err)
			}
		}
		for i, bad := range [][]byte{
			cat(second, "e"),
			cat("rbd diff v3\n", second[12:]),
			cat(magic, name('t', "two", v2), data('w', 0, 1, "x", v2), "e"),
			cat(magic, size(0, v2), "e"),
			cat(magic, size(1<<62, v2), "e"),
			cat(magic, size(100, v2), data('w', 99, 2, "xy", v2), "e"),
			cat(magic, size(100, v2), data('z', 1<<63, 2, "", v2), "e"),
			cat(magic, size(100, v2), data('z', 0, 1<<63, "", v2), "e"),
			cat(magic, size(100, v2), data('w', 0, 1, "x", v2), name('t', "late", v2), "e"),
			cat(magic, size(100, v2), data('w', 0, 1, "x", v2), size(200, v2), "e"),
			cat(magic, name('t', strings.Repeat("n", 2000), v2), size(100, v2), "e"),
			cat(magic, name('t', "\xff", v2), size(100, v2), "e"),
			cat(magic, name('t', strings.Repeat("\x01", 1000), v2), size(100, v2), "e"),
		} {
			if _, _, err := s.VolumeDiffImport(bytes.NewReader(bad), r.Volume, 0, VolumeGeometry{}); !errors.Is(err, errVolumeDiff) {
				t.Fatalf("bad %d: %v", i, err)
			}
		}
		if !v2 {
			if _, _, err := s.VolumeDiffImport(bytes.NewReader(cat(magic, size(100, v2), "?")), r.Volume, 0, VolumeGeometry{}); !errors.Is(err, errVolumeDiff) {
				t.Fatal(err)
			}
		}
		if _, _, err := s.VolumeDiffImport(bytes.NewReader(second), r.Volume, at+1, VolumeGeometry{}); !errors.Is(err, errVolumeConflict) {
			t.Fatalf("-expect: %v", err)
		}
		if head() != at {
			t.Fatal("a refused stream made a generation")
		}
		_, _, err = s.VolumeDiffImport(bytes.NewReader(second), r.Volume, at, VolumeGeometry{})
		mustOK(t, err)
		want = append(want, make([]byte, 10000)...)
		copy(want[5001:], "ELL")
		want[15000] = 'x'
		if !bytes.Equal(df176Read(t, s, r.Volume, 0), want) {
			t.Fatal("content of the second")
		}
	}
	vols, err := s.Volumes()
	mustOK(t, err)
	if len(vols) != 2 {
		t.Fatalf("%d volumes", len(vols))
	}
}

func FuzzDF209Stream(f *testing.F) {
	s, err := OpenStore(f.TempDir())
	if err != nil {
		f.Fatal(err)
	}
	f.Add([]byte("rbd diff v1\nt\x01\x00\x00\x00as\x00\x10\x00\x00\x00\x00\x00\x00w\x01\x00\x00\x00\x00\x00\x00\x00\x02\x00\x00\x00\x00\x00\x00\x00xye"))
	f.Add([]byte("rbd diff v2\ns\x08\x00\x00\x00\x00\x00\x00\x00\x00\x10\x00\x00\x00\x00\x00\x00z\x10\x00\x00\x00\x00\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\x02\x00\x00\x00\x00\x00\x00\x00e"))
	f.Fuzz(func(t *testing.T, b []byte) {
		r, res, err := s.VolumeDiffImport(bytes.NewReader(b), "", 0, VolumeGeometry{})
		if err != nil {
			return
		}
		if r.Size != res.Size || r.Size <= 0 {
			t.Fatalf("%+v", res)
		}
		if err := s.VolumeDelete(r.Volume); err != nil {
			t.Fatal(err)
		}
	})
}

// TestDF209NBD asks for changed blocks as programs for incremental backups do, from a store and through a server.
func TestDF209NBD(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(209, 11))
	gens := df209History(t, s, rng, 30)
	c := newDF149Lab(t, s).c
	far, _, _ := df160Serve(t, nbdRemote{c}, false)
	near, _, _ := df160Serve(t, nbdStore{s}, true)
	open := func(sock string, g df209Gen, ctx ...string) (*df160Client, []df160Rep) {
		k := df160Dial(t, sock)
		k.want(1, 8, nil)
		k.structured = true
		name := fmt.Sprintf("%s@%d", g.vol, g.gen)
		got := k.want(1, 10, df160Meta(name, ctx...))
		k.export(k.want(1, 7, df160Go(name)))
		return k, got[:len(got)-1]
	}
	for i := range 24 {
		a, b := gens[rng.IntN(len(gens))], gens[rng.IntN(len(gens))]
		sock := near
		if i%4 == 0 {
			sock = far
		}
		ctx := fmt.Sprintf("qemu:dirty-bitmap:%s@%d", a.vol, a.gen)
		if a.vol == b.vol {
			ctx = fmt.Sprintf("qemu:dirty-bitmap:%d", a.gen)
		}
		k, got := open(sock, b, ctx)
		if len(got) != 1 || string(got[0].data[4:]) != ctx {
			t.Fatalf("%v", got)
		}
		named, _, err := s.VolumeChangesFrom(a.vol, a.gen, b.vol, b.gen, 0, 0, false)
		mustOK(t, err)
		// What a client makes of it: the old image with the dirty ranges read anew.
		disk := append(bytes.Clone(a.b[:min(len(a.b), len(b.b))]), make([]byte, max(0, len(b.b)-len(a.b)))...)
		size := uint64(len(b.b))
		for off := uint64(0); off < size; {
			n := uint32(min(size-off, 1+rng.Uint64N(1<<21)))
			flags := uint16(0)
			if i%3 == 0 {
				flags = 1 << 3 // one extent
			}
			r := k.ok(flags, df160Status, off, n, nil)
			if len(r.status) == 0 || flags != 0 && len(r.status) != 1 {
				t.Fatalf("%v", r.status)
			}
			for _, d := range r.status {
				if d[0] == 0 || off+uint64(d[0]) > size || d[1] > 1 {
					t.Fatalf("descriptor %v at %d", d, off)
				}
				if dirty := imgTouches(named, int64(off), int64(d[0])); dirty != (d[1] == 1) {
					t.Fatalf("[%d, +%d): %d, the store says %v", off, d[0], d[1], dirty)
				}
				if d[1] == 1 {
					copy(disk[off:], k.ok(0, df160Read, off, d[0], nil).data)
				}
				off += uint64(d[0])
			}
		}
		if !bytes.Equal(disk, b.b) {
			t.Fatalf("the incremental copy is wrong: %v", df209Differ(disk, b.b))
		}
		k.close()
	}

	// Both contexts at once, in one reply.
	g := gens[len(gens)-1]
	k, got := open(near, g, "base:allocation", "qemu:dirty-bitmap:1", "qemu:dirty-bitmap:1", "qemu:dirty-bitmap:999", "qemu:dirty-bitmap:x", "qemu:dirty-bitmap:"+newUUIDv7()+"@1")
	if len(got) != 2 {
		t.Fatalf("%d contexts", len(got))
	}
	ids := map[uint32]bool{}
	for _, r := range got {
		ids[df160BE.Uint32(r.data)] = true
	}
	if len(ids) != 2 || ids[0] {
		t.Fatalf("ids %v", ids)
	}
	if r := k.ok(0, df160Status, 0, 1<<20, nil); r.chunks != 2 {
		t.Fatalf("%d chunks for two contexts", r.chunks)
	}
	k.close()
	k, got = open(near, g, "qemu:dirty-bitmap:999")
	if len(got) != 0 {
		t.Fatal("a generation that there is not was offered")
	}
	k.refused(22, 0, df160Status, 0, 4096, nil)
	k.close()

	// What there is to ask for. A volume that is written has no such thing.
	k = df160Dial(t, near)
	k.want(1, 8, nil)
	var older int
	for _, x := range gens {
		if x.vol == g.vol && x.gen < g.gen {
			older++
		}
	}
	if n := len(k.want(1, 9, df160Meta(fmt.Sprintf("%s@%d", g.vol, g.gen), "qemu:"))) - 1; n < older {
		t.Fatalf("%d contexts for %d older generations", n, older)
	}
	if n := len(k.want(1, 9, df160Meta(g.vol, "qemu:"))); n != 1 {
		t.Fatal("changes of a volume in use were offered")
	}
	if n := len(k.want(1, 10, df160Meta(g.vol, "qemu:dirty-bitmap:1"))); n != 1 {
		t.Fatal("changes of a volume in use were chosen")
	}
	only, _, _ := df160Serve(t, nbdStore{s}, false, g.vol)
	var stranger string
	for _, x := range gens {
		if x.vol != g.vol {
			stranger = x.vol
		}
	}
	if _, got := open(only, g, "qemu:dirty-bitmap:"+stranger+"@1"); len(got) != 0 {
		t.Fatal("a volume that is not served was compared")
	}
}

// TestDF209Commands runs the commands of an offline store and of a server.
func TestDF209Commands(t *testing.T) {
	s := df163Open(t, t.TempDir())
	l := newDF149Lab(t, s)
	r, err := s.VolumeImport(strings.NewReader(strings.Repeat("x", 10000)), 10000, VolumeGeometry{})
	mustOK(t, err)
	for i, run := range []func(cmd, arg string, a volArgs) error{s.volumeCommand, l.c.command} {
		out := filepath.Join(t.TempDir(), "d")
		mustOK(t, run("checkout", r.Volume, volArgs{out: out}))
		mustOK(t, run("checkout", r.Volume, volArgs{out: out}))
		b, err := os.ReadFile(out)
		mustOK(t, err)
		if string(b) != strings.Repeat("x", 10000) {
			t.Fatal(i)
		}
		mustOK(t, run("changes", r.Volume, volArgs{from: "1", exact: true}))
		for _, bad := range []string{"", "0", "x", "1@1", "zz@1"} {
			if run("changes", r.Volume, volArgs{from: bad}) == nil {
				t.Fatalf("-from %q", bad)
			}
		}
		if run("checkout", r.Volume, volArgs{}) == nil || run("export-diff", r.Volume, volArgs{}) == nil {
			t.Fatal("no -out")
		}
	}
	diff := filepath.Join(t.TempDir(), "x")
	mustOK(t, l.c.command("export-diff", r.Volume, volArgs{out: diff}))
	mustOK(t, s.volumeCommand("import-diff", diff, volArgs{}))
	if l.c.command("import-diff", diff, volArgs{}) == nil {
		t.Fatal("import-diff through a server")
	}
	d, err := discoverZeroS3(l.c.cfg)
	mustOK(t, err)
	if d.Volumes == nil || !d.Volumes.ChangesOf {
		t.Fatalf("%+v", d.Volumes)
	}
}

// TestDF209Stamp: a write right after the receipt's look at the file gets another time.
func TestDF209Stamp(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	mustOK(t, os.WriteFile(p, []byte("a"), 0o600))
	f, err := os.OpenFile(p, os.O_RDWR, 0)
	mustOK(t, err)
	defer f.Close()
	for i := range 20 {
		a, err := diskSettled(p)
		mustOK(t, err)
		_, err = f.WriteAt([]byte{byte(i)}, 0)
		mustOK(t, err)
		fi, err := f.Stat()
		mustOK(t, err)
		b, err := diskStampOf(fi)
		mustOK(t, err)
		if *a == *b {
			t.Fatalf("a write at %v does not show", time.Now())
		}
	}
	rc := &diskReceipt{Format: 1, Volume: "v", Generation: 3, Commitment: hex.EncodeToString(make([]byte, 32)), Size: 4096, Edits: []diskEdit{{VolumeRange{0, 4097}, 0}}}
	mustOK(t, rc.write(p+".r"))
	if _, err := readDiskReceipt(p + ".r"); err == nil {
		t.Fatal("a range outside of the disk")
	}
}
