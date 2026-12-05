package main

import (
	"context"
	"os"
	"testing"
)

func TestLR34ProjectionOnPersistedFixture(t *testing.T) {
	if os.Getenv("MA50_CLONE_REBASE") == "" {
		t.Skip("fixture required")
	}
	g1CDCSpecific(t, "cdcbaseline")
	b9Grouped(t, 64<<10)
	l, _ := ma50RebaseLab(t, true, lr34Versions())
	r, e := l.s.reachabilityScanOpts(reachOpts{dependencies: true})
	mustOK(t, e)
	if !r.OK() {
		t.Fatal("native projection requires a verified closure")
	}
	calls := 0
	m, ok := authRebaseProjection(context.Background(), r.AuthLive, r.authRoots, r.directChunks, func(id [32]byte) (*authRecord, error) { calls++; return l.s.authLoad(id) })
	if !ok || len(m) == 0 || calls > 64 {
		t.Fatalf("projection did not reach actual pin: ok=%t projected=%d loads=%d", ok, len(m), calls)
	}
	t.Logf("LR34REALPROJ allBodies=%d projectedPieces=%d extraLoads=%d", len(r.AuthLive), len(m), calls)
}

func TestLR34RepresentationStillValidated(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	// A published-form record whose required representation descriptor is absent
	// must report that ordinary reader error, even for a valid empty projection.
	r := &authRecord{Form: authFormRep, Root: &repRoot{Rep: lr34Key(910255)}}
	counts := make(map[[32]byte]uint8)
	short := authRebaseRefWork{projected: true}
	full := authRebaseRefWork{}
	a := s.authRebaseCountRefs(r, counts, &short)
	b := s.authRebaseCountRefs(r, counts, &full)
	if a == nil || b == nil || a.Error() != b.Error() || len(counts) != 0 {
		t.Fatalf("representation check changed with projection: %v / %v", a, b)
	}
}
