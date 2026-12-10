package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"math/rand/v2"
	"os"
	"sort"
	"sync/atomic"
	"testing"
	"time"
)

var ma1026Guard, ma1026PackCalls, ma1026PackBytes atomic.Int64

// Use the existing raw frame alternative at a matched output boundary.
func ma1030Mix(t *testing.T, r, d *compiledAuthCandidate, percent int) (*compiledAuthCandidate, int, int) {
	t.Helper()
	rr, e := unmarshalRep(r.records[r.root.Rep], repProdLimits)
	mustOK(t, e)
	dr, e := unmarshalRep(d.records[d.root.Rep], repProdLimits)
	mustOK(t, e)
	rp, e := parseDeflateTranslate(rr.Recipe)
	mustOK(t, e)
	dp, e := parseDeflateTranslate(dr.Recipe)
	mustOK(t, e)
	type opt struct{ dn, cost int }
	alt := make(map[int]opt)
	dm := map[[2]int]int{}
	for j, f := range dp.index.Frames {
		if f.Raw {
			dm[[2]int{f.Start, f.End}] = j
		}
	}
	for i, f := range rp.index.Frames {
		if j, ok := dm[[2]int{f.Start, f.End}]; !f.Raw && ok && dp.index.Frames[j].Sum == f.Sum {
			p := d.records[dp.index.Frames[j].Program]
			q := r.records[f.Program]
			if len(p) > 0 && len(q) > 0 {
				alt[i] = opt{j, max(0, int(packPriceLen(p)-packPriceLen(q)))}
			}
		}
	}
	// Budget and objective use exact existing record sizes, not timing
	// or a fabricated physical pack measurement.
	owned := 0
	for _, x := range r.records {
		owned += int(packPriceLen(x) + packRecordBytes)
	}
	budget := owned * percent / 100
	type sample struct{ frames []int }
	var trace []sample
	limit := rp.index.Size - 4096
	for i := range 128 {
		at := max(0, limit) * i / 127
		end := at + 4096
		var q sample
		for j, f := range r.frames {
			if int(f.end) > at && int(f.start) < end {
				q.frames = append(q.frames, j)
			}
		}
		trace = append(trace, q)
	}
	size := func(id [32]byte) int {
		if v, ok := r.records[id]; ok {
			return len(v)
		}
		return len(d.records[id])
	}
	chosen := make([]bool, len(rp.index.Frames))
	evaluate := func() int64 {
		counts := make([]int, len(trace))
		seen := make(map[[32]byte]bool)
		for j, q := range trace {
			clear(seen)
			for _, i := range q.frames {
				ids := r.frames[i].components
				if chosen[i] {
					ids = [][32]byte{dp.index.Frames[alt[i].dn].Program}
				}
				for _, id := range ids {
					if !seen[id] {
						seen[id] = true
						counts[j] += size(id)
					}
				}
			}
		}
		sort.Ints(counts)
		var top int64
		for _, n := range counts[len(counts)*95/100:] {
			top += int64(n)
		}
		return top
	}
	prior, left := evaluate(), budget
	var selected int
	for {
		ix, best, after := -1, float64(0), prior
		// Inspect candidate frame indices in object order for deterministic ties.
		for i := range chosen {
			x, ok := alt[i]
			if !ok || chosen[i] || x.cost > left {
				continue
			}
			chosen[i] = true
			v := evaluate()
			chosen[i] = false
			score := float64(prior-v) / float64(max(1, x.cost))
			if score > best {
				ix, best, after = i, score, v
			}
		}
		if ix < 0 {
			break
		}
		chosen[ix] = true
		selected++
		left -= alt[ix].cost
		prior = after
	}
	members := append([]repMember(nil), rr.Members...)
	records := make(map[[32]byte][]byte)
	ns := len(rp.index.Sources)
	for i := range rp.index.Frames {
		if chosen[i] {
			j := alt[i].dn
			rp.index.Frames[i] = dp.index.Frames[j]
			members[ns+i] = dr.Members[len(dp.index.Sources)+j]
		}
	}
	for _, m := range members {
		b, ok := r.records[m.SHA]
		if !ok {
			b, ok = d.records[m.SHA]
		}
		if !ok {
			t.Fatal("required staged member missing")
		}
		records[m.SHA] = b
	}
	idx, e := json.Marshal(rp.index)
	mustOK(t, e)
	rec := binary.LittleEndian.AppendUint32(nil, uint32(rp.baseOffset))
	rec = append(rec, rp.mode)
	rec = append(rec, xdDeflate(idx, packPriceLevel)...)
	rr.Recipe, rr.Members = rec, members
	stored, e := rr.marshal()
	mustOK(t, e)
	root := *r.root
	root.Rep = sha256.Sum256(stored)
	records[root.Rep] = stored
	frames, e := profileCompiledAuthority(t.Context(), rr, func(id [32]byte) ([]byte, error) {
		v, ok := records[id]
		if !ok {
			return nil, errRepMissing
		}
		return v, nil
	})
	mustOK(t, e)
	return &compiledAuthCandidate{root: &root, basis: r.basis, records: records, frames: frames, kind: repKindDeflateTranslate}, selected, budget - left
}
func ma1030P95(x []int64) int64 {
	sort.Slice(x, func(i, j int) bool { return x[i] < x[j] })
	return x[(len(x)*95+99)/100-1]
}
func TestMA1030BudgetedTranslation(t *testing.T) {
	g1CDCSpecific(t, "cdcref")
	for _, f := range []struct{ family, base, target string }{
		{"jq-older", "jq-1.6.tar.gz", "jq-1.7.tar.gz"},
		{"nginx-adjacent", "release-1.26.3.tar.gz", "release-1.28.0.tar.gz"},
		{"curl-adjacent", "curl-8_15_0.tar.gz", "curl-8_17_0.tar.gz"},
	} {
		t.Run(f.family, func(t *testing.T) {
			dir := "../../ma849/archives/"
			base, e := os.ReadFile(dir + f.base)
			mustOK(t, e)
			target, e := os.ReadFile(dir + f.target)
			mustOK(t, e)
			cs := []int{0, 2, -1, 0}
			for round := range 3 {
				for j := range cs {
					arm := (j + round) % len(cs)
					budget := cs[arm]
					l := newAuthLab(t)
					l.s.writeBinaryManifests = true
					l.put("base", base)
					l.put("target", target)
					var selected, spent int
					if budget >= 0 {
						mustOK(t, l.s.ensureFeature(agFeature))
						q, e := prepareCompiledAuthority(t.Context(), l.man("base"), l.man("target"), base, target, "relative")
						mustOK(t, e)
						if budget > 0 {
							raw, e := prepareCompiledAuthority(t.Context(), l.man("base"), l.man("target"), base, target, "direct")
							mustOK(t, e)
							started := time.Now()
							q, selected, spent = ma1030Mix(t, q, raw, budget)
							t.Logf("MA1030 selection=%s round=%d arm=%d ns=%d", f.family, round, arm, time.Since(started).Nanoseconds())
						}
						mustOK(t, l.s.stageCompiledAuthority(t.Context(), q, 0))
						rec := &authRecord{SHA: q.root.ObjSHA, Size: q.root.ObjSize, Gen: 1, Form: authFormRep, Root: q.root}
						_, _, e = l.s.authProve(rec, 8)
						mustOK(t, e)
						mustOK(t, l.s.authPublish(rec))
					}
					_, e := l.s.finishAuthorityArchive(t.Context(), 0)
					mustOK(t, e)
					l.close()
					total, packs, _ := fb13Allocation(t, l.dir)
					if packs == 0 {
						t.Fatal("no archived pack")
					}
					l.open()
					read := gf2SignedReader(t, l)
					if got := read("target", 0, 0); !bytes.Equal(got, target) {
						t.Fatal("native complete bytes differ")
					}
					t.Logf("MA1030 pool=%s round=%d arm=%d mix=%d spent=%d total=%d packs=%d", f.family, round, arm, selected, spent, total, packs)
					for _, n := range []int{100, 4096, 65536} {
						rng := rand.New(rand.NewPCG(7189, uint64(n)))
						var ps, bs, lat []int64
						for range 48 {
							off := rng.IntN(len(target) - n + 1)
							old := l.s.rep.rangeReads.Load()
							a, b := ma1026PackCalls.Load(), ma1026PackBytes.Load()
							at := time.Now()
							got := read("target", off, n)
							lat = append(lat, time.Since(at).Nanoseconds())
							if !bytes.Equal(got, target[off:off+n]) || (budget >= 0 && l.s.rep.rangeReads.Load() != old+1) {
								t.Fatal("native verified range differs")
							}
							ps, bs = append(ps, ma1026PackCalls.Load()-a), append(bs, ma1026PackBytes.Load()-b)
						}
						t.Logf("MA1030 ranges=%s round=%d arm=%d size=%d pack_calls=%d pack_bytes=%d p95_time=%d", f.family, round, arm, n, ma1030P95(ps), ma1030P95(bs), ma1030P95(lat))
					}
					l.close()
					mustOK(t, os.RemoveAll(l.dir))
				}
			}
		})
	}
}
