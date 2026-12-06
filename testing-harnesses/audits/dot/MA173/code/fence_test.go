package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand"
	"testing"
)

func TestMA173ExactResidualBoundaries(t *testing.T) {
	base := make([]byte, 192<<10)
	rand.New(rand.NewSource(173201)).Read(base)
	target := bytes.Clone(base)
	copy(target[71001:], bytes.Repeat([]byte("authorized fixture edit"), 32))
	sum, want := sha256.Sum256(base), sha256.Sum256(target)
	payload, refs, err := xdEncode([]xdSrc{{sum, base}}, target, 128<<10)
	if err != nil || len(refs) != 1 || len(payload) >= len(target) {
		t.Fatal(err, len(payload), len(refs))
	}
	inventory := []bundleChunkDesc{{sha: sum, length: uint32(len(base))}}
	load := func([32]byte, uint32) ([]byte, error) { return base, nil }
	valid, err := decodeDeltaResidual173(payload, uint32(len(target)), want, inventory, load, make([]byte, len(target)))
	if err != nil || !bytes.Equal(valid, target) {
		t.Fatal(err)
	}
	calls := 0
	probe := func([32]byte, uint32) ([]byte, error) { calls++; return base, nil }
	for name, run := range map[string]func() error{
		"base-not-declared": func() error {
			_, e := decodeDeltaResidual173(payload, uint32(len(target)), want, nil, probe, make([]byte, len(target)))
			return e
		},
		"wrong-base-length": func() error {
			_, e := decodeDeltaResidual173(payload, uint32(len(target)), want, []bundleChunkDesc{{sha: sum, length: uint32(len(base) - 1)}}, probe, make([]byte, len(target)))
			return e
		},
		"wrong-target-identity": func() error {
			_, e := decodeDeltaResidual173(payload, uint32(len(target)), sum, inventory, probe, make([]byte, len(target)))
			return e
		},
		"truncated-envelope": func() error {
			_, e := decodeDeltaResidual173(payload[:len(payload)-1], uint32(len(target)), want, inventory, probe, make([]byte, len(target)))
			return e
		},
	} {
		if e := run(); !errors.Is(e, errBundleCorrupt) || calls != 0 {
			t.Fatal(name, e, calls)
		}
	}
	changed := bytes.Clone(base)
	changed[77] ^= 4
	got, e := decodeDeltaResidual173(payload, uint32(len(target)), want, inventory, func([32]byte, uint32) ([]byte, error) { return changed, nil }, make([]byte, len(target)))
	if got != nil || !errors.Is(e, errBundleCorrupt) {
		t.Fatal("corrupt base", e)
	}
	fmt.Printf("MA173FENCE exact_target=%d envelope=%d invalid_dependency_reads=%d\n", len(target), len(payload), calls)
}

func TestMA173LocalAndBudgetScreen(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	sum, e := s.casWrite(bytes.Repeat([]byte("test"), 1024))
	if e != nil {
		t.Fatal(e)
	}
	// This registration is a synthetic routing status only. There is no
	// network endpoint or remote request, and preview planning must bail.
	if local := s.deltaBaseSketch173(bundleSnapshotPlan{plan: []bundleChunkDesc{{sha: sum, length: 4096}}, uniqueBytes: 4096}); len(local) != 1 {
		t.Fatal("fixture failed local admission")
	}
	p := s.root + "/not-a-pack"
	registerRemoteBody(p, &remoteBody{root: s.root})
	if got := s.deltaBaseSketch173(bundleSnapshotPlan{plan: []bundleChunkDesc{{sha: sum, length: 4096}}, uniqueBytes: 4096}); got != nil {
		unregisterRemoteBody(p)
		t.Fatal("remote-backed store was not screened")
	}
	unregisterRemoteBody(p)
	if got := s.deltaBaseSketch173(bundleSnapshotPlan{plan: []bundleChunkDesc{{sha: sum, length: 4096}}, uniqueBytes: deltaResidualLimit173 + 1}); got != nil {
		t.Fatal("base read budget was not enforced")
	}
}
