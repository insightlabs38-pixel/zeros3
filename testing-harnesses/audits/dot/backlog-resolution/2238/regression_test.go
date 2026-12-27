package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogVersionedOCIZstdProvenance2238(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	legacy := "/tmp/zs-resume/studies/2237"
	var receipt struct {
		Store, Series, Image, Material string
		Generation                     uint64
	}
	b, e := os.ReadFile(filepath.Join(legacy, "legacy-receipt.json"))
	must(e)
	must(json.Unmarshal(b, &receipt))
	b, e = os.ReadFile(filepath.Join(legacy, "legacy-record.json"))
	must(e)
	var original ExperimentRecord
	must(json.Unmarshal(b, &original))
	want, _ := json.Marshal(&original)
	dir := t.TempDir()
	must(os.CopyFS(dir, os.DirFS(receipt.Store)))
	s, e := OpenStore(dir)
	must(e)
	defer s.Close()
	verify := func(series string, g uint64, mode uint8, status string, found int) *ExperimentResult {
		v, e := s.ExperimentShow(series, g, true)
		must(e)
		for _, a := range v.Available {
			if !a.Ready || a.Data != "verified" {
				t.Fatal("native provenance verification", a)
			}
		}
		var p *ExpProvenance
		for _, x := range v.Parts {
			if x.Member == "image" {
				p = x.Provenance
				break
			}
		}
		if p == nil || p.LayerScan != mode || len(p.Materials) != 1 || p.Materials[0].Files != 2 || p.Materials[0].Found != found || p.Materials[0].Check != status {
			t.Fatal("recorded exact scope", p)
		}
		return v
	}
	old := verify(receipt.Series, receipt.Generation, 0, "unchecked", 0)
	got, _ := json.Marshal(&old.ExperimentRecord)
	if !bytes.Equal(got, want) {
		t.Fatal("historical record changed")
	}
	ox, e := s.ExperimentExportLayout(receipt.Series, receipt.Generation, filepath.Join(t.TempDir(), "old"))
	must(e)
	if !ox.Recovered {
		t.Fatal("historical export")
	}
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "current-zstd-provenance", Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "material", Role: "data"}, {Member: "image", Role: "image", From: []string{"material"}, Builder: "actual qualified fixture"}}}, Members: []CaptureMember{{Name: "material", Kind: "tree", ID: receipt.Material}, {Name: "image", Kind: "tree", ID: receipt.Image}}}
	c, e := s.CaptureTake(req, nil)
	must(e)
	newer := verify(req.Series, c.Generation, 2, "contained", 2)
	path := filepath.Join(t.TempDir(), "new")
	ex, e := s.ExperimentExportLayout(req.Series, c.Generation, path)
	must(e)
	if !ex.Recovered {
		t.Fatal("new native export")
	}
	rs, e := s.ExperimentRestore(req.Series, c.Generation, filepath.Join(t.TempDir(), "restored"), false)
	must(e)
	if !rs.Recovered {
		t.Fatal("new native restore")
	}
	body, e := json.Marshal(&newer.ExperimentRecord)
	must(e)
	for _, mode := range []uint8{0, 3} {
		var wrong ExperimentRecord
		must(json.Unmarshal(body, &wrong))
		for _, p := range wrong.Parts {
			if p.Member == "image" {
				p.Provenance.LayerScan = mode
			}
		}
		if _, ok := ExperimentCheckDir(&wrong, path); ok {
			t.Fatal("wrong semantic layer-scan accepted", mode)
		}
	}
	var wrong ExperimentRecord
	must(json.Unmarshal(body, &wrong))
	for _, p := range wrong.Parts {
		if p.Member == "image" {
			p.Provenance.Materials[0].Found = 1
		}
	}
	if _, ok := ExperimentCheckDir(&wrong, path); ok {
		t.Fatal("incorrect material count accepted")
	}
	verify(receipt.Series, receipt.Generation, 0, "unchecked", 0)
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("actual historical %s@%d unchanged old unchecked, new native %s@%d explicit v2 contained two exact files", receipt.Series, receipt.Generation, req.Series, c.Generation)
}
