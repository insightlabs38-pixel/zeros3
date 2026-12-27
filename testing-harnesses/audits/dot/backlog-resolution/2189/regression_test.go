package main

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeBoundedSemanticMerkle2189(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := "/tmp/zs-resume/studies/2189"
	raw, e := os.ReadFile(d + "/fixture.json")
	must(e)
	var fixture []struct {
		Name, Root, SHA256 string
		Logical, Pages     int64
	}
	must(json.Unmarshal(raw, &fixture))
	if len(fixture) != 13 {
		t.Fatal("actual fixture inventory", len(fixture))
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	g, e := s.ArrayImportDir(ctx, d+"/actual", "", "")
	must(e)
	for _, q := range fixture {
		t.Run(q.Name, func(t *testing.T) {
			start := time.Now()
			r, e := s.ArrayCheckMerkle(g.Tree, g.Generation, q.Name, false)
			must(e)
			if r.Damaged != 0 || len(r.Arrays) != 1 {
				t.Fatal(r)
			}
			a := r.Arrays[0]
			if a.Opaque != "" || a.MerkleScheme != "Z3SM1" || a.MerkleRoot != q.Root || a.MerklePages != q.Pages || a.Digest != "" {
				t.Fatal("actual independent semantic root", a, q)
			}
			if q.Name == "dense-spill" && a.MerkleSpoolBytes == 0 {
				t.Fatal("wide dense slab didn't exercise bounded spill")
			}
			if q.Name == "huge-raw3" && a.MerkleSpoolBytes != 0 {
				t.Fatal("huge sparse logical fill should not spill")
			}
			if q.Name == "dense-spill" {
				ordinary, e := s.ArrayCheck(g.Tree, g.Generation, q.Name, true)
				must(e)
				if ordinary.Damaged != 0 || ordinary.Arrays[0].Digest != q.SHA256 || ordinary.Arrays[0].MerkleRoot != "" {
					t.Fatal("legacy whole SHA changed", ordinary)
				}
			}
			t.Logf("actual native semantic Merkle %s logical=%d physical files=%d pages=%d spool-write=%d root=%s elapsed=%v", q.Name, q.Logical, a.Files, a.MerklePages, a.MerkleSpoolBytes, a.MerkleRoot, time.Since(start))
		})
	}
	// Native operation path used by both local and signed CLI, mode explicit.
	q := url.Values{"tree": {g.Tree}, "generation": {fmtGen2189(g.Generation)}, "path": {"plain"}, "merkle": {"1"}}
	v, e := s.arrayOp(ctx, nil, "GET check", q.Encode(), nil)
	must(e)
	r, ok := v.(*ArrayCheckResult)
	if !ok || r.Arrays[0].MerkleScheme != "Z3SM1" || r.Arrays[0].Digest != "" {
		t.Fatal("native operation mode", v)
	}
	legacy, e := s.ArrayCheck(g.Tree, g.Generation, "plain", true)
	must(e)
	if legacy.Arrays[0].Digest != "cc5279d7102d74ed22a07918b0711a3e92fa13f93ac9ebcabeec5d3f2341e013" || legacy.Arrays[0].MerkleRoot != "" {
		t.Fatal("existing commitment contract", legacy)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
func fmtGen2189(n uint64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n != 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
