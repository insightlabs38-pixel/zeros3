package main

import (
	"fmt"
	"runtime"
	"sort"
	"testing"
	"time"
)

type ma4308Record struct {
	sum  [32]byte
	loc  packLoc
	info ma4302Span
	idx  int
	want time.Time
}
type ma4308Run struct {
	sums          [][32]byte
	locs          []packLoc
	records       []ma4308Record
	expectedBytes int64
}

func ma4308Plan(in []ma4308Record, sorted bool, gap int64) []ma4308Run {
	rows := append([]ma4308Record(nil), in...)
	if sorted {
		for i := 0; i < len(rows); i += 64 {
			part := rows[i:min(i+64, len(rows))]
			sort.SliceStable(part, func(i, j int) bool {
				if part[i].info.pack != part[j].info.pack {
					return part[i].info.pack < part[j].info.pack
				}
				return part[i].info.a < part[j].info.a
			})
		}
	}
	var out []ma4308Run
	for i := 0; i < len(rows); {
		r := rows[i].info
		j := i + 1
		if gap > 0 {
			for ; j < len(rows) && j/64 == i/64 && j-i < packRunMaxRecords; j++ {
				n := rows[j].info
				if n.pack != r.pack || n.a < r.z || n.a-r.z > gap || n.z-r.a > 256<<10 || n.logical+r.logical > int64(packRunMaxLogical) {
					break
				}
				r.z = n.z
				r.logical += n.logical
			}
		}
		run := ma4308Run{records: rows[i:j], expectedBytes: r.z - r.a}
		for _, x := range rows[i:j] {
			run.sums = append(run.sums, x.sum)
			run.locs = append(run.locs, x.loc)
		}
		out = append(out, run)
		i = j
	}
	return out
}

func ma4308Measure(t *testing.T, s *Store, st *packState, page listObjectsV2Page, kind string, warm bool) {
	t.Helper()
	var rows []ma4308Record
	h := &packHandles{fds: &s.fds}
	defer h.close()
	for i, o := range page.contents {
		e := o.entry
		if s.mcache.peek(e.manifestSHA256, e.manifestUUID) != nil {
			continue
		}
		loc, ok := packPrimary(s, st, nil, e.manifestSHA256, -1)
		if !ok {
			t.Fatal("expected verified sealed source", kind, i)
		}
		tm, err := s.manifestCreatedAt(e, h)
		mustOK(t, err)
		ph := int64(st.locEntry(e.manifestSHA256, loc).recHdr())
		rows = append(rows, ma4308Record{sum: e.manifestSHA256, loc: loc, idx: i,
			info: ma4302Span{loc.pack, int64(loc.off) - ph, int64(loc.off) + int64(loc.stored), int64(loc.logical)}, want: tm})
	}
	if len(rows) != 512 && len(rows) != 448 || warm != (len(rows) == 448) {
		t.Fatal("wrong native census population", kind, len(rows))
	}
	gaps := []int64{0, 0, 256, 512}
	var arms [4][]ma4308Run
	for i := range arms {
		arms[i] = ma4308Plan(rows, i > 0, gaps[i])
	}
	rounds := 6
	if testRace {
		rounds = 1
	}
	for round := range rounds {
		for x := range 4 {
			arm := (x + round) & 3
			p := arms[arm]
			trace := &packTrace{}
			r := newPackRunReader(st, trace, &s.fds)
			var b, e runtime.MemStats
			runtime.ReadMemStats(&b)
			now := time.Now()
			var gotN, peak int
			var wantBytes int64
			for _, g := range p {
				w, err := r.readBoundedGap(g.sums, g.locs, gaps[arm])
				peak = max(peak, cap(r.buf)+cap(r.arena))
				wantBytes += g.expectedBytes
				for j, b := range w {
					mustOK(t, err[j])
					m, _, e := decodeBinaryManifestCore(b, false, false)
					mustOK(t, e)
					if !m.CreatedAt.Equal(g.records[j].want) {
						t.Fatal("verified manifest output differs", kind, g.records[j].idx)
					}
					gotN++
				}
			}
			elapsed := time.Since(now).Nanoseconds()
			r.close()
			runtime.ReadMemStats(&e)
			if gotN != len(rows) || trace.ReadAts.Load() != int64(len(p)) || trace.StoredBytes.Load() != wantBytes {
				t.Fatal("native source accounting changed", kind, arm, gotN, len(rows), trace.ReadAts.Load(), trace.StoredBytes.Load(), wantBytes)
			}
			t.Logf("MA4308 physical layout=%s warm=%t arm=%d round=%d refs=%d calls=%d bytes=%d temp=%d ns=%d alloc=%d", kind, warm, arm, round, gotN, trace.ReadAts.Load(), trace.StoredBytes.Load(), peak, elapsed, e.TotalAlloc-b.TotalAlloc)
		}
	}
}
