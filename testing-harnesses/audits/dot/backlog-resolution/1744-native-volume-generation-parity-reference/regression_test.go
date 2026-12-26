package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"testing"
)

const block1744 = 4096
const width1744 = 8

type bind1744 struct {
	sum       [32]byte
	off, clen uint32
}
type pair1744 struct{ p, q [block1744]byte }

func mul1744(a, b byte) byte {
	var out byte
	for b != 0 {
		if b&1 != 0 {
			out ^= a
		}
		hi := a & 128
		a <<= 1
		if hi != 0 {
			a ^= 0x1d
		}
		b >>= 1
	}
	return out
}
func inv1744(a byte) byte {
	for i := 1; i < 256; i++ {
		if mul1744(a, byte(i)) == 1 {
			return byte(i)
		}
	}
	return 0
}
func binding1744(r *VolumeReader) (map[uint64]bind1744, error) {
	rows, e := r.view.rows(0, r.root.geo.blocks(r.root.Size))
	if e != nil {
		return nil, e
	}
	out := map[uint64]bind1744{}
	for _, x := range rows {
		if x.kind != volData {
			continue
		}
		for b := x.start; b < x.end(); b++ {
			out[b] = bind1744{x.sum, x.off + uint32((b-x.start)<<x.log), x.clen}
		}
	}
	return out, nil
}
func readBlock1744(r *VolumeReader, b uint64, known map[uint64]bind1744, reads *int64) ([block1744]byte, error) {
	var out [block1744]byte
	if _, ok := known[b]; !ok {
		return out, nil
	}
	n, e := r.ReadAt(out[:], int64(b)*block1744)
	*reads += int64(n)
	if n != len(out) || e != nil && e != io.EOF {
		return out, fmt.Errorf("native block %d %v", b, e)
	}
	return out, nil
}
func fold1744(out *pair1744, i int, b [block1744]byte) {
	c := byte(i + 1)
	for j, v := range b {
		out.p[j] ^= v
		out.q[j] ^= mul1744(c, v)
	}
}
func fullStripe1744(r *VolumeReader, stripe uint64, known map[uint64]bind1744, reads *int64) (pair1744, error) {
	var p pair1744
	for i := range width1744 {
		b, e := readBlock1744(r, stripe*width1744+uint64(i), known, reads)
		if e != nil {
			return p, e
		}
		fold1744(&p, i, b)
	}
	return p, nil
}
func TestBacklogNativeVolumeGenerationParity1744(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	source, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	elf, e := os.ReadFile(os.Getenv("ZEROS3_1744_ELF"))
	ok(e)
	for _, fixture := range []struct {
		name string
		body []byte
	}{{"source", source}, {"elf", elf}} {
		family, src := fixture.name, fixture.body
		h, e := s.VolumeCreate(32<<20, VolumeGeometry{Block: 4096, Fanout: 64})
		ok(e)
		w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
		ok(e)
		for i := range 128 {
			at := int64(i*192) << 10
			off := (i % 96) * 65536
			_, e = w.WriteAt(src[off:off+65536], at)
			ok(e)
		}
		h, e = w.Commit()
		ok(e)
		ok(w.Close())
		var prev *VolumeReader
		var oldBind map[uint64]bind1744
		oldParity := map[uint64]pair1744{}
		allParity := map[[32]byte]bool{}
		var noDedup, unique int64
		for gen, mode := range []string{"base", "scattered", "clustered", "dense", "zero", "repeat"} {
			if gen > 0 {
				w, e = s.VolumeOpenWriter(h.Volume, h.Gen)
				ok(e)
				for i := range map[string]int{"scattered": 64, "clustered": 64, "dense": 512, "zero": 64, "repeat": 64}[mode] {
					b := uint64(i * 13)
					switch mode {
					case "scattered", "repeat":
						b = uint64(i*117 + 3)
					case "clustered":
						b = 512 + uint64(i)
					case "dense":
						b = 2048 + uint64(i)
					case "zero":
						b = 512 + uint64(i)
					}
					off := int((b+112)%1024) * 4096
					data := src[off : off+4096]
					if mode == "zero" {
						data = make([]byte, 4096)
					}
					_, e = w.WriteAt(data, int64(b)*block1744)
					ok(e)
				}
				h, e = w.Commit()
				ok(e)
				ok(w.Close())
			}
			r, e := s.VolumeOpenReader(h.Volume, h.Gen)
			ok(e)
			cur, e := binding1744(r)
			ok(e)
			active := map[uint64]bool{}
			for b := range cur {
				active[b/width1744] = true
			}
			changes := map[uint64][]uint64{}
			union := map[uint64]bool{}
			for b := range oldBind {
				union[b] = true
			}
			for b := range cur {
				union[b] = true
			}
			for b := range union {
				a, ao := oldBind[b]
				c, co := cur[b]
				if ao != co || a != c {
					changes[b/width1744] = append(changes[b/width1744], b)
				}
			}
			full := map[uint64]pair1744{}
			var fullReads, deltaReads, parityReads, newWrites int64
			for stripe := range active {
				p, e := fullStripe1744(r, stripe, cur, &fullReads)
				ok(e)
				full[stripe] = p
			}
			next := maps.Clone(oldParity)
			for stripe, bs := range changes {
				if !active[stripe] {
					delete(next, stripe)
					continue
				}
				p, had := oldParity[stripe]
				var cost int
				for _, b := range bs {
					if _, ok := oldBind[b]; ok {
						cost++
					}
					if _, ok := cur[b]; ok {
						cost++
					}
				}
				fullCost := 0
				for i := range width1744 {
					if _, ok := cur[stripe*width1744+uint64(i)]; ok {
						fullCost++
					}
				}
				if had {
					cost += 2
				}
				if prev == nil || cost >= fullCost {
					p, e = fullStripe1744(r, stripe, cur, &deltaReads)
					ok(e)
				} else {
					if had {
						parityReads += 2 * block1744
					}
					for _, b := range bs {
						a, e := readBlock1744(prev, b, oldBind, &deltaReads)
						ok(e)
						z, e := readBlock1744(r, b, cur, &deltaReads)
						ok(e)
						for j := range a {
							a[j] ^= z[j]
						}
						fold1744(&p, int(b%width1744), a)
					}
				}
				if prior, ok := oldParity[stripe]; !ok || prior != p {
					newWrites += 2 * block1744
				}
				next[stripe] = p
			}
			if !maps.Equal(next, full) {
				t.Fatal("parity mismatch", family, mode)
			}
			// Account across retained generations by content, with all-zero parity
			// represented implicitly. Reconstruct two omitted logical data blocks
			// from actual remaining native blocks and exact P/Q.
			for _, p := range full {
				for _, z := range [][block1744]byte{p.p, p.q} {
					if z == ([block1744]byte{}) {
						continue
					}
					noDedup += block1744
					sum := sha256.Sum256(z[:])
					if !allParity[sum] {
						unique += block1744
						allParity[sum] = true
					}
				}
			}
			keys := slices.Sorted(maps.Keys(active))
			checks := 0
			for _, stripe := range keys[:min(len(keys), 30)] {
				a, b := 0, 3
				residual := full[stripe]
				var tmp int64
				for i := range width1744 {
					if i == a || i == b {
						continue
					}
					x, e := readBlock1744(r, stripe*width1744+uint64(i), cur, &tmp)
					ok(e)
					fold1744(&residual, i, x)
				}
				var x, y [block1744]byte
				ia, ib := byte(a+1), byte(b+1)
				den := inv1744(ia ^ ib)
				for j, v := range residual.p {
					x[j] = mul1744(residual.q[j]^mul1744(ib, v), den)
					y[j] = x[j] ^ v
				}
				aa, e := readBlock1744(r, stripe*width1744+uint64(a), cur, &tmp)
				ok(e)
				bb, e := readBlock1744(r, stripe*width1744+uint64(b), cur, &tmp)
				ok(e)
				if aa != x || bb != y || sha256.Sum256(aa[:]) != sha256.Sum256(x[:]) {
					t.Fatal("actual dual reconstruction")
				}
				var nativeA, nativeB [block1744]byte
				n, err := r.ReadAt(nativeA[:], int64(stripe*width1744+uint64(a))*block1744)
				if n != block1744 || err != nil && err != io.EOF || nativeA != x {
					t.Fatal("native A exact")
				}
				n, err = r.ReadAt(nativeB[:], int64(stripe*width1744+uint64(b))*block1744)
				if n != block1744 || err != nil && err != io.EOF || nativeB != y {
					t.Fatal("native B exact")
				}

				checks++
			}
			t.Logf("volumeparity1744 family=%s mode=%s active_stripes=%d changed_stripes=%d full_data_read=%d selective_data_read=%d previous_parity_read=%d new_parity_write=%d history_no_dedup=%d history_unique=%d recovered=%d", family, mode, len(active), len(changes), fullReads, deltaReads, parityReads, newWrites, noDedup, unique, checks)
			if prev != nil {
				ok(prev.Close())
			}
			prev, oldBind, oldParity = r, cur, next
		}
		ok(prev.Close())
		if unique > noDedup {
			t.Fatal("accounting")
		}
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
