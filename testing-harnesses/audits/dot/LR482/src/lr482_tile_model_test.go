package main

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

type lr482Extent struct {
	pack   int
	lo, hi int64
}
type lr482Pair struct{ man, body [32]byte }

func lr482Model(packs [][]packEntry, roots []lr482Pair, tile int) map[[32]byte]lr482Extent {
	out := make(map[[32]byte]lr482Extent)
	for p, records := range packs {
		if len(records) == 0 {
			continue
		}
		base := int64(records[0].off) - records[0].recHdr()
		indices := make(map[[32]byte]int, len(records))
		for i, r := range records {
			indices[r.sha] = i
		}
		ordered := make([]int, 0, len(records))
		used := make([]bool, len(records))
		add := func(i int) {
			if !used[i] {
				ordered = append(ordered, i)
				used[i] = true
			}
		}
		if tile > 0 {
			body := map[int]int{}
			idxs := []int{}
			for _, root := range roots {
				i, ok := indices[root.man]
				if !ok {
					continue
				}
				idxs = append(idxs, i)
				if j, ok := indices[root.body]; ok && i != j {
					body[i] = j
				}
			}
			// The original writer places the leading dictionary first and its
			// duplicate at the end. Preserve both positions in the virtual layout.
			if isPackDict(records[0].codec) {
				add(0)
			}
			for i := 0; i < len(idxs); i += tile {
				block := idxs[i:min(len(idxs), i+tile)]
				for _, idx := range block {
					add(idx)
				}
				for _, idx := range block {
					if b, ok := body[idx]; ok {
						add(b)
					}
				}
			}
		}
		for i := range records {
			add(i)
		}
		for _, idx := range ordered {
			r := records[idx]
			n := int64(r.stored) + r.recHdr()
			out[r.sha] = lr482Extent{p, base, base + n}
			base += n
		}
	}
	return out
}

func lr482Measure(rows []lr482Pair, locations map[[32]byte]lr482Extent) (int, int64, int, int64, int64) {
	if len(rows) == 0 {
		return 0, 0, 0, 0, 0
	}
	const page = 4096
	listCalls := 0
	listBytes, pointPages := int64(0), int64(0)
	packPairs := 0
	distances := []int64{}
	for i, row := range rows {
		a, b := locations[row.man], locations[row.body]
		if i < 1000 {
			if i == 0 || listCalls == 0 {
				listCalls++
			}
		}
		if a.pack == b.pack {
			packPairs++
			dist := a.lo - b.lo
			if dist < 0 {
				dist = -dist
			}
			distances = append(distances, dist)
		}
		aLo, aHi := a.lo/page, (a.hi-1)/page
		bLo, bHi := b.lo/page, (b.hi-1)/page
		pointPages += aHi - aLo + 1 + bHi - bLo + 1
		if a.pack == b.pack {
			pointPages -= max(0, min(aHi, bHi)-max(aLo, bLo)+1)
		}
	}
	listCalls = 0
	var span lr482Extent
	for i, r := range rows[:min(1000, len(rows))] {
		next := locations[r.man]
		if i > 0 && span.pack == next.pack && next.lo >= span.lo && next.lo <= span.hi+128 && next.hi-span.lo <= 16<<10 {
			span.hi = max(span.hi, next.hi)
			continue
		}
		if i > 0 {
			listBytes += span.hi - span.lo
		}
		listCalls++
		span = next
	}
	listBytes += span.hi - span.lo
	slices.Sort(distances)
	median := int64(0)
	if len(distances) > 0 {
		median = distances[len(distances)/2]
	}
	return listCalls, listBytes, packPairs, pointPages, median
}

func TestLR482TileModel(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	defer lr473ClusterMetadata.Store(false)
	lr473ClusterMetadata.Store(false)
	for _, rich := range []bool{false, true} {
		t.Run(fmt.Sprint("rich=", rich), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 2400 {
				k := fmt.Sprintf("tenant-%d/item-%06d", i%4, i/4)
				width := 1024
				if i%3 == 0 {
					width = 4096
				}
				var meta map[string]string
				if rich {
					meta = map[string]string{"note": string(bytes.Repeat([]byte("rich list+point control "), 30))}
					if i%5 == 0 {
						_, e = s.PutObject("b", k, df72Text(i+15000, width), "text/plain", meta)
						mustOK(t, e)
					}
				}
				_, e = s.PutObject("b", k, df72Text(i+10000, width), "text/plain", meta)
				mustOK(t, e)
				if (i+1)%800 == 0 {
					s.sealSegments()
				}
			}
			mustOK(t, s.Close())
			r, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, Compress: true})
			mustOK(t, e)
			if r.PacksWritten == 0 {
				t.Fatal("no native repack")
			}
			s, e = OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			v, e := s.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatal("deep verify")
			}
			st := s.packSnap()
			packs := make([][]packEntry, len(st.packs))
			for i, p := range st.packs {
				_, packs[i], e = loadPackFile(p.path)
				mustOK(t, e)
				slices.SortFunc(packs[i], func(a, b packEntry) int {
					if a.off < b.off {
						return -1
					}
					if a.off > b.off {
						return 1
					}
					return 0
				})
			}
			page, e := s.ListObjectsV2("b", "", "", "", 2400)
			mustOK(t, e)
			pairs := make([]lr482Pair, 0, len(page.contents))
			h := &packHandles{fds: &s.fds}
			defer h.close()
			for _, row := range page.contents {
				man, e := s.readVerifiedManifestH(row.entry.manifestUUID, row.entry.manifestSHA256, h, true)
				mustOK(t, e)
				if len(man.Chunks) != 1 {
					t.Fatal("expected one actual chunk", row.key)
				}
				sum, ok := hexDigest(man.Chunks[0].SHA256)
				if !ok {
					t.Fatal("body digest")
				}
				if _, ok := st.lookup(sum); !ok {
					t.Fatal("unpacked body")
				}
				pairs = append(pairs, lr482Pair{row.entry.manifestSHA256, sum})
			}
			for _, tile := range []int{0, 1, 4, 8, 16, 32, 64, 128, 2400} {
				model := lr482Model(packs, pairs, tile)
				for _, r := range pairs {
					x, ok := model[r.man]
					if !ok {
						t.Fatal("manifest not modeled")
					}
					y, ok := model[r.body]
					if !ok {
						t.Fatal("body not modeled")
					}
					if tile == 0 {
						a, _ := st.lookup(r.man)
						b, _ := st.lookup(r.body)
						if x.pack != int(a.pack) || y.pack != int(b.pack) || x.hi != int64(a.off)+int64(a.stored) || y.hi != int64(b.off)+int64(b.stored) {
							t.Fatal("baseline model offset mismatch")
						}
					}
				}
				lr, lb, same, gp, dist := lr482Measure(pairs, model)
				t.Logf("LR482 rich=%t tile=%d list_reads=%d list_bytes=%d same_pack=%d point_pages=%d point_n=%d median_distance=%d", rich, tile, lr, lb, same, gp, len(pairs), dist)
			}
		})
	}
}
