package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogRecode952(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_952_ROOT")
	for _, f := range []struct {
		family, first, second string
		offset                int
	}{
		{"ELF", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.1.0.elf", 0},
		{"DEX", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-25.dex", 0},
		{"Go", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", 0},
		{"CLDR", "ingest84/corpus/real-cldr-crd-concat", "ingest84/corpus/real-cldr-crd-concat", 16 << 20},
		{"opaque", "dex111-corpus/loop-20300.apk", "dex111-corpus/loop-20301.apk", 0},
		{"LAZ", "rows122/data/pdal-autzen-real.laz", "rows122/data/pdal-autzen-real.laz", 8 << 20},
	} {
		t.Run(f.family, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			expected := map[[32]byte][]byte{}
			var source [2][]compactCandidate
			var sizes [2]int64
			srcCodec := map[byte]int{}
			for i, p := range []string{f.first, f.second} {
				file, e := os.Open(filepath.Join(w, p))
				if e != nil {
					t.Fatal(e)
				}
				off := 0
				if i == 1 {
					off = f.offset
				}
				_, e = file.Seek(int64(off), io.SeekStart)
				if e != nil {
					t.Fatal(e)
				}
				raw, e := io.ReadAll(io.LimitReader(file, 2<<20))
				file.Close()
				if e != nil || len(raw) < 1<<20 {
					t.Fatal("fixture", len(raw), e)
				}
				ch := newCDCChunker(bytes.NewReader(raw))
				for {
					b, e := ch.nextView()
					if e == io.EOF {
						break
					}
					if e != nil {
						t.Fatal(e)
					}
					id := sha256.Sum256(b)
					if expected[id] != nil {
						continue
					}
					expected[id] = bytes.Clone(b)
					source[i] = append(source[i], compactCandidate{sum: id, size: int64(len(b))})
				}
				ch.release()
				if len(source[i]) < 4 {
					t.Fatal("insufficient independent native records", i, len(source[i]))
				}
				slices.SortFunc(source[i], func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
				path, es, e := s.stagePack(tierHot, source[i], func(id [32]byte) ([]byte, error) { return expected[id], nil }, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
				if e != nil {
					t.Fatal(e)
				}
				pi, e := s.publishPack(tierHot, path, es)
				if e != nil {
					t.Fatal(e)
				}
				if !joinable(pi.path, map[[32]byte]bool{}) {
					t.Skipf("source is not eligible for DF168 native trim: %s source %d", f.family, i)
				}
				sizes[i] = pi.size
				for _, x := range es {
					srcCodec[x.codec]++
				}
			}
			t.Logf("sources952 family=%s first=%d second=%d records=%d/%d codecs=%v", f.family, sizes[0], sizes[1], len(source[0]), len(source[1]), srcCodec)
			st := s.packSnap()
			full := map[string]bool{}
			for id := range expected {
				full[fmt.Sprintf("%x", id)] = true
			}
			us := s.maintPackUsages(st, liveSetFromMap(full))
			if len(us) != 2 {
				t.Fatal("expected two native packs", len(us))
			}
			facts := map[int32]*packFact{}
			for _, u := range us {
				segs, e := st.sketch(u, 1, 0)
				if e != nil {
					t.Fatal(e)
				}
				facts[u.idx] = &packFact{known: true, tried: u.CompressedRecs == 0, segs: segs, content: uint64(u.LogicalBytes)}
			}

			for _, live := range []int{25, 50, 75} {
				var retained [2][]compactCandidate
				var logical int64
				want := map[[32]byte]bool{}
				for i, batch := range source {
					for j, c := range batch {
						if (j*37+i*13)%100 < live {
							retained[i] = append(retained[i], c)
							logical += c.size
							want[c.sum] = true
						}
					}
					if len(retained[i]) == 0 {
						t.Fatal("empty retained source")
					}
				}
				refs := map[string]bool{}
				for id := range want {
					refs[fmt.Sprintf("%x", id)] = true
				}
				l := liveSetFromMap(refs)
				us := s.maintPackUsages(st, l)
				var cs []*realizeCand
				var trimBytes int64
				var recorded int
				start := time.Now()
				for _, u := range us {
					if u.LiveRecords == 0 {
						t.Fatal("empty live pack")
					}
					c := &realizeCand{u: u, f: facts[u.idx], joint: u.tier == tierHot && u.LiveLogicalBytes <= 4<<20>>btoi(u.CompressedRecs > 0)}
					c.dead = staleReference(u, c.f)
					// Source eligibility was verified using joinable on the published fixture packs. This is a pricing reference, not maintRealize execution.
					c.trim = float64(deadRecords(u))
					c.price(st, l)
					c.cost = map[uint64]float64{}
					for _, seg := range c.segs {
						c.cost[seg.h] += float64(seg.cost)
					}
					cs = append(cs, c)
					trimBytes += c.size()
					recorded += u.LiveRecords
				}
				if recorded != len(want) {
					t.Fatal("actual native usage membership", recorded, len(want))
				}
				var shared float64
				for k, v := range cs[0].cost {
					shared += min(v, cs[1].cost[k])
				}
				own := cs[0].own + cs[1].own
				group := similarPacks(cs, 8<<20)
				var immediate, low bool
				if len(group) == 2 {
					costs, dead, size, fix := make([]map[uint64]float64, 2), make([]int64, 2), make([]int64, 2), make([]bool, 2)
					lim := repeatLimits{packs: 2, room: 8 << 20, bytes: 1 << 30, content: make([]int64, 2)}
					for i, c := range group {
						costs[i], dead[i], size[i], lim.content[i] = c.cost, int64(c.dead), c.size(), c.u.LiveLogicalBytes
					}
					a, _ := repeatGroup(costs, dead, size, fix, &lim)
					immediate = a[0] && a[1]
					b, _ := repeatGroupAt(costs, dead, size, fix, &lim, realizeMin, realizeMin)
					low = b[0] && b[1]
				}
				t.Logf("recode952 family=%s live=%d records=%d logical=%d source=%d native_trim_est=%d segs=%d/%d own=%.2f shared=%.2f predicted=%.2f group=%d immediate=%t renteligible=%t price=%.0f elapsed=%s", f.family, live, recorded, logical, sizes[0]+sizes[1], trimBytes, len(cs[0].segs), len(cs[1].segs), own, shared, own+shared, len(group), immediate, low, realizeDays*float64(trimBytes), time.Since(start))

			}
		})
	}
}
