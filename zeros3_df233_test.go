package main

// Repair in place and metadata of stores with a remote (DF233).

import (
	"bytes"
	"context"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// df233Modes runs f with repairs in place (the default) and, as before DF233, staged.
func df233Modes(t *testing.T, f func(t *testing.T, staged bool)) {
	t.Helper()
	for _, staged := range []bool{false, true} {
		name := "in place"
		if staged {
			name = "staged"
		}
		t.Run(name, func(t *testing.T) {
			if staged {
				old := protInPlaceMax
				protInPlaceMax = -1
				t.Cleanup(func() { protInPlaceMax = old })
			}
			f(t, staged)
		})
	}
}

// df233Geom is the geometry of the set that protects the pack at path.
func df233Geom(t *testing.T, l *df141Lab, pack string) protGeom {
	t.Helper()
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	p, err := openProtPlaces(l.dir, cfg, false)
	mustOK(t, err)
	defer p.close()
	sets, err := scanProtSets(p)
	mustOK(t, err)
	ps := sets[strings.TrimSuffix(filepath.Base(pack), packFileSuffix)]
	if len(ps) == 0 {
		t.Fatal("the pack has no set")
	}
	return protGeom{k: ps[0].k, m: ps[0].m, slice: ps[0].slice, size: allocatedSize(pack)}
}

// df233Slots are the bytes of the slices that hold the positions.
func df233Slots(g protGeom, pos []int64) int64 {
	seen := map[[2]int]bool{}
	var n int64
	for _, p := range pos {
		j := int(p / g.colLen())
		at := [2]int{j, int((p % g.colLen()) / g.slice)}
		if p >= g.size || seen[at] {
			continue
		}
		seen[at] = true
		lo, hi := g.span(j, at[1])
		n += hi - lo
	}
	return n
}

func df233Ino(t *testing.T, path string) uint64 {
	t.Helper()
	fi, err := os.Stat(path)
	mustOK(t, err)
	return fi.Sys().(*syscall.Stat_t).Ino
}

// TestDF233InPlace: a pack damaged in its header, index, footer, middle, in a burst over two columns, in scattered bytes,
// cut short or grown is repaired over its own inode, with exactly the slices that held the damage written, nothing
// staged, and the pack's bytes exact; a sound pack is not written; damage the set does not outweigh writes nothing at all;
// damage beyond the bound is staged as before; in domain mode the slices come from the data columns.
func TestDF233InPlace(t *testing.T) {
	for _, doms := range []int{0, 5} {
		k, m := 8, 2
		if doms > 0 {
			k = 3
		}
		l := newDF141Lab(t, doms, k, m)
		pack := l.packs(t)[0]
		id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
		orig := df141Read(t, pack)
		size := int64(len(orig))
		g := df233Geom(t, l, pack)
		ino := df233Ino(t, pack)
		repair := func() protRepairReport {
			var rep protRepairReport
			mustOK(t, protectRepairFiles(context.Background(), l.dir, map[string]bool{id: true}, true, &rep))
			return rep
		}
		flip := func(pos ...int64) []byte {
			b := bytes.Clone(orig)
			for _, p := range pos {
				b[p] ^= 0xa5
			}
			return b
		}
		run := func(lo, n int64) (pos []int64) {
			for i := range n {
				pos = append(pos, lo+i)
			}
			return pos
		}
		rng := rand.New(rand.NewPCG(233, uint64(doms)))
		scattered := []int64{}
		for range 6 {
			scattered = append(scattered, rng.Int64N(size))
		}
		cases := []struct {
			name string
			pos  []int64
			file []byte
		}{
			{"one byte", []int64{size / 2}, nil},
			{"header", run(0, 16), nil},
			{"footer and index", run(size-200, 200), nil},
			{"burst over two columns", run(2*g.colLen()+5, min(2*g.colLen()-g.slice, size-2*g.colLen()-5)), nil},
			{"scattered", scattered, nil},
			{"cut", run(size-30000, 30000), orig[:size-30000]},
			{"grown", nil, append(bytes.Clone(orig), make([]byte, 5000)...)},
		}
		if doms > 0 {
			cases = cases[:5] // the burst is one column less a slice per row in local mode only; domains take any m
		}
		for _, c := range cases {
			data := c.file
			if data == nil {
				data = flip(c.pos...)
			}
			mustOK(t, os.WriteFile(pack, data, 0o644))
			rep := repair()
			want := df233Slots(g, c.pos)
			if rep.RepairedPacks != 1 || rep.Staged != 0 || rep.InPlaceBytes != want || len(rep.Unrecoverable) != 0 {
				t.Fatalf("domains %d, %s: %+v, %d bytes to write", doms, c.name, rep, want)
			}
			if !bytes.Equal(df141Read(t, pack), orig) || df233Ino(t, pack) != ino {
				t.Fatalf("domains %d, %s: not the same file, exact", doms, c.name)
			}
			df157NoStaging(t, l.dir)
		}
		// Sound: nothing is written.
		fi, _ := os.Stat(pack)
		if rep := repair(); len(rep.DamagedPacks) != 0 || rep.InPlaceBytes != 0 {
			t.Fatalf("a sound pack: %+v", rep)
		}
		if fi2, _ := os.Stat(pack); !fi2.ModTime().Equal(fi.ModTime()) {
			t.Fatal("a sound pack was written")
		}
		// More damage in a row than the set outweighs (local: the pack is the data columns): nothing is written, not even
		// the slices that could be rebuilt.
		var row []int64
		for j := range m + 1 {
			row = append(row, int64(j)*g.colLen()+100)
		}
		row = append(row, size-50) // and one that alone would be repaired
		if hurt := flip(row...); doms == 0 {
			mustOK(t, os.WriteFile(pack, hurt, 0o644))
			if rep := repair(); rep.RepairedPacks != 0 || len(rep.Unrecoverable) != 1 || rep.InPlaceBytes != 0 {
				t.Fatalf("too much damage: %+v", rep)
			}
			if !bytes.Equal(df141Read(t, pack), hurt) {
				t.Fatal("too much damage: the pack was written")
			}
		}
		// Beyond the bound: staged, a new file.
		old := protInPlaceMax
		protInPlaceMax = g.slice
		mustOK(t, os.WriteFile(pack, flip(10, size-10), 0o644))
		rep := repair()
		protInPlaceMax = old
		if rep.RepairedPacks != 1 || rep.Staged != 1 || rep.InPlaceBytes != 0 || !bytes.Equal(df141Read(t, pack), orig) {
			t.Fatalf("beyond the bound: %+v", rep)
		}
		df157NoStaging(t, l.dir)
		l.exact(t)
	}
}
