package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
)

func auditExt4Store(t *testing.T, n int, fixture string) (string, map[string][]byte) {
	t.Helper()
	dir, err := os.MkdirTemp(fixture, "df38-history-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(38, uint64(n)))
	shared := make([]byte, 600_000)
	for i := range shared {
		shared[i] = byte(rng.IntN(256))
	}
	bodies := map[string][]byte{}
	for i := range n {
		body := make([]byte, 1_200_000)
		for k := range body {
			body[k] = byte(rng.IntN(256))
		}
		if i%3 == 0 {
			copy(body[300_000:], shared)
		}
		key := fmt.Sprintf("k%03d", i)
		if _, err := s.PutObject("b", key, body, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		bodies[key] = body
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if authCommitHook != nil && !g1Exempt.Load() { // the live body pieces are loose: pack them so they are offloaded (as df22Store)
		if _, err := compactStore(dir, authCompactOpts()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	return dir, bodies
}

// df38Setup builds a managed store with n objects offloaded (below: bundle
// packs smaller than this; 0: one object per pack).
func auditExt4Setup(t *testing.T, r *df22Remote, prefix string, n int, below int64, fixture string) (string, map[string][]byte) {
	t.Helper()
	dir, bodies := auditExt4Store(t, n, fixture)
	df22Init(t, dir, r, prefix)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.ignoreCohorts = true, below, below > 0
	if rep, err := s.remoteOffload(opt); err != nil || rep.Packs < 2 {
		t.Fatalf("offload: %+v %v", rep, err)
	}
	return dir, bodies
}
