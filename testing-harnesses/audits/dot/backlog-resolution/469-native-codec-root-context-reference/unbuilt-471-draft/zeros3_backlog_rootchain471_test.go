package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type root471Root struct {
	size int
	sum  [32]byte
	ids  []int
}
type root471Key struct {
	sum, encoded [32]byte
	dep          int
	raw          bool
}

func root471Multi(t *testing.T, images [][]byte, group int, anchor bool) ([]root469Record, []root471Root, []byte, time.Duration) {
	t.Helper()
	at := time.Now()
	index := make(map[root471Key]int)
	var unique []root469Record
	var roots []root471Root
	for _, b := range images {
		blocks := root469Chunks(t, b)
		rr, _, _ := root469Encode(blocks, group, anchor)
		ids := make([]int, len(rr))
		for i, r := range rr {
			if r.dep >= 0 {
				r.dep = ids[r.dep]
			}
			key := root471Key{r.sum, sha256.Sum256(r.payload), r.dep, r.raw}
			if j, ok := index[key]; ok {
				old := unique[j]
				if old.logical != r.logical || !bytes.Equal(old.payload, r.payload) {
					t.Fatal("reference dedup equality")
				}
				ids[i] = j
			} else {
				ids[i] = len(unique)
				index[key] = ids[i]
				unique = append(unique, r)
			}
		}
		roots = append(roots, root471Root{len(b), sha256.Sum256(b), ids})
	}
	inner := root469Wire(unique)
	var wire bytes.Buffer
	wire.WriteString("R471ref1")
	binary.Write(&wire, binary.LittleEndian, uint64(len(inner)))
	binary.Write(&wire, binary.LittleEndian, uint32(len(roots)))
	wire.Write(inner)
	for _, r := range roots {
		binary.Write(&wire, binary.LittleEndian, uint64(r.size))
		wire.Write(r.sum[:])
		binary.Write(&wire, binary.LittleEndian, uint32(len(r.ids)))
		for _, id := range r.ids {
			binary.Write(&wire, binary.LittleEndian, uint32(id))
		}
	}
	return unique, roots, wire.Bytes(), time.Since(at)
}
func root471Parse(wire []byte, expectedRecords, expectedRoots int) ([]root469Record, []root471Root, error) {
	if len(wire) < 20 || string(wire[:8]) != "R471ref1" || binary.LittleEndian.Uint32(wire[16:20]) != uint32(expectedRoots) {
		return nil, nil, fmt.Errorf("reference root header")
	}
	n := binary.LittleEndian.Uint64(wire[8:16])
	if n > uint64(len(wire)-20) {
		return nil, nil, fmt.Errorf("reference inner length")
	}
	rr, e := root469Parse(wire[20:20+int(n)], expectedRecords)
	if e != nil {
		return nil, nil, e
	}
	p := wire[20+int(n):]
	var roots []root471Root
	for range expectedRoots {
		if len(p) < 44 {
			return nil, nil, fmt.Errorf("reference root")
		}
		size := binary.LittleEndian.Uint64(p)
		num := binary.LittleEndian.Uint32(p[40:44])
		if size > uint64(^uint(0)>>1) || num > uint32((len(p)-44)/4) {
			return nil, nil, fmt.Errorf("reference root shape")
		}
		r := root471Root{size: int(size), ids: make([]int, num)}
		copy(r.sum[:], p[8:40])
		p = p[44:]
		var total int
		for i := range r.ids {
			id := binary.LittleEndian.Uint32(p)
			p = p[4:]
			if uint64(id) >= uint64(len(rr)) || rr[id].logical > r.size-total {
				return nil, nil, fmt.Errorf("reference root extent")
			}
			total += rr[id].logical
			r.ids[i] = int(id)
		}
		if total != r.size {
			return nil, nil, fmt.Errorf("reference root size")
		}
		roots = append(roots, r)
	}
	if len(p) != 0 {
		return nil, nil, fmt.Errorf("reference trailing root data")
	}
	return rr, roots, nil
}
func root471Verify(t *testing.T, rr []root469Record, roots []root471Root, images [][]byte) {
	t.Helper()
	rng := rand.New(rand.NewSource(471))
	for g, r := range roots {
		c := map[int][]byte{}
		var reads int
		var stored int64
		var full bytes.Buffer
		offsets := []int{0}
		for _, id := range r.ids {
			x, e := root469Read(rr, id, c, &reads, &stored)
			if e != nil {
				t.Fatal(e)
			}
			full.Write(x)
			offsets = append(offsets, full.Len())
		}
		if full.Len() != r.size || sha256.Sum256(full.Bytes()) != r.sum || !bytes.Equal(full.Bytes(), images[g]) {
			t.Fatal("exact root", g)
		}
		for _, sz := range []int{4096, 65536} {
			var allRecords, maxRecords int
			var allStored int64
			at := time.Now()
			for j := 0; j < 64; j++ {
				off := rng.Intn(max(1, r.size-sz+1))
				n := min(sz, r.size-off)
				q := 0
				for offsets[q+1] <= off {
					q++
				}
				var out bytes.Buffer
				var rec int
				var stored int64
				c := map[int][]byte{}
				pos := off
				for out.Len() < n {
					x, e := root469Read(rr, r.ids[q], c, &rec, &stored)
					if e != nil {
						t.Fatal(e)
					}
					start := pos - offsets[q]
					take := min(n-out.Len(), len(x)-start)
					out.Write(x[start : start+take])
					pos += take
					q++
				}
				if !bytes.Equal(out.Bytes(), images[g][off:off+n]) {
					t.Fatal("exact range", g)
				}
				allRecords += rec
				maxRecords = max(maxRecords, rec)
				allStored += stored
			}
			t.Logf("root=%d range_size=%d queries=64 records=%d max_records=%d stored=%d wall=%s", g, sz, allRecords, maxRecords, allStored, time.Since(at))
		}
	}
}
func root471Native(t *testing.T, images [][]byte) (int64, int, int64, time.Duration) {
	t.Helper()
	old := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = old }()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var batch []compactCandidate
	data := map[[32]byte][]byte{}
	var rootRefs [][][32]byte
	for _, b := range images {
		c := newCDCChunker(bytes.NewReader(b))
		var refs [][32]byte
		for {
			v, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				c.release()
				t.Fatal(e)
			}
			k := sha256.Sum256(v)
			refs = append(refs, k)
			if x, ok := data[k]; ok {
				if !bytes.Equal(x, v) {
					t.Fatal("native CDC duplicate")
				}
			} else {
				data[k] = bytes.Clone(v)
				batch = append(batch, compactCandidate{sum: k, size: int64(len(v))})
			}
		}
		c.release()
		rootRefs = append(rootRefs, refs)
	}
	read := func(k [32]byte) ([]byte, error) {
		b, ok := data[k]
		if !ok {
			return nil, fmt.Errorf("source")
		}
		return b, nil
	}
	at := time.Now()
	p, _, e := s.stagePack(tierCold, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
	wall := time.Since(at)
	if e != nil || p == "" {
		t.Fatal(e, p)
	}
	seen := map[[32]byte]bool{}
	var dict int64
	info, _, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
		if b, ok := data[r.sha]; ok {
			if !bytes.Equal(b, logical) {
				return false
			}
			seen[r.sha] = true
		}
		if r.codec == packCodecNativeDict {
			dict += int64(len(stored))
		}
		return true
	})
	if e != nil || len(seen) != len(data) {
		t.Fatal("native complete pack", e, len(seen), len(data))
	}
	for g, refs := range rootRefs {
		h := sha256.New()
		var n int
		for _, id := range refs {
			h.Write(data[id])
			n += len(data[id])
		}
		expect := sha256.Sum256(images[g])
		if n != len(images[g]) || !bytes.Equal(h.Sum(nil), expect[:]) {
			t.Fatal("native root membership")
		}
	}
	return int64(info.size), len(data), dict, wall
}
func TestBacklogRootChain471Multi(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX", []string{"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			var images [][]byte
			for _, path := range f.paths {
				b, e := os.ReadFile(filepath.Join(root, path))
				if e != nil {
					t.Fatal(e)
				}
				images = append(images, b)
				t.Logf("fixture=%s size=%d sha=%x", path, len(b), sha256.Sum256(b))
			}
			native, n, dict, w := root471Native(t, images)
			t.Logf("native_complete_pack_bytes=%d native_unique_cdc_chunks=%d stored_dict_payload=%d wall=%s (root manifests excluded)", native, n, dict, w)
			for _, m := range []struct {
				group  int
				anchor bool
			}{{1, false}, {2, false}, {4, false}, {8, false}, {4, true}, {8, true}} {
				rr, roots, wire, elapsed := root471Multi(t, images, m.group, m.anchor)
				var rootRefs int
				for _, r := range roots {
					rootRefs += len(r.ids)
				}
				t.Logf("group=%d anchor=%t wire=%d unique_records=%d root_refs=%d encode=%s wire_sha=%x", m.group, m.anchor, len(wire), len(rr), rootRefs, elapsed, sha256.Sum256(wire))
				decoded, dr, e := root471Parse(wire, len(rr), len(roots))
				if e != nil {
					t.Fatal(e)
				}
				root471Verify(t, decoded, dr, images)
			}
		})
	}
}
