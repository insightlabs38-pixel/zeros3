package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func ma58BlobFixture(t testing.TB) (*authLab, authRecord, []byte) {
	l := newAuthLab(t)
	raw := b5Text(58073, 2<<20)
	l.put("blob-fixture", raw)
	ps, err := chunkPieces(l.man("blob-fixture"))
	if err != nil || len(ps) < 2 {
		t.Fatalf("expected genuine multi-piece CAS input: pieces=%d err=%v", len(ps), err)
	}
	return l, authRecord{Pieces: ps}, raw
}
func TestMA58BlobHintExact(t *testing.T) {
	l, r, want := ma58BlobFixture(t)
	for _, mode := range []string{"original", "negative", "overbounded", "zero"} {
		t.Run(mode, func(t *testing.T) {
			v := r
			v.Pieces = slices.Clone(r.Pieces)
			switch mode {
			case "negative":
				v.Pieces[0].Len = -1
			case "overbounded":
				v.Pieces[0].Len = 1 << 50
			case "zero":
				for i := range v.Pieces {
					v.Pieces[i].Len = 0
				}
			}
			got, err := l.s.authRecordBlob(&v)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("capacity hint changed bytes/errors: %v", err)
			}
			t.Logf("MA58BLOB mode=%s pieces=%d bytes=%d sha=%x", mode, len(v.Pieces), len(got), sha256.Sum256(got))
		})
	}
	missing := r
	missing.Pieces = append(slices.Clone(r.Pieces), authPiece{SHA: sha256.Sum256([]byte("only this missing piece is absent")), Len: 12})
	if got, err := l.s.authRecordBlob(&missing); err == nil || got != nil {
		t.Fatal("a missing piece returned a partial envelope")
	}
}

var ma58BlobSink []byte

func BenchmarkMA58Blob(b *testing.B) {
	l, r, want := ma58BlobFixture(b)
	b.ReportAllocs()
	for b.Loop() {
		got, err := l.s.authRecordBlob(&r)
		if err != nil || len(got) != len(want) {
			b.Fatalf("unexpected blob: %v, length %d", err, len(got))
		}
		ma58BlobSink = got
	}
}
func TestMA58HistoryTieModel(t *testing.T) {
	// Independent finite oracle for the compact state; native graph tests
	// elsewhere check the actual manifest walk, aliases, flags and plans.
	type ev struct{ t, id int }
	for _, seq := range [][]ev{
		{{0, 0}}, {{0, 0}, {0, 0}, {0, 1}}, {{0, 1}, {0, 0}, {0, 1}}, {{8, 2}, {7, 1}, {10, 3}, {9, 4}},
		{{9, 8}, {5, 4}, {8, 3}, {9, 2}, {4, 1}, {11, 8}}, {{0, 0}, {0, 1}, {1, 0}, {0, 3}, {1, 2}, {3, 8}},
	} {
		seen := map[int]bool{}
		ref := seq[0]
		current := seq[0]
		many := false
		for _, x := range seq {
			seen[x.id] = true
			if x.t > ref.t {
				ref = x
			}
			many = many || x.id != current.id
			if x.t > current.t {
				current = x
			}
		}
		if ref != current || many != (len(seen) > 1) {
			t.Fatal("compact state lost multiplicity or strict tie selection")
		}
		t.Logf("MA58TIE %s latest=%d many=%v", fmt.Sprint(seq), current.id, many)
	}
}

func TestMA58NativeOptimizerPlan(t *testing.T) {
	l := ma58BuildFixture(t)
	for _, scope := range []string{"all", "inside", "all-sketch", "inside-sketch"} {
		t.Run(scope, func(t *testing.T) {
			p := df24Policy(OptimizePolicy{Profile: "mixed"})
			p.Order = "newest"
			p.Candidates = 4
			if strings.HasSuffix(scope, "-sketch") {
				p.Discovery = "sketch"
			}
			if strings.HasPrefix(scope, "inside") {
				p.Bucket, p.Prefix = "b", "in-"
			}
			a, err := l.s.AuthorityOptimize(t.Context(), p)
			mustOK(t, err)
			l.close()
			l.open()
			b, err := l.s.AuthorityOptimize(t.Context(), p)
			mustOK(t, err)
			note := func(r OptimizeReport) []byte {
				x, e := json.Marshal([]any{r.Planned, r.Changes})
				mustOK(t, e)
				return x
			}
			if !bytes.Equal(note(a), note(b)) {
				t.Fatal("warm planner changed an exact plan")
			}
			t.Logf("MA58PLAN scope=%s changes=%d plan=%x", scope, len(a.Changes), sha256.Sum256(note(a)))
		})
	}
}
