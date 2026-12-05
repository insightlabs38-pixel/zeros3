package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA54StreamGateBoundary(t *testing.T) {
	for _, n := range []int{0, 16383, 16384, 16385} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			r, plain := ma54Tail(t, dir, n)
			var ref bytes.Buffer
			mustOK(t, writeAuthSimilarityRun(&ref, r.Generation, plain))
			mustOK(t, compactAuthSimilarityTail(dir, &r, authSimilarityPostingBatch))
			d := r.Runs[0]
			if len(r.Runs) != 1 || d.SHA256 != fmt.Sprintf("%x", sha256.Sum256(ref.Bytes())) || int(d.Postings) != len(plain) {
				t.Fatalf("threshold compaction output changed: input=%d descriptor=%+v", n, d)
			}
			t.Logf("MA54GATE window=%d count=%d output=%s", n, d.Postings, d.SHA256)
		})
	}
}
