package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"
)

type ma1423Sample struct {
	full bool
	bits []uint64
	save float32
}
type ma1423Result struct {
	admitted    bool
	read, index int64
	score       float32
}

func ma1423Exact(t *testing.T, s *Store, live *liveSet, u packUsage, cache map[[2]string]ma1423Sample) ma1423Result {
	t.Helper()
	key := [2]string{u.Tier, u.ID}
	old, has := cache[key]
	full := u.LiveRecords == u.Records
	var bits []uint64
	var active []packEntry
	var index int64
	if !full {
		_, all, e := loadPackFile(s.packSnap().packs[u.idx].path)
		mustOK(t, e)
		index = int64(len(all)) * packIndexEntrySize
		bits = make([]uint64, (len(all)+63)/64)
		active = all[:0]
		for i, e := range all {
			if isPackDict(e.codec) || !live.has(e.sha) {
				continue
			}
			bits[i>>6] |= uint64(1) << uint(i&63)
			active = append(active, e)
		}
	}
	if has && old.full == full && slices.Equal(old.bits, bits) {
		return ma1423Result{float64(u.gainOf(float64(old.save))) >= archiveMinBenefit*float64(u.Size), 0, index, old.save}
	}
	r := newRawSampler(s.packSnap(), live, 0)
	defer r.close()
	var f float64
	var e error
	if full {
		f, e = r.saving(u, rawPassSampleBytes)
	} else {
		f, e = ma1423Estimate(r, u, rawPassSampleBytes, active)
	}
	mustOK(t, e)
	save := float32(f)
	cache[key] = ma1423Sample{full, bits, save}
	return ma1423Result{float64(u.gainOf(float64(save))) >= archiveMinBenefit*float64(u.Size), r.read, index, save}
}

func TestMA1423ExactSampleCost(t *testing.T) {
	for _, n := range []int{256, 4096, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			b, e := s.newPackBuilder(tierHot, nil, n)
			mustOK(t, e)
			ids := make([]string, n)
			for i := range n {
				src := b4Body(6000+i, 1024)
				if i%5 < 2 {
					src = df72Text(6000+i, 1024)
				}
				sum := sha256.Sum256(src)
				ids[i] = hex.EncodeToString(sum[:])
				b.Add(sum, src)
			}
			path, entries, e := b.Finish()
			mustOK(t, e)
			pi, e := s.publishPack(tierHot, path, entries)
			mustOK(t, e)
			usage := func(skip int) (*liveSet, packUsage) {
				m := map[string]bool{}
				for i, id := range ids {
					if i%7 != skip {
						m[id] = true
					}
				}
				l := liveSetFromMap(m)
				for _, u := range s.packUsagesLive(l) {
					if u.ID == pi.id {
						return l, u
					}
				}
				t.Fatal("no immutable pack")
				return nil, packUsage{}
			}
			a, u := usage(0)
			z, w := usage(1)
			getStock := func(l *liveSet, u packUsage, reset bool) ma1423Result {
				if reset {
					s.maintRawSaving = nil
				}
				rep := MaintReport{}
				keep := s.maintScreenRaw(s.packSnap(), l, []packUsage{u}, 0, &rep)
				score := s.maintRawSaving[[2]string{u.Tier, u.ID}].saving
				return ma1423Result{len(keep) == 1, rep.RawProbeBytes, 0, score}
			}
			coldA, coldZ := getStock(a, u, true), getStock(z, w, true)
			check := func(ref, x ma1423Result) {
				if ref.admitted != x.admitted || math.Float32bits(ref.score) != math.Float32bits(x.score) {
					t.Fatalf("exact policy disagrees with stock cold ground truth: %+v != %+v", ref, x)
				}
			}
			exact := map[[2]string]ma1423Sample{}
			v0 := ma1423Exact(t, s, a, u, exact)
			check(coldA, v0)
			v1 := ma1423Exact(t, s, z, w, exact)
			check(coldZ, v1)
			v2 := ma1423Exact(t, s, z, w, exact)
			check(coldZ, v2)
			if v0.read == 0 || v1.read == 0 || v2.read != 0 {
				t.Fatal("failed to distinguish changed and unchanged membership")
			}
			getStock(z, w, true)
			for pair := range 7 {
				for k := range 3 {
					mode := (pair + k) % 3
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					began := time.Now()
					var got ma1423Result
					if mode == 0 {
						got = getStock(z, w, false)
					}
					if mode == 1 {
						got = ma1423Exact(t, s, z, w, exact)
					}
					if mode == 2 {
						got = getStock(z, w, true)
					}
					ns := time.Since(began).Nanoseconds()
					runtime.ReadMemStats(&after)
					check(coldZ, got)
					t.Logf("MA1423 records=%d mode=%d pair=%d ns=%d alloc=%d sampled=%d index_row_bytes=%d", n, mode, pair, ns, after.TotalAlloc-before.TotalAlloc, got.read, got.index)
				}
			}
		})
	}
}
