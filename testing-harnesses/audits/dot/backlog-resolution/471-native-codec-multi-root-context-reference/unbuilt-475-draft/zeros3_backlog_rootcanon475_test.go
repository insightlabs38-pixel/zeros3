package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Test-only first-seen logical CAS with bounded reference depth. The same
// logical digest always resolves to its first stored representation; later
// roots can refer to a shared dependency outside their own logical order.
// A depth overflow uses the existing independent coding arm instead.
func root475Canonical(t *testing.T, images [][]byte, group int, anchor bool) ([]root469Record, []root471Root, []byte, time.Duration, int, int) {
	t.Helper()
	at := time.Now()
	index := map[[32]byte]int{}
	var unique []root469Record
	var depths []int
	var roots []root471Root
	fallback, maxDepth := 0, 0
	reset := newLZRCEncoder()
	for _, b := range images {
		blocks := root469Chunks(t, b)
		rr, _, _ := root469Encode(blocks, group, anchor)
		ids := make([]int, len(rr))
		for i, r := range rr {
			if id, ok := index[r.sum]; ok {
				ids[i] = id
				continue
			}
			depth := 0
			if r.dep >= 0 {
				r.dep = ids[r.dep]
				depth = depths[r.dep] + 1
				if depth >= group {
					fallback++
					reset.setDict(nil, nil)
					packed, ok := reset.encodeBlock(nil, blocks[i], len(blocks[i])-1)
					if !ok {
						packed = blocks[i]
					}
					r.payload = bytes.Clone(packed)
					r.raw = !ok
					r.dep = -1
					depth = 0
				}
			}
			id := len(unique)
			index[r.sum] = id
			ids[i] = id
			unique = append(unique, r)
			depths = append(depths, depth)
			maxDepth = max(maxDepth, depth)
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
	return unique, roots, wire.Bytes(), time.Since(at), fallback, maxDepth
}
func root475RootClosure(rr []root469Record, r root471Root) (logical, extra int) {
	direct := map[int]bool{}
	all := map[int]bool{}
	for _, i := range r.ids {
		direct[i] = true
		for j := i; j >= 0 && !all[j]; j = rr[j].dep {
			all[j] = true
		}
	}
	return len(direct), len(all) - len(direct)
}
func TestBacklogRootCanon475(t *testing.T) {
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
			for _, m := range []struct {
				group  int
				anchor bool
			}{{1, false}, {2, false}, {4, false}, {8, false}, {4, true}, {8, true}} {
				rr, roots, wire, elapsed, fallback, depth := root475Canonical(t, images, m.group, m.anchor)
				if depth >= m.group {
					t.Fatal("bounded depth")
				}
				var direct, extra int
				for _, r := range roots {
					a, b := root475RootClosure(rr, r)
					direct += a
					extra += b
				}
				t.Logf("group=%d anchor=%t wire=%d unique_records=%d bounded_depth_fallback=%d max_depth=%d root_direct_sum=%d extra_dependency_sum=%d encode=%s wire_sha=%x", m.group, m.anchor, len(wire), len(rr), fallback, depth, direct, extra, elapsed, sha256.Sum256(wire))
				decoded, dr, e := root471Parse(wire, len(rr), len(roots))
				if e != nil {
					t.Fatal(e)
				}
				root471Verify(t, decoded, dr, images)
			}
		})
	}
}
