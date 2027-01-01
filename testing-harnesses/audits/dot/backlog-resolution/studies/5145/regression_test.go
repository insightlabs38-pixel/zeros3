package main

import (
	"bytes"
	"io"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"testing"
)

func TestPackBudgetArithmetic5145(t *testing.T) {
	vals := []int64{0, 1, 2, 1 << 20, math.MaxInt64 / 2, math.MaxInt64/2 + 1, math.MaxInt64 - 1, math.MaxInt64}
	m := big.NewInt(math.MaxInt64)
	bound := func(x *big.Int) int64 {
		if x.Cmp(m) > 0 {
			return math.MaxInt64
		}
		return x.Int64()
	}
	for _, a := range vals {
		for _, b := range vals {
			if x := packBudgetAdd(a, b); x != bound(new(big.Int).Add(big.NewInt(a), big.NewInt(b))) {
				t.Fatal("sum", a, b, x)
			}
			if x := packBudgetMul(a, b); x != bound(new(big.Int).Mul(big.NewInt(a), big.NewInt(b))) {
				t.Fatal("product", a, b, x)
			}
			if b > 0 {
				q := new(big.Int).Add(big.NewInt(a), big.NewInt(b-1))
				q.Quo(q, big.NewInt(b))
				if x := packCeilCount(a, b); x != q.Int64() {
					t.Fatal("ceil", a, b, x, q)
				}
			}
		}
	}
	batches, deferred := planPackBatches([]compactCandidate{{size: math.MaxInt64 - 1024}, {size: 2048}}, math.MaxInt64, math.MaxInt64/2)
	if len(batches) != 1 || len(batches[0]) != 2 || len(deferred) != 0 {
		t.Fatal("overflowed batching", len(batches), len(deferred))
	}
	small := []compactCandidate{{size: 64}, {size: 128}, {size: 256}}
	a, b := planPackBatches(small, 200, 0)
	if len(a) != 2 || len(a[0]) != 2 || len(a[1]) != 1 || len(b) != 0 {
		t.Fatal("ordinary batching", a, b)
	}
}
func TestNativeLargePackTargetEstimate5145(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := t.TempDir()
	s, e := OpenStore(d)
	must(e)
	must(s.CreateBucket("source-fixture"))
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5145"), "owner247/zeros3.go"))
	must(e)
	body := make([]byte, 4<<20)
	_, e = io.ReadFull(f, body)
	must(e)
	must(f.Close())
	_, e = s.PutObject("source-fixture", "actual.go", body, "text/plain", nil)
	must(e)
	s.sealSegments()
	must(s.Close())
	for _, target := range []int64{1 << 20, math.MaxInt64 >> 20 << 20, math.MaxInt64} {
		r, e := repackStore(d, repackOptions{TargetBytes: target, MaxLivePercent: 100, MaxSourcePacks: 64, DryRun: true, Compress: true, Recompress: true, Prefix: body[:32]})
		must(e)
		if r.RecordsCopied == 0 || r.BytesRead <= 0 || r.BytesWritten <= 0 || r.PacksWritten <= 0 {
			t.Fatal("nontrivial repack estimate", r)
		}
		if target > 1<<20 && r.PacksWritten != 1 {
			t.Fatal("one representable large target", target, r.PacksWritten, r.BytesWritten)
		}
		t.Logf("target=%d actual_records=%d read=%d estimate_bytes=%d estimate_packs=%d", target, r.RecordsCopied, r.BytesRead, r.BytesWritten, r.PacksWritten)
	}
	s, e = OpenStore(d)
	must(e)
	defer s.Close()
	_, got, e := s.GetObject("source-fixture", "actual.go")
	must(e)
	if !bytes.Equal(got, body) {
		t.Fatal("source altered")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
