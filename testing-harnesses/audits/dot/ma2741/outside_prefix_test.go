package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func TestMA2741PrefixAdoption(t *testing.T) {
	base := &packState{packs: make([]packInfo, packIDMinPacks, packIDMinPacks+8)}
	for i := range base.packs {
		base.packs[i] = ma2738Info(i, tier(i%3))
	}
	f := newPackIDPrefix(base.packs)
	if !canAdoptPackIDPrefix(base, base, f) {
		t.Fatal("same snapshot must accept accurate prefix")
	}
	grown := &packState{packs: append(base.packs, ma2738Info(100000, tierWarm))}
	if !canAdoptPackIDPrefix(base, grown, f) {
		t.Fatal("immutable same-storage append must preserve prefix")
	}
	copied := &packState{packs: slices.Clone(grown.packs)}
	if canAdoptPackIDPrefix(base, copied, f) {
		t.Fatal("pointer changed: stale result accepted")
	}
	replaced := &packState{packs: slices.Clone(grown.packs)}
	replaced.packs[10] = ma2738Info(100001, tierHot)
	if canAdoptPackIDPrefix(base, replaced, f) {
		t.Fatal("changed slot accepted")
	}
	smaller := &packState{packs: base.packs[:10]}
	if canAdoptPackIDPrefix(base, smaller, f) {
		t.Fatal("shrunk slice accepted")
	}
	grown.packIDs = newPackIDPrefix(grown.packs)
	if canAdoptPackIDPrefix(base, grown, f) {
		t.Fatal("replaced a more complete current prefix")
	}
}

func TestMA2741ConcurrentPackPublish(t *testing.T) {
	fixture := os.Getenv("MA2741_FIXTURE")
	if fixture == "" {
		t.Fatal("fixture not configured")
	}
	dir := filepath.Join(t.TempDir(), "store")
	mustOK(t, exec.Command("cp", "-a", fixture, dir).Run())
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	n := len(s.packSnap().packs)
	if n != 8192 {
		t.Fatal("wrong fixture", n)
	}
	const clients, each = 4, 144
	var wg sync.WaitGroup
	for c := range clients {
		wg.Add(1)
		go func(c int) {
			defer wg.Done()
			for i := range each {
				seed := n + c*each + i
				k := ma2740Publish(t, s, seed)
				if i%13 == 0 {
					if got := ma2740Publish(t, s, seed); got != k {
						t.Error("repeat identity changed")
					}
				}
			}
		}(c)
	}
	wg.Wait()
	st := s.packSnap()
	if len(st.packs) != n+clients*each || st.packIDs == nil || s.packIDPreparing.Load() {
		t.Fatal("failed to retain valid prefix after concurrent writes", len(st.packs))
	}
	mustOK(t, s.Close())
	r, e := OpenStore(dir)
	mustOK(t, e)
	defer r.Close()
	for i := 0; i < clients*each; i++ {
		seed := n + i
		v := b4Body(seed, 128+seed%17)
		id := sha256.Sum256(v)
		got, e := r.casRead(id)
		if e != nil || !bytes.Equal(got, v) {
			t.Fatal("payload changed", i, e)
		}
	}
	t.Logf("MA2741 concurrent published=%d full_rows=%d hint_rows=%d", clients*each, len(st.packs), st.packIDs.rows)
}
