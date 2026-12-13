package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
)

func TestMA2488CleanIdenticalAndNearProofReports(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := verifyWholeReuseBudget
	defer func() { verifyWholeReuseBudget = old }()
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	seed := b4Body(2488, 768<<10)
	for i := range 16 {
		d := seed
		if i >= 8 {
			d = bytes.Clone(seed)
			copy(d[(i-8)*16384:], b4Body(24880+i, 11))
		}
		_, e = s.PutObject("b", fmt.Sprintf("k-%02d", i), d, "application/octet-stream", nil)
		mustOK(t, e)
	}
	var want []byte
	for _, workers := range []string{"1", "4"} {
		t.Setenv("ZEROS3_MAINT_WORKERS", workers)
		for _, b := range []int64{0, 96 << 10, 64 << 20} {
			verifyWholeReuseBudget = b
			p, e := s.Verify(true)
			mustOK(t, e)
			if !p.OK() || p.CurrentRootCount != 16 {
				t.Fatalf("bad verify: %+v", p)
			}
			r, e := json.Marshal(p)
			mustOK(t, e)
			if want == nil {
				want = r
			} else if !bytes.Equal(want, r) {
				t.Fatal("verification differs across worker/reuse settings")
			}
		}
	}
}
