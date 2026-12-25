// Local healthy-set storage reference only; no peer protocol or production change.
package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type symbol624 struct {
	leaf   uint16
	digest [32]byte
}
type cell624 struct {
	count  int32
	leaf   uint16
	digest [32]byte
	check  uint64
}
type sketch624 []cell624

func symbolHash624(x symbol624) [32]byte {
	var data [35]byte
	data[0] = 0x6c
	binary.BigEndian.PutUint16(data[1:3], x.leaf)
	copy(data[3:], x.digest[:])
	return sha256.Sum256(data[:])
}
func add624(s sketch624, x symbol624, sign int32) {
	hash := symbolHash624(x)
	width := len(s) / 3
	check := binary.BigEndian.Uint64(hash[12:20])
	for i := 0; i < 3; i++ {
		at := i*width + int(binary.BigEndian.Uint32(hash[i*4:])%uint32(width))
		c := &s[at]
		c.count += sign
		c.leaf ^= x.leaf
		for j, v := range x.digest {
			c.digest[j] ^= v
		}
		c.check ^= check
	}
}
func pure624(c cell624) (symbol624, bool) {
	x := symbol624{c.leaf, c.digest}
	if c.count != 1 && c.count != -1 {
		return x, false
	}
	h := symbolHash624(x)
	return x, c.check == binary.BigEndian.Uint64(h[12:20])
}
func peel624(s sketch624) ([]uint16, bool) {
	var ids []uint16
	var q []int
	for i, c := range s {
		if _, ok := pure624(c); ok {
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		at := q[len(q)-1]
		q = q[:len(q)-1]
		x, ok := pure624(s[at])
		if !ok {
			continue
		}
		sign := s[at].count
		ids = append(ids, x.leaf)
		add624(s, x, -sign)
		h := symbolHash624(x)
		w := len(s) / 3
		for i := 0; i < 3; i++ {
			q = append(q, i*w+int(binary.BigEndian.Uint32(h[i*4:])%uint32(w)))
		}
	}
	for _, c := range s {
		if c != (cell624{}) {
			return nil, false
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids), true
}
func build624(t *projectionTree, width int, compact bool) sketch624 {
	s := make(sketch624, width*3)
	for i, d := range t.levels[namespaceProjectionDepth] {
		if d != [32]byte{} {
			if compact {
				clear(d[8:])
			}
			add624(s, symbol624{uint16(i), d}, 1)
		}
	}
	return s
}
func difference624(a, b sketch624) sketch624 {
	s := slices.Clone(a)
	for i, c := range b {
		s[i].count -= c.count
		s[i].leaf ^= c.leaf
		s[i].check ^= c.check
		for j, x := range c.digest {
			s[i].digest[j] ^= x
		}
	}
	return s
}
func nativeDiscover624(a, b *projectionTree, strict bool) ([]uint16, int64) {
	width := 4
	if strict {
		width = 32
	}
	if a.root() == b.root() {
		return nil, 0
	}
	ids := []int{0}
	var bytes int64
	for level := 1; level <= namespaceProjectionDepth; level++ {
		var next []int
		bytes += int64(len(ids) * 2 * namespaceProjectionWidth * width)
		for _, id := range ids {
			for i := 0; i < namespaceProjectionWidth; i++ {
				j := id*namespaceProjectionWidth + i
				x, y := a.levels[level][j], b.levels[level][j]
				if !slices.Equal(x[:width], y[:width]) {
					next = append(next, j)
				}
			}
		}
		ids = next
	}
	out := make([]uint16, len(ids))
	for i, j := range ids {
		out[i] = uint16(j)
	}
	return out, bytes
}
func source624(t *testing.T, version string) [][32]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_624_TS"), version+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	var out [][32]byte
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		p, e := io.ReadAll(r)
		if e != nil || int64(len(p)) != h.Size {
			t.Fatal("exact source", e)
		}
		id, e := projectionIdentity(syncIdentity{sha: sha256.Sum256(p), known: true, size: h.Size, contentType: "application/octet-stream"})
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, id)
	}
	return out
}
func TestBacklogLeafSketch624(t *testing.T) {
	hashes := source624(t, "4.3.2")
	other := source624(t, "4.3.3")
	boundary := sha256.Sum256([]byte("local-owned-projection-624"))
	for _, n := range []int{4096, 65536, 131072} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			rows := make([]projectionRow, n)
			for i := range rows {
				rows[i] = newProjectionRow(boundary, fmt.Sprintf("path/%08d", i), hashes[i%len(hashes)])
			}
			a, e := newProjectionTree(boundary, rows)
			if e != nil {
				t.Fatal(e)
			}
			for _, changes := range []int{1, 16, 128, 1024} {
				// Deterministic distinct key selection and a mix of content changes, removal and addition.
				rng := rand.New(rand.NewPCG(uint64(n), uint64(changes)))
				chosen := rng.Perm(n)[:changes]
				edited := slices.Clone(rows)
				for j, k := range chosen {
					key := rows[k].key
					if j%3 == 1 {
						key = fmt.Sprintf("new/%08d", k)
					}
					edited[k] = newProjectionRow(boundary, key, other[(j+1)%len(other)])
				}
				b, e := newProjectionTree(boundary, edited)
				if e != nil {
					t.Fatal(e)
				}
				var want []uint16
				for i, x := range a.levels[namespaceProjectionDepth] {
					if x != b.levels[namespaceProjectionDepth][i] {
						want = append(want, uint16(i))
					}
				}
				strict, strictBytes := nativeDiscover624(a, b, true)
				if !slices.Equal(strict, want) {
					t.Fatal("exact owner leaf traversal differs")
				}
				fast, fastBytes := nativeDiscover624(a, b, false)
				if !slices.Equal(fast, want) {
					t.Logf("native hint projection would need existing strict proof fallback")
				}
				for _, compact := range []bool{false, true} {
					cellBytes := 46
					if compact {
						cellBytes = 22
					}
					var bytesSent int64
					start := time.Now()
					passed := false
					for _, width := range []int{8, 32, 128, 512, 2048, 8192} {
						buildStart := time.Now()
						left, right := build624(a, width, compact), build624(b, width, compact)
						buildWall := time.Since(buildStart)
						bytesSent += int64(len(left)) * int64(cellBytes) * 2
						decStart := time.Now()
						got, ok := peel624(difference624(left, right))
						decodeWall := time.Since(decStart)
						if !ok {
							continue
						}
						if !slices.Equal(got, want) {
							t.Fatal("local exact oracle")
						}
						leaves := map[int][]projectionRow{}
						for _, id := range got {
							leaves[int(id)] = b.leaves[int(id)]
						}
						if a.fold(leaves, false) != b.root() {
							t.Fatal("independent original owner root proof")
						}
						t.Logf("compact=%t rows=%d changes=%d exact_changed_leaves=%d stock_hint_branch_bytes=%d stock_strict_branch_bytes=%d sketch_width=%d sketch_full_retry_bytes=%d final_sketch_pair_bytes=%d final_build_wall=%s decode_wall=%s end_to_end_local=%s", compact, n, changes, len(want), fastBytes, strictBytes, width, bytesSent, len(left)*cellBytes*2, buildWall, decodeWall, time.Since(start))
						passed = true
						break
					}
					if !passed {
						t.Logf("held fallback compact=%t rows=%d changes=%d changed_leaves=%d attempted_bytes=%d exact_native_bytes=%d", compact, n, changes, len(want), bytesSent, fastBytes)
					}
				}

			}
		})
	}
}
