package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const sec100Block = 4096
const sec100Sector = 512

type sec100Record struct {
	block int
	kind  byte
	id    [32]byte
}
type sec100Layout struct {
	records                   map[[32]byte][]byte
	refs                      []sec100Record
	recipe                    []byte
	patches, full, base, zero int
	logicalNew                int64
}

func sec100Patch(a, b []byte, kind byte) []byte {
	as, bs := sha256.Sum256(a), sha256.Sum256(b)
	out := append([]byte{'Z', 'S', 'P', kind}, as[:]...)
	out = append(out, bs[:]...)
	switch kind {
	case 1:
		var bits byte
		var literals []byte
		for i := 0; i < 8; i++ {
			lo := i * sec100Sector
			hi := lo + sec100Sector
			if !bytes.Equal(a[lo:hi], b[lo:hi]) {
				bits |= 1 << uint(i)
				literals = append(literals, b[lo:hi]...)
			}
		}
		out = append(out, bits)
		out = append(out, literals...)
	case 2:
		var runs [][2]int
		for at := 0; at < len(a); {
			if a[at] == b[at] {
				at++
				continue
			}
			lo := at
			for at < len(a) && a[at] != b[at] {
				at++
			}
			runs = append(runs, [2]int{lo, at})
		}
		out = binary.AppendUvarint(out, uint64(len(runs)))
		prior := 0
		for _, r := range runs {
			out = binary.AppendUvarint(out, uint64(r[0]-prior))
			out = binary.AppendUvarint(out, uint64(r[1]-r[0]))
			out = append(out, b[r[0]:r[1]]...)
			prior = r[1]
		}
	case 3:
		for i, v := range b {
			out = append(out, v^a[i])
		}
	}
	return out
}
func sec100Apply(a, p []byte) ([]byte, error) {
	if len(a) != sec100Block || len(p) < 68 || string(p[:3]) != "ZSP" {
		return nil, fmt.Errorf("shape")
	}
	base := sha256.Sum256(a)
	if !bytes.Equal(base[:], p[4:36]) {
		return nil, fmt.Errorf("base identity")
	}
	var target [32]byte
	copy(target[:], p[36:68])
	kind := p[3]
	p = p[68:]
	b := bytes.Clone(a)
	switch kind {
	case 1:
		if len(p) < 1 {
			return nil, fmt.Errorf("sector mask")
		}
		mask := p[0]
		p = p[1:]
		for i := 0; i < 8; i++ {
			if mask&(1<<uint(i)) != 0 {
				if len(p) < sec100Sector {
					return nil, fmt.Errorf("sector length")
				}
				copy(b[i*sec100Sector:], p[:sec100Sector])
				p = p[sec100Sector:]
			}
		}
	case 2:
		n, k := binary.Uvarint(p)
		if k <= 0 || n > sec100Block {
			return nil, fmt.Errorf("run count")
		}
		p = p[k:]
		prior := 0
		for range n {
			delta, k := binary.Uvarint(p)
			if k <= 0 || delta > sec100Block {
				return nil, fmt.Errorf("run offset")
			}
			p = p[k:]
			l, k := binary.Uvarint(p)
			if k <= 0 || l == 0 || l > sec100Block {
				return nil, fmt.Errorf("run length")
			}
			p = p[k:]
			lo := prior + int(delta)
			hi := lo + int(l)
			if hi > len(b) || int(l) > len(p) {
				return nil, fmt.Errorf("run bounds")
			}
			copy(b[lo:hi], p[:l])
			p = p[l:]
			prior = hi
		}
	case 3:
		if len(p) != len(b) {
			return nil, fmt.Errorf("xor dimensions")
		}
		for i, v := range p {
			b[i] ^= v
		}
		p = nil
	default:
		return nil, fmt.Errorf("kind")
	}
	if len(p) != 0 || sha256.Sum256(b) != target {
		return nil, fmt.Errorf("exact target identity")
	}
	return b, nil
}
func sec100LayoutBuild(t *testing.T, a, b []byte, base map[[32]byte][]byte, policy int) sec100Layout {
	t.Helper()
	m := sec100Layout{records: map[[32]byte][]byte{}}
	c := newBlockCompressor(true, 0)
	c.static = true
	for at := 0; at < len(a); at += sec100Block {
		x, y := a[at:at+sec100Block], b[at:at+sec100Block]
		if bytes.Equal(x, y) {
			continue
		}
		ref := sec100Record{block: at / sec100Block}
		target := sha256.Sum256(y)
		if allZero(y) {
			m.zero++
			ref.kind = 0
		} else if _, ok := base[target]; ok {
			m.base++
			ref.kind = 1
			ref.id = target
		} else {
			data := y
			ref.kind = 2
			q, _ := c.encode(y)
			best := len(q)
			variants := []byte{}
			if policy == 1 {
				variants = []byte{1}
			} else if policy == 2 {
				variants = []byte{1, 2, 3}
			}
			for _, kind := range variants {
				patch := sec100Patch(x, y, kind)
				out, e := sec100Apply(x, patch)
				if e != nil || !bytes.Equal(out, y) {
					t.Fatal("patch exactness", e)
				}
				z, _ := c.encode(patch)
				if len(z) < best {
					best = len(z)
					data = patch
					ref.kind = 3
				}
			}
			ref.id = sha256.Sum256(data)
			if _, ok := m.records[ref.id]; !ok {
				m.records[ref.id] = bytes.Clone(data)
				m.logicalNew += int64(len(data))
			}
			if ref.kind == 3 {
				m.patches++
			} else {
				m.full++
			}
		}
		m.refs = append(m.refs, ref)
	}
	// Full exact ordered update metadata, block coordinate delta and kind + digest.
	m.recipe = binary.AppendUvarint([]byte{'Z', 'S', 'U', 1}, uint64(len(m.refs)))
	prior := 0
	for _, r := range m.refs {
		m.recipe = binary.AppendUvarint(m.recipe, uint64(r.block-prior))
		m.recipe = append(m.recipe, r.kind)
		if r.kind != 0 {
			m.recipe = append(m.recipe, r.id[:]...)
		}
		prior = r.block
	}
	return m
}
func sec100Restore(t *testing.T, m sec100Layout, a, b []byte, base map[[32]byte][]byte, s *Store) {
	t.Helper()
	// Replay actual stored receipt, not the in-memory list of chosen operations.
	r := m.recipe[4:]
	n, k := binary.Uvarint(r)
	if k <= 0 {
		t.Fatal("update count")
	}
	r = r[k:]
	out := bytes.Clone(a)
	prior := 0
	var h packHandles
	defer h.close()
	for range n {
		v, k := binary.Uvarint(r)
		if k <= 0 {
			t.Fatal("block coordinate")
		}
		r = r[k:]
		block := prior + int(v)
		prior = block
		if block < 0 || block >= len(a)/sec100Block || len(r) < 1 {
			t.Fatal("block outside")
		}
		kind := r[0]
		r = r[1:]
		dst := out[block*sec100Block : (block+1)*sec100Block]
		if kind == 0 {
			clear(dst)
			continue
		}
		if len(r) < 32 {
			t.Fatal("update id")
		}
		var id [32]byte
		copy(id[:], r[:32])
		r = r[32:]
		var data []byte
		if kind == 1 {
			data = base[id]
		} else {
			var e error
			data, e = s.casReadH(id, nil, &h)
			if e != nil {
				t.Fatal(e)
			}
		}
		if sha256.Sum256(data) != id {
			t.Fatal("native verified record")
		}
		switch kind {
		case 1, 2:
			if len(data) != sec100Block {
				t.Fatal("whole block size")
			}
			copy(dst, data)
		case 3:
			exact, e := sec100Apply(a[block*sec100Block:(block+1)*sec100Block], data)
			if e != nil {
				t.Fatal(e)
			}
			copy(dst, exact)
		default:
			t.Fatal("update kind")
		}
	}
	if len(r) != 0 || !bytes.Equal(out, b) || sha256.Sum256(out) != sha256.Sum256(b) {
		t.Fatal("full volume exact identity")
	}
}
func TestBacklogSector100(t *testing.T) {
	root := os.Getenv("ZEROS3_EXT94_ROOT")
	for i := 1; i <= 3; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			prior := filepath.Join(root, "imageA.ext4")
			if i > 1 {
				prior = filepath.Join(root, "sector100", fmt.Sprintf("a%d.ext4", i-1))
			}
			current := filepath.Join(root, "sector100", fmt.Sprintf("a%d.ext4", i))
			a, b := ext94Read(t, prior), ext94Read(t, current)
			if len(a) != len(b) || len(a)%sec100Block != 0 {
				t.Fatal("image dimensions")
			}
			base := map[[32]byte][]byte{}
			var blocks, sectors, changed int
			var distribution [9]int
			for at := 0; at < len(a); at += sec100Block {
				x, y := a[at:at+sec100Block], b[at:at+sec100Block]
				base[sha256.Sum256(x)] = x
				if bytes.Equal(x, y) {
					continue
				}
				blocks++
				n := 0
				for j := 0; j < 8; j++ {
					if !bytes.Equal(x[j*512:(j+1)*512], y[j*512:(j+1)*512]) {
						n++
					}
				}
				for j, v := range x {
					if y[j] != v {
						changed++
					}
				}
				sectors += n
				distribution[n]++
			}
			t.Logf("transition=%d bytes=%d changed_blocks=%d changed_sectors=%d changed_bytes=%d sector_hist=%v exact_base=%x exact_target=%x", i, len(a), blocks, sectors, changed, distribution, sha256.Sum256(a), sha256.Sum256(b))
			for _, policy := range []int{0, 1, 2} {
				t.Run(fmt.Sprint(policy), func(t *testing.T) {
					m := sec100LayoutBuild(t, a, b, base, policy)
					s, physical, count, _ := ext94Pack(t, m.records, nil)
					defer s.Close()
					sec100Restore(t, m, a, b, base, s)
					t.Logf("transition=%d policy=%d patch=%d full=%d base_reuse=%d zero=%d unique_new=%d logical_new=%d physical_pack=%d recipe=%d total=%d", i, policy, m.patches, m.full, m.base, m.zero, count, m.logicalNew, physical, len(m.recipe), physical+int64(len(m.recipe)))
				})
			}
		})
	}
}
