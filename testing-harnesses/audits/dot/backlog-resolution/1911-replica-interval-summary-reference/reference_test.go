package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"
)

type page1911 struct {
	ID    uint64 `json:"id"`
	Count int    `json:"count"`
	SHA   string `json:"sha"`
}
type summary1911 struct {
	Side         ReplicaSide `json:"side"`
	Series, Name string
	Head         CaptureGeneration
	Pages        []page1911
}
type block1911 struct {
	ID   uint64              `json:"id"`
	Rows []CaptureGeneration `json:"rows"`
}

func summarize1911(h *CaptureHistory, width uint64) (summary1911, map[uint64]block1911, int) {
	out := summary1911{Side: h.side(), Series: h.Series, Name: h.Name, Head: *h.head()}
	m := map[uint64]block1911{}
	for _, r := range h.Generations {
		id := r.Generation / width
		x := m[id]
		x.ID = id
		x.Rows = append(x.Rows, r)
		m[id] = x
	}
	for _, id := range slices.Sorted(maps.Keys(m)) {
		b, _ := json.Marshal(m[id])
		sha := sha256.Sum256(b)
		out.Pages = append(out.Pages, page1911{id, len(m[id].Rows), hex.EncodeToString(sha[:])})
	}
	b, _ := json.Marshal(out)
	return out, m, len(b)
}
func comparePages1911(src, dst *CaptureHistory, a, b summary1911, am, bm map[uint64]block1911) (ReplicaStatus, int, int) {
	st := ReplicaStatus{Series: src.Series, Name: cmp.Or(src.Name, dst.Name), State: "current", Source: src.side(), Replica: dst.side(), Missing: []uint64{}, Retained: []uint64{}, Skipped: []uint64{}}
	ap, bp := map[uint64]page1911{}, map[uint64]page1911{}
	keys := map[uint64]bool{}
	for _, p := range a.Pages {
		ap[p.ID] = p
		keys[p.ID] = true
	}
	for _, p := range b.Pages {
		bp[p.ID] = p
		keys[p.ID] = true
	}
	moved, changed := 0, 0
	last := dst.head()
	for _, id := range slices.Sorted(maps.Keys(keys)) {
		x, y := am[id], bm[id]
		if pa, pb := ap[id], bp[id]; pa == pb {
			if !reflect.DeepEqual(x, y) {
				panic("digest matched unequal native rows")
			}
			continue
		}
		changed++
		for _, z := range []block1911{x, y} {
			if len(z.Rows) > 0 {
				p, _ := json.Marshal(z)
				moved += len(p)
			}
		}
		xs, ys := &CaptureHistory{Generations: x.Rows}, &CaptureHistory{Generations: y.Rows}
		for _, g := range y.Rows {
			if r := xs.at(g.Generation); r == nil {
				st.Retained = append(st.Retained, g.Generation)
			} else if r.Commitment != g.Commitment && st.State != "diverged" {
				st.State, st.Detail = "diverged", fmt.Sprintf("capture %d is another one at the replica (%.12s, at the source %.12s)", g.Generation, g.Commitment, r.Commitment)
			}
		}
		for _, g := range x.Rows {
			if g.Generation > last.Generation {
				st.Missing = append(st.Missing, g.Generation)
			} else if ys.at(g.Generation) == nil {
				st.Skipped = append(st.Skipped, g.Generation)
			}
		}
	}
	if len(src.Generations) > 0 && len(dst.Generations) > 0 {
		st.LagSeconds = max(0, src.head().Captured.Sub(last.Captured).Seconds())
	}
	switch {
	case st.State == "diverged":
	case last.Generation > src.head().Generation:
		st.State, st.Detail = "ahead", fmt.Sprintf("the replica has capture %d, the source's newest is %d", last.Generation, src.head().Generation)
	case len(dst.Generations) == 0:
		st.State = "absent"
	case len(st.Missing) > 0:
		st.State = "behind"
	}
	return st, moved, changed
}
func TestReplicaBlockSummary1911(t *testing.T) {
	mk := func(n, offset int) *CaptureHistory {
		h := &CaptureHistory{StoreID: "local", Series: "diagnostic", Name: "declared synthetic history"}
		for i := 0; i < n; i++ {
			g := uint64(i + offset + 1)
			h.Generations = append(h.Generations, CaptureGeneration{g, fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("capture-%d", g)))), time.Unix(int64(g)*60, 0).UTC()})
		}
		return h
	}
	for _, n := range []int{1024, 16384, 65536} {
		for mode := 0; mode < 7; mode++ {
			src, dst := mk(n, 0), mk(n, 0)
			switch mode {
			case 1:
				src = mk(n+32, 0)
			case 2:
				dst.Generations[n/2].Commitment = "changed commitment control"
			case 3:
				src.Generations = src.Generations[32:]
			case 4:
				orig := src.Generations
				src.Generations = nil
				for i, g := range orig {
					if i%1024 != 0 {
						src.Generations = append(src.Generations, g)
					}
				}
			case 5:
				dst = mk(n, n/2)
			case 6:
				dst.Generations = nil
			}
			a0, _ := json.Marshal(src)
			b0, _ := json.Marshal(dst)
			want := compareReplica(src, dst)
			for _, width := range []uint64{64, 256, 1024} {
				st := time.Now()
				a, am, abytes := summarize1911(src, width)
				b, bm, bbytes := summarize1911(dst, width)
				build := time.Since(st)
				st = time.Now()
				got, changedBytes, changed := comparePages1911(src, dst, a, b, am, bm)
				elapsed := time.Since(st)
				if !reflect.DeepEqual(want, got) {
					t.Fatal("complete status differs", n, mode, width, want, got)
				}
				t.Logf("n=%d mode=%d width=%d originalJSON=%d summaryJSON=%d changedJSON=%d changedBlocks=%d buildNs=%d compareNs=%d exactState=%s", n, mode, width, len(a0)+len(b0), abytes+bbytes, changedBytes, changed, build.Nanoseconds(), elapsed.Nanoseconds(), got.State)
			}
		}
	}
}
