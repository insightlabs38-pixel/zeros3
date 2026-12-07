package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func ma614Classify(s *Store, st *packState, idx int32, tgt *tierTargets, fast map[[32]byte]chunkWant, entries []packEntry, meta func([32]byte) bool, fuse bool) (packClass, [32]byte) {
	if fast == nil && !fuse {
		return s.classifyPackEntries152(st, idx, tgt, nil, entries, meta)
	}
	p := st.packs[idx]
	c := packClass{records: len(entries)}
	var lead [32]byte
	gotLead := false
	lookup := func(sum [32]byte) (chunkWant, bool) {
		if fast != nil {
			w, ok := fast[sum]
			return w, ok
		}
		return tgt.of(sum)
	}
	if !fuse {
		lead = packLead(entries, func(sum [32]byte) bool { _, ok := lookup(sum); return ok && (meta == nil || !meta(sum)) })
	}
	var locs [4]packLoc
	for _, e := range entries {
		w, live := lookup(e.sha)
		if !live {
			c.dead++
			c.deadStored += int64(e.stored)
			continue
		}
		if fuse && !gotLead && !isPackDict(e.codec) && (meta == nil || !meta(e.sha)) {
			lead = e.sha
			gotLead = true
		}
		other, haveTarget, firstTarget := false, false, false
		for _, loc := range st.appendLocs(locs[:0], e.sha) {
			if loc.tier != w.t {
				continue
			}
			if !haveTarget {
				firstTarget, haveTarget = loc.pack == idx, true
			}
			if loc.pack != idx {
				other = true
			}
		}
		switch {
		case w.t == p.tier && firstTarget:
			c.keep++
			c.keepStored += int64(e.stored)
			c.keepLogical += int64(e.logical)
		case other:
			c.redundant++
		default:
			c.moved++
			c.movedMask |= 1 << w.t
			c.movedStored += int64(e.stored)
			c.movedLogical += int64(e.logical)
		}
	}
	return c, lead
}

func TestMA614NativeTierClassify(t *testing.T) {
	mode := os.Getenv("MA614_ARM")
	if mode == "" {
		t.Skip("explicit benchmark arm required")
	}
	fuse := mode == "fuse" || mode == "both"
	typed := mode == "typed" || mode == "both"
	if !typed && !fuse && mode != "base" && mode != "alias" {
		t.Fatal("unknown arm")
	}
	g1CDCSpecific(t, "cdcbaseline")
	for _, n := range []int{256, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, _ := df49LooseStore(t)
			defer s.Close()
			var bodies [][]byte
			key := func(i int) string {
				p := "hot/"
				if i%3 == 0 {
					p = "cold/"
				} else if i%3 == 1 {
					p = "warm/"
				}
				return fmt.Sprintf("%sk-%05d", p, i)
			}
			for i := range n {
				b := b4Body(614000+i, 1024)
				_, e := s.PutObject("b", key(i), b, "application/octet-stream", nil)
				mustOK(t, e)
				bodies = append(bodies, b)
			}
			entries, e := s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			if len(entries) != n {
				t.Fatal("actual snapshot incomplete")
			}
			const snap = "0190a000-0000-7000-8000-000000000614"
			mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Unix(1810000000, 0).UTC(), SourceBucket: "b", Entries: entries}))
			for i := range 32 {
				b := b4Body(634000+i, 1024)
				_, e := s.PutObject("b", key(i), b, "application/octet-stream", nil)
				mustOK(t, e)
				bodies = append(bodies, b)
			}
			for i := range 192 {
				bodies = append(bodies, b4Body(644000+i, 1024))
			}
			for i := 0; i < len(bodies); i += 64 {
				fb07AddRawPack(t, s, bodies[i:min(i+64, len(bodies))]...)
			}
			mustOK(t, s.prepareTier(tierWarm))
			builder, e := s.newPackBuilder(tierWarm, nil, 64)
			mustOK(t, e)
			for i := 0; i < 192; i += 3 {
				b := bodies[i+1]
				builder.Add(sha256.Sum256(b), b)
			}
			file, warm, e := builder.Finish()
			mustOK(t, e)
			_, e = s.publishPackExact(tierWarm, file, warm, &builder.sum)
			mustOK(t, e)
			pol := tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "cold/", Tier: "cold"}, {Scope: "current", Bucket: "b", Prefix: "warm/", Tier: "warm"}, {Scope: "snapshot", Bucket: "b", Tier: "cold"}}}
			targets := &tierTargets{want: map[string]chunkWant{}}
			rr, e := s.computeReachabilityObserved(true, targets.observer(pol.resolver()))
			mustOK(t, e)
			if !rr.OK() || rr.CurrentRootCount != n || rr.SnapshotRootCount != n || rr.HistoricalRootCount < 32 {
				t.Fatalf("actual root shapes missing: %+v", rr)
			}
			var alloc1, alloc2 runtime.MemStats
			runtime.ReadMemStats(&alloc1)
			now := ma483CPU(t)
			converted := make(map[[32]byte]chunkWant, len(targets.want))
			for k, v := range targets.want {
				x, ok := hexDigest(k)
				if !ok {
					t.Fatal("disallow normalization in fixture")
				}
				converted[x] = v
			}
			conv := ma483CPU(t) - now
			runtime.ReadMemStats(&alloc2)
			if !typed {
				converted = nil
			}
			st := s.packSnap()
			rows := make([][]packEntry, len(st.packs))
			meta := rr.liveSet().hasManifest
			var keep, moved, dead, redundant int
			var known []packClass
			var knownLead [][32]byte
			for i, p := range st.packs {
				info, rs, e := loadPackFile(p.path)
				mustOK(t, e)
				if p.id != info.id {
					t.Fatal("mismatched physical index")
				}
				rows[i] = rs
				want, wlead, e := s.classifyPackLead(st, int32(i), targets, nil, meta)
				mustOK(t, e)
				got, glead := ma614Classify(s, st, int32(i), targets, converted, rs, meta, fuse)
				if got != want || glead != wlead {
					t.Fatalf("non-identical pack %d", i)
				}
				keep += got.keep
				moved += got.moved
				dead += got.dead
				redundant += got.redundant
				known = append(known, want)
				knownLead = append(knownLead, wlead)
			}
			if keep == 0 || moved == 0 || dead == 0 || redundant == 0 {
				t.Fatalf("missing stock outcome keep=%d moved=%d dead=%d redundant=%d", keep, moved, dead, redundant)
			}
			for _, disk := range []bool{false, true} {
				for sample := range 5 {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, wall := ma483CPU(t), time.Now()
					iterations := 8
					if disk {
						iterations = 4
					}
					for range iterations {
						for i, rs := range rows {
							if disk {
								q, x, e := loadPackFile(st.packs[i].path)
								mustOK(t, e)
								if q.id != st.packs[i].id {
									t.Fatal("fresh read pack changed")
								}
								rs = x
							}
							got, lead := ma614Classify(s, st, int32(i), targets, converted, rs, meta, fuse)
							if got != known[i] || lead != knownLead[i] {
								t.Fatal("timed native outcome drift")
							}
						}
					}
					elapsed, latency := ma483CPU(t)-cpu, time.Since(wall)
					runtime.ReadMemStats(&b)
					t.Logf("MA614 n=%d mode=%s disk=%t sample=%d packs=%d keep=%d moved=%d dead=%d redundant=%d iterations=%d cpuNS=%d wallNS=%d allocB=%d convertCPU=%d convertAlloc=%d", n, mode, disk, sample, len(rows), keep, moved, dead, redundant, iterations, elapsed, latency, b.TotalAlloc-a.TotalAlloc, conv, alloc2.TotalAlloc-alloc1.TotalAlloc)
				}
			}
		})
	}
}
