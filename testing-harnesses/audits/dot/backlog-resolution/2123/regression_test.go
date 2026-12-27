package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBacklogHistoricalArrayPromise2123(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	legacy := "/tmp/zs-resume/studies/2122"
	var receipt struct {
		Store, Series string
		Generation    uint64
	}
	b, e := os.ReadFile(filepath.Join(legacy, "legacy-receipt.json"))
	must(e)
	must(json.Unmarshal(b, &receipt))
	var old ExperimentRecord
	b, e = os.ReadFile(filepath.Join(legacy, "legacy-record.json"))
	must(e)
	must(json.Unmarshal(b, &old))
	// Each normal/race test starts from the exact same real original native
	// record, roots and files; never edits the historical source store.
	dir := t.TempDir()
	must(os.CopyFS(dir, os.DirFS(receipt.Store)))
	s, e := OpenStore(dir)
	must(e)
	defer s.Close()
	before, e := s.ExperimentAt(receipt.Series, receipt.Generation)
	must(e)
	lhs, _ := json.Marshal(&before.ExperimentRecord)
	rhs, _ := json.Marshal(&old)
	if !bytes.Equal(lhs, rhs) {
		t.Fatal("actual historical record identity")
	}
	var oldV3 *ExperimentPart
	for i, p := range old.Parts {
		meta, data, problem := s.stockExpCheckPart2123(&old, &p, true)
		t.Logf("actual uncorrected upgrade member=%s metadata=%s data=%s problem=%q", p.Member, meta, data, problem)
		if p.Member == "v3" {
			oldV3 = &old.Parts[i]
			if data == "verified" {
				t.Fatal("actual historical regression not reproduced")
			}
		} else if data != "verified" {
			t.Fatal("unexpected encoded-only v2 baseline change", p.Member, data)
		}
	}
	if oldV3 == nil {
		t.Fatal("historical v3 role")
	}
	x, e := s.ExperimentShow(receipt.Series, receipt.Generation, true)
	must(e)
	for _, a := range x.Available {
		if !a.Ready || a.Data != "verified" {
			t.Fatal("historical promised scope not verified", a)
		}
	}
	original, _ := json.Marshal(&x.ExperimentRecord)
	if !bytes.Equal(original, rhs) {
		t.Fatal("historical record rewritten")
	}
	// A false recorded promise must still fail; no copying expected digest.
	wrong := *oldV3
	wrong.Arrays = slices.Clone(oldV3.Arrays)
	for i := range wrong.Arrays {
		if wrong.Arrays[i].Elements != "" {
			wrong.Arrays[i].Elements = strings.Repeat("0", 64)
			break
		}
	}
	wrong.Logical = expLogical(&wrong)
	_, data, _ := s.expCheckPart(&old, &wrong, true)
	if data == "verified" {
		t.Fatal("wrong recorded semantic promise accepted")
	}
	wrong = *oldV3
	wrong.Physical = strings.Repeat("0", 64)
	_, data, _ = s.expCheckPart(&old, &wrong, true)
	if data == "verified" {
		t.Fatal("wrong physical promise accepted")
	}
	rec, e := s.ExperimentRestore(receipt.Series, receipt.Generation, filepath.Join(t.TempDir(), "restored"), false)
	must(e)
	if !rec.Recovered {
		t.Fatal("historical native restore")
	}
	// A new current capsule explicitly records the now-supported meanings.
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "new-array-capsule", Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "v3", Role: "array"}}}, Members: []CaptureMember{{Name: "v3", Kind: "tree", ID: oldV3.Tree}}}
	c, e := s.CaptureTake(req, nil)
	must(e)
	newer, e := s.ExperimentShow(req.Series, c.Generation, true)
	must(e)
	if len(newer.Parts) != 1 || len(newer.Parts[0].Arrays) != 6 {
		t.Fatal("new native semantic coverage")
	}
	var fixture struct {
		Arrays map[string]struct {
			Logical string `json:"logical_sha256"`
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2105/fixture.json")
	must(e)
	must(json.Unmarshal(b, &fixture))
	for _, a := range newer.Parts[0].Arrays {
		if q, ok := fixture.Arrays[a.Path]; ok {
			if a.Elements != q.Logical {
				t.Fatal("new actual externally expected semantics", a.Path)
			}
		} else if a.Elements == "" {
			t.Fatal("new known plain semantic digest missing")
		}
	}
	for _, a := range newer.Available {
		if !a.Ready || a.Data != "verified" {
			t.Fatal("new capsule not verified", a)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual original native mixed capsule verified unchanged and restored; new native capsule now records six semantic digests; wrong promised semantic/physical controls rejected")
}
