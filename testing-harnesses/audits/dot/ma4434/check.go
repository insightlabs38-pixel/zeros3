package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"testing"
)

func ok4434(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func owner4434(st *packState, d [32]byte, tr tier) int32 {
	var buf [8]packLoc
	for _, l := range st.appendLocs(buf[:0], d) {
		if l.tier == tr {
			return l.pack
		}
	}
	return -1
}
func TestMA4434PhysicalInvalidation(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	ok4434(t, e)
	defer s.Close()
	var data [][]byte
	var ds [][32]byte
	want := map[string]chunkWant{}
	for j := range 4 {
		p := bytes.Repeat([]byte(fmt.Sprintf("verified common %d record/", j)), 140)
		d := sha256.Sum256(p)
		data = append(data, p)
		ds = append(ds, d)
		want[hex.EncodeToString(d[:])] = chunkWant{t: tierWarm, mask: 1 << tierWarm}
	}
	pack := func(tier tier, j int) {
		b, e := s.newPackBuilder(tier, nil, 5)
		ok4434(t, e)
		defer b.Abort()
		for k, p := range data {
			b.Add(ds[k], p)
		}
		p := bytes.Repeat([]byte(fmt.Sprintf("unique wider %d record/", j)), 200)
		d := sha256.Sum256(p)
		b.Add(d, p)
		path, entries, e := b.Finish()
		ok4434(t, e)
		_, e = s.publishPack(tier, path, entries)
		ok4434(t, e)
	}
	for j := range 24 {
		pack(tier(j%3), j)
	}
	a := s.packSnap()
	if len(a.packs) != 24 || len(a.appendLocs(nil, ds[0])) != 24 {
		t.Fatal("replica geometry not constructed", len(a.packs), len(a.appendLocs(nil, ds[0])))
	}
	base := map[int32]packClass{}
	for j := range a.packs {
		v, e := s.classifyPack(a, int32(j), &tierTargets{want: want}, nil)
		ok4434(t, e)
		base[int32(j)] = v
	}
	var warm []int32
	for _, l := range a.appendLocs(nil, ds[0]) {
		if l.tier == tierWarm {
			warm = append(warm, l.pack)
		}
	}
	if len(warm) < 8 {
		t.Fatal("missing warm designated control", len(warm))
	}
	target := owner4434(a, ds[0], tierWarm)
	if target != warm[0] {
		t.Fatal("target order changed")
	}
	compare := func(label string, b *packState, policy map[string]chunkWant, expected int) {
		touched := map[int32]bool{}
		for j := len(a.packs); j < len(b.packs); j++ {
			if !b.isGone(uint32(j)) {
				touched[int32(j)] = true
			}
		}
		for _, d := range ds {
			k := hex.EncodeToString(d[:])
			x, v := want[k]
			y, w := policy[k]
			old, new := owner4434(a, d, x.t), owner4434(b, d, y.t)
			if v != w || x.t != y.t || (old < 0) != (new < 0) {
				for _, l := range b.appendLocs(nil, d) {
					touched[l.pack] = true
				}
			} else if old != new {
				if old >= 0 && !b.isGone(uint32(old)) {
					touched[old] = true
				}
				if new >= 0 {
					touched[new] = true
				}
			}
		}
		live := 0
		for j := range b.packs {
			if b.isGone(uint32(j)) {
				continue
			}
			live++
			fresh, e := s.classifyPack(b, int32(j), &tierTargets{want: policy}, nil)
			ok4434(t, e)
			if !touched[int32(j)] && fresh != base[int32(j)] {
				t.Fatal("invalidated too few", label, j, base[int32(j)], fresh)
			}
		}
		if len(touched) != expected {
			t.Fatal("scope changed", label, len(touched), expected)
		}
		t.Logf("MA4434 %s potential_classifications=%d alive=%d", label, len(touched), live)
	}
	pack(tierWarm, 99)
	compare("append redundant warm", s.packSnap(), want, 1)
	compare("retire trailing target", a.withoutPacks(warm[1:2]), want, 0)
	compare("retire owner with replacement", a.withoutPacks(warm[:1]), want, 1)
	compare("lose target tier entirely", a.withoutPacks(warm), want, 16)
	cold := maps.Clone(want)
	for k, v := range cold {
		v.t = tierCold
		v.mask = 1 << tierCold
		cold[k] = v
	}
	compare("target tier changes", a, cold, 24)
	none := map[string]chunkWant{}
	compare("roots removed", a, none, 24)
}
