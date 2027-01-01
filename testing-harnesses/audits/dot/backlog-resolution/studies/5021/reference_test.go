package main

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestDeriveTarMemberScratch5021(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_TAR4977")
	type arm struct {
		name      string
		candidate bool
		scratch   bool
		s         *Store
		series    string
	}
	arms := []arm{{name: "stock"}, {name: "old-reuse", candidate: true}, {name: "scratch-reuse", candidate: true, scratch: true}}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for i := range arms {
		s, e := OpenStore(t.TempDir())
		must(e)
		arms[i].s = s
		defer s.Close()
		must(s.CreateBucket("lab"))
	}
	recipe := &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "rel", Bucket: "lab", Prefix: "in"}}, Steps: []DeriveStep{{Input: "rel", Op: "unpack", To: "out", Strip: 1}}}
	for gen, v := range []string{"3.12.6", "3.12.7", "3.12.8"} {
		b, e := os.ReadFile(filepath.Join(root, "Python-"+v+".tar.gz"))
		must(e)
		var counts [3][3]int64
		for k := 0; k < 3; k++ {
			i := (k + gen) % 3
			a := &arms[i]
			deriveTarReuse4977 = a.candidate
			deriveTarScratch5021 = a.scratch
			_, e = a.s.PutObject("lab", "in/python.tar.gz", b, "", nil)
			must(e)
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			t0 := time.Now()
			result, e := a.s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.series, New: a.series == "", Recipe: recipe, Operation: newUUIDv7()})
			must(e)
			elapsed := time.Since(t0)
			runtime.ReadMemStats(&after)
			a.series = result.Series
			verify, e := a.s.DeriveVerify(a.series, result.Generation)
			must(e)
			if !verify.OK {
				t.Fatalf("verify %s %s: %+v", a.name, v, verify)
			}
			counts[i] = [3]int64{result.Output.Files, result.Output.Dirs, result.Output.Bytes}
			if i == 0 && result.Work.MembersReused != 0 {
				t.Fatal("stock reused unexpected member")
			}
			if i != 0 && gen > 0 && result.Work.MembersReused == 0 {
				t.Fatal("candidate did not reuse")
			}
			t.Logf("release=%s arm=%s source_sha=%x output=%v work=%+v wall_ms=%d total_alloc=%d verified=true", v, a.name, sha256.Sum256(b), counts[i], result.Work, elapsed.Milliseconds(), after.TotalAlloc-before.TotalAlloc)
		}
		if counts[0] != counts[1] || counts[0] != counts[2] {
			t.Fatal("output counts differ", counts)
		}
	}
	defer func() { deriveTarReuse4977 = false; deriveTarScratch5021 = false }()
}
