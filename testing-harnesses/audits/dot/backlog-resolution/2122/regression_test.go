package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogProduceHistoricalArrayCapsule2122(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2122"
	storeDir, e := os.MkdirTemp(dir, "legacy-store-")
	must(e)
	s, e := OpenStore(storeDir)
	must(e)
	defer s.Close()
	ctx := context.Background()
	v3, e := s.ArrayImportDir(ctx, filepath.Join(dir, "mixed-v3"), "", "")
	must(e)
	v2, e := s.ArrayImportDir(ctx, "/tmp/zs-resume/studies/2110/v2", "", "")
	must(e)
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "legacy-array-capsule", Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "v3", Role: "array"}, {Member: "v2", Role: "array"}}}, Members: []CaptureMember{{Name: "v3", Kind: "tree", ID: v3.Tree}, {Name: "v2", Kind: "tree", ID: v2.Tree}}}
	c, e := s.CaptureTake(req, nil)
	must(e)
	x, e := s.ExperimentShow(req.Series, c.Generation, true)
	must(e)
	for _, a := range x.Available {
		if !a.Ready {
			t.Fatal("actual historical baseline not ready", a)
		}
	}
	for _, p := range x.Parts {
		known, opaque := 0, 0
		for _, a := range p.Arrays {
			if a.Elements == "" {
				opaque++
			} else {
				known++
			}
		}
		if p.Member == "v3" && (known != 1 || opaque != 5) || p.Member == "v2" && (known != 0 || opaque != 16) {
			t.Fatalf("historical promise coverage %s known%d opaque%d", p.Member, known, opaque)
		}
		t.Logf("actual old native capsule %s arrays=%d semantic=%d encoded-only=%d physical=%s logical=%s", p.Member, len(p.Arrays), known, opaque, p.Physical, p.Logical)
	}
	r, e := json.MarshalIndent(&x.ExperimentRecord, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(dir, "legacy-record.json"), r, 0600))
	receipt := struct {
		Store, Series string
		Generation    uint64
	}{storeDir, req.Series, c.Generation}
	b, e := json.MarshalIndent(receipt, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(dir, "legacy-receipt.json"), b, 0600))
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual original native capsule series=%s generation=%d", req.Series, c.Generation)
}
