package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func lr47Disk(path string) (stored, allocated int64) {
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return nil
		}
		stat, e := d.Info()
		if e == nil && stat.Mode().IsRegular() {
			stored += stat.Size()
			if sys, ok := stat.Sys().(*syscall.Stat_t); ok {
				allocated += sys.Blocks * 512
			}
		}
		return nil
	})
	return
}

func TestLR47AppliedArchiveTrial(t *testing.T) {
	contents, e := os.ReadFile(os.Getenv("LR47_CONFIG"))
	if e != nil {
		t.Fatal(e)
	}
	var cfg lr47Spec
	if e = json.Unmarshal(contents, &cfg); e != nil {
		t.Fatal(e)
	}
	dir := os.Getenv("LR47_CORPUS")
	for _, q := range []struct {
		from, to, cohort string
		rank             int
	}{
		{"ra", "rc", "rl-adjacent-1", 4},
		{"rc", "rb", "rl-adjacent-2", 1},
		{"ra", "rd", "rl-wide", 1},
	} {
		p := lr47Read(t, dir, cfg, q.from, q.to, q.cohort, "large")[0]
		wholeBase, _ := lr47ST(p, p.l)
		wholeTarget, off := lr47ST(p, p.r)
		pred := ncNumcoreLowRankFit(p.d, []int64{int64(p.m), int64(p.n)}, q.rank, 2, ncNumcoreBase{DT: p.d, Data: p.l}, p.r, 2, 1)
		baseID := ncNumcoreID(sha256.Sum256(wholeBase))
		for _, mode := range []string{"stock", "compact-factor"} {
			prefix := t.TempDir()
			s, e := OpenStore(prefix)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			if e = lr47Put(s, "native/base.safetensors", wholeBase); e != nil {
				t.Fatal(e)
			}
			if e = lr47Put(s, "native/target.safetensors", wholeTarget); e != nil {
				t.Fatal(e)
			}
			save := lr47AuthorityPlan
			if mode == "compact-factor" {
				lr47AuthorityPlan = func(enc *ncNumcore_encoder, ti int, t0 *ncNumcoreTensor, pl *ncNumcore_tplan) (*ncNumcore_tplan, error) {
					if ti == 0 && t0.Name == p.name && t0.Len == int64(len(p.r)) && t0.Cols == int64(p.n) && pl != nil && pl.ref != nil && enc.bases[pl.ref.Slot].ID == baseID {
						y := *pl
						y.p = pred
						return &y, nil
					}
					return pl, nil
				}
			}
			pol := AuthPolicy{MinSaving: 0.01, MaxDepth: 2, MaxBases: 1, MaxReadAmp: -1, AllowDelta: true, Apply: true, CompactNumericBases: true, Order: "oldest", Workers: 1}
			plan, e := s.AuthorityMigrate(pol)
			lr47AuthorityPlan = save
			if e != nil {
				t.Fatal(e)
			}
			s.Close()
			if _, e = gcCollect(prefix, true); e != nil {
				t.Fatal(e)
			}
			if _, e = repackStore(prefix, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true}); e != nil {
				t.Fatal(e)
			}
			compact := defaultCompactOptions()
			compact.MinBytes = 1
			if _, e = compactStore(prefix, compact); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(prefix)
			if e != nil {
				t.Fatal(e)
			}
			check, e := s.Verify(true)
			if e != nil || !check.OK() {
				t.Fatalf("applied verify %v %v", e, check.Issues)
			}
			rec, e := s.authLoad(sha256.Sum256(wholeTarget))
			if e != nil || rec == nil {
				t.Fatalf("no native authority record %s/%s %v %+v", q.cohort, mode, e, plan.Plans)
			}
			c := s.newAuthCtx()
			c.cc = nil
			body, _, e := c.body(rec.SHA, rec.Size, 1)
			if e != nil {
				t.Fatal(e)
			}
			z, ok := body.(*authZN7Body)
			if !ok {
				t.Fatalf("selected form %T, want ZN7 %s/%s", body, q.cohort, mode)
			}
			obj := z.obj
			factor := 0
			if obj.T[0].P != nil {
				factor = len(obj.T[0].P.Marshal())
			}
			if (mode == "compact-factor" && factor < 1) || (mode == "stock" && factor != 0) {
				t.Fatal("plan not selected", q.cohort, mode, factor)
			}
			creds := Credentials{AccessKeyID: "lr47-local-test", SecretAccessKey: "lr47-fixture-only"}
			server := NewServer(s, creds, "us-east-1")
			signed := func(rangeValue string, want []byte, status int) {
				t.Helper()
				request := httptest.NewRequest("GET", "/b/native/target.safetensors", nil)
				if rangeValue != "" {
					request.Header.Set("Range", rangeValue)
				}
				if err := signSigV4Request(request, creds, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); err != nil {
					t.Fatal(err)
				}
				receipt := httptest.NewRecorder()
				server.ServeHTTP(receipt, request)
				if receipt.Code != status || !bytes.Equal(receipt.Body.Bytes(), want) {
					t.Fatalf("signed reopen read: status %d want %d; bytes=%d want=%d diag=%q", receipt.Code, status, receipt.Body.Len(), len(want), receipt.Body.String()[:min(receipt.Body.Len(), 300)])
				}
			}
			signed("", wholeTarget, http.StatusOK)
			for _, i := range []int{0, off, off + 100, off + len(p.r)/4, len(wholeTarget) - 4096} {
				n := min(4096, len(wholeTarget)-i)
				dest := make([]byte, n)
				if _, e = io.ReadFull(io.NewSectionReader(body, int64(i), int64(n)), dest); e != nil || !bytes.Equal(dest, wholeTarget[i:i+n]) {
					t.Fatal("post-reclaim range", i, e)
				}
				signed(fmt.Sprintf("bytes=%d-%d", i, i+n-1), wholeTarget[i:i+n], http.StatusPartialContent)
			}
			actual, allocated := lr47Disk(prefix)
			fmt.Printf("lr47-store cohort=%s mode=%s factor=%d zin7=%d fileBytes=%d allocatedBytes=%d pieceBytes=%d pieceReads=%d actualRows=%d signedReads=6\n",
				q.cohort, mode, factor, obj.size, actual, allocated, c.st.pieceBytes.Load(), c.st.pieceReads.Load(), p.m)
			s.Close()
		}
	}
}
