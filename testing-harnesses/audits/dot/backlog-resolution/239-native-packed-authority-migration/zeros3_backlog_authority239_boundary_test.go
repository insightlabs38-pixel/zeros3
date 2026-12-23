package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Deterministic context boundary for a local disposable staging operation.
type auth239CancelAfter struct {
	context.Context
	n int
}

func (c *auth239CancelAfter) Err() error {
	c.n--
	if c.n <= 0 {
		return context.Canceled
	}
	return nil
}
func TestBacklogAuthority239StageBoundaries(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_239_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	raw = raw[:2<<20]
	blob, _, e := xdEncodeOps(nil, []xdOp{{base: -1, lit: raw, n: int64(len(raw))}}, raw, 128<<10)
	if e != nil {
		t.Fatal(e)
	}
	if len(blob) < 512<<10 {
		t.Fatal("fixture not in packed lane")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	want := authPieceEnds(blob)
	empty := func() {
		off := 0
		for _, end := range want {
			sum := sha256.Sum256(blob[off:end])
			off = end
			if _, e := s.casStat(sum); !os.IsNotExist(e) {
				t.Fatal("uncommitted small packed stage remained visible", e)
			}
		}
	}
	for _, n := range []int{1, 9} {
		done := s.beginOp()
		ps, e := s.authWriteMigrationPieces(&auth239CancelAfter{Context: t.Context(), n: n}, blob)
		done()
		if !errors.Is(e, context.Canceled) || len(ps) != 0 {
			t.Fatal(n, e, len(ps))
		}
		empty()
	}
	failure := errors.New("local staging failure")
	authFault = func(p string) error {
		if p == "pieces-write" {
			return failure
		}
		return nil
	}
	done := s.beginOp()
	ps, e := s.authWriteMigrationPieces(t.Context(), blob)
	done()
	authFault = nil
	if !errors.Is(e, failure) || len(ps) != 0 {
		t.Fatal(e, len(ps))
	}
	empty()
	done = s.beginOp()
	ps, e = s.authWriteMigrationPieces(t.Context(), blob)
	done()
	if e != nil || len(ps) != len(want) {
		t.Fatal(e, len(ps))
	}
	off := 0
	for i, p := range ps {
		end := want[i]
		q, e := s.casRead(p.SHA)
		if e != nil || !bytes.Equal(q, blob[off:end]) || p.Len != int64(end-off) {
			t.Fatal("retry piece", e)
		}
		if _, ok := s.packLookup(p.SHA); !ok {
			t.Fatal("expected packed placement")
		}
		off = end
	}
	if off != len(blob) {
		t.Fatal("coverage")
	}
}
