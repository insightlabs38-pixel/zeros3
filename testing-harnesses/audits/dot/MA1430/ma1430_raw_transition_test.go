package main

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"testing"
)

func TestMA1430RawFullTransition(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	b, e := s.newPackBuilder(tierHot, nil, 96)
	mustOK(t, e)
	a, z := map[string]bool{}, map[string]bool{}
	for i := range 96 {
		body := b4Body(60000+i, 2048)
		if i%2 == 0 {
			body = df72Text(60000+i, 2048)
		}
		sum := sha256.Sum256(body)
		text := hex.EncodeToString(sum[:])
		b.Add(sum, body)
		z[text] = true
		if i%7 != 0 {
			a[text] = true
		}
	}
	path, entries, e := b.Finish()
	mustOK(t, e)
	_, e = s.publishPack(tierHot, path, entries)
	mustOK(t, e)
	run := func(ids map[string]bool) (rawSample, int64) {
		live := liveSetFromMap(ids)
		var rep MaintReport
		_ = s.maintScreenRaw(s.packSnap(), live, s.packUsagesLive(live), 0, 10, &rep)
		if len(s.maintRawSaving) != 1 {
			t.Fatal("expected one memo")
		}
		for _, m := range s.maintRawSaving {
			return m, rep.RawProbeBytes
		}
		panic("unreachable")
	}
	before, n := run(a)
	if before.full || n == 0 {
		t.Fatal("partial input was not sampled")
	}
	after, n := run(z)
	if !after.full || n == 0 {
		t.Fatal("all-live transition reused a partial sample")
	}
	_, again := run(z)
	if again != 0 {
		t.Fatal("unchanged all-live pack re-probed")
	}
	s.maintRawSaving = nil
	ref, _ := run(z)
	if math.Float32bits(after.saving) != math.Float32bits(ref.saving) {
		t.Fatal("fresh reference differed")
	}
}
