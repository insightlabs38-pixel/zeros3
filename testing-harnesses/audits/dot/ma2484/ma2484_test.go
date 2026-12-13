package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestMA2484RetainedVerdictKinds(t *testing.T) {
	h := sha256.Sum256([]byte("blob"))
	w := hex.EncodeToString(h[:])
	e := sha256.Sum256(nil)
	z := hex.EncodeToString(e[:])
	for _, r := range []struct {
		name string
		m    reachManifest
		keep bool
	}{
		{"unread", reachManifest{}, false},
		{"invalid", reachManifest{loaded: true}, false},
		{"empty", reachManifest{loaded: true, ok: true, objSHA: z}, false},
		{"wrong-empty", reachManifest{loaded: true, ok: true, objSHA: w}, true},
		{"single", reachManifest{loaded: true, ok: true, objSHA: w, sums: h[:], ends: []int64{4}}, false},
		{"wrong-single", reachManifest{loaded: true, ok: true, objSHA: z, sums: h[:], ends: []int64{4}}, true},
		{"malformed-single", reachManifest{loaded: true, ok: true, objSHA: "not-a-digest", sums: h[:], ends: []int64{4}}, true},
		{"wide", reachManifest{loaded: true, ok: true, objSHA: w, ends: []int64{4, 8}}, true},
	} {
		if got := needsRetainedWholeProof(&r.m); got != r.keep {
			t.Fatal(r.name, got, r.keep)
		}
	}
}

func TestMA2484CleanMixedRootProof(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for i := range 256 {
		k := fmt.Sprintf("small-%04d", i)
		b := []byte(k)
		if i%5 == 0 {
			b = nil
		}
		_, e = s.PutObject("b", k, b, "application/octet-stream", nil)
		mustOK(t, e)
	}
	big := b4Body(2484, 768<<10)
	for i := range 4 {
		_, e = s.PutObject("b", fmt.Sprintf("big-%d", i), big, "application/octet-stream", nil)
		mustOK(t, e)
	}
	ordinary, e := s.reachabilityScanOpts(reachOpts{deep: true, keepManifests: true})
	mustOK(t, e)
	lean, e := s.reachabilityScanOpts(reachOpts{deep: true, keepManifests: true, keepWholeOnly: true})
	mustOK(t, e)
	if len(ordinary.manifests) != 260 || len(lean.manifests) != 4 || ordinary.CurrentRootCount != lean.CurrentRootCount ||
		ordinary.ChunksChecked != lean.ChunksChecked || ordinary.ManifestsChecked != lean.ManifestsChecked || !ordinary.JournalOK || !lean.JournalOK {
		t.Fatal("unexpected retained proof shape")
	}
	for _, m := range lean.manifests {
		if m.chunkCount() < 2 {
			t.Fatal("failed to drop trivial verdict")
		}
	}
	result, e := s.Verify(true)
	mustOK(t, e)
	if !result.OK() || result.CurrentRootCount != 260 {
		t.Fatalf("bad exact Verify results: %+v", result)
	}
}
