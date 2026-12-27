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

func TestBacklogNativeV2CapsuleSemantics2126(t *testing.T) {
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
	var oldV2 *ExperimentPart
	for i, p := range old.Parts {
		meta, data, problem := s.stockExpCheckPart2126(&old, &p, true)
		t.Logf("actual unprojected upgraded semantic verification %s metadata=%s data=%s problem=%q", p.Member, meta, data, problem)
		if p.Member == "v2" {
			oldV2 = &old.Parts[i]
			if data == "verified" {
				t.Fatal("actual v2 expanded promise mismatch not reproduced")
			}
		} else if data != "verified" {
			t.Fatal("unexpected old v3 mismatch", data)
		}
	}
	if oldV2 == nil {
		t.Fatal("old v2 role")
	}
	x, e := s.ExperimentShow(receipt.Series, receipt.Generation, true)
	must(e)
	for _, a := range x.Available {
		if !a.Ready || a.Data != "verified" {
			t.Fatal("old exact promise not verified", a)
		}
	}
	original, _ := json.Marshal(&x.ExperimentRecord)
	if !bytes.Equal(original, rhs) {
		t.Fatal("old record rewritten")
	}
	wrong := *oldV2
	wrong.Physical = strings.Repeat("0", 64)
	_, data, _ := s.expCheckPart(&old, &wrong, true)
	if data == "verified" {
		t.Fatal("wrong physical claim accepted")
	}
	rec, e := s.ExperimentRestore(receipt.Series, receipt.Generation, filepath.Join(t.TempDir(), "old-restored"), false)
	must(e)
	if !rec.Recovered {
		t.Fatal("historical recovery")
	}
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "new-v2-semantic", Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "v2", Role: "array"}}}, Members: []CaptureMember{{Name: "v2", Kind: "tree", ID: oldV2.Tree}}}
	c, e := s.CaptureTake(req, nil)
	must(e)
	newer, e := s.ExperimentShow(req.Series, c.Generation, true)
	must(e)
	if len(newer.Parts) != 1 || len(newer.Parts[0].Arrays) != 16 {
		t.Fatal("new native v2 role count")
	}
	var fixture struct {
		Arrays map[string]struct {
			Supported bool
			Logical   string `json:"logical_sha256"`
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2110/fixture.json")
	must(e)
	must(json.Unmarshal(b, &fixture))
	count := 0
	for _, a := range newer.Parts[0].Arrays {
		q, ok := fixture.Arrays[a.Path]
		if !ok {
			t.Fatal("actual path", a.Path)
		}
		if a.Format != "zarr2" {
			t.Fatal("wrong format")
		}
		if q.Supported {
			if a.Elements != q.Logical {
				t.Fatal("new actual externally expected v2 semantics", a.Path, a.Elements, q.Logical)
			}
			count++
		} else if a.Elements != "" {
			t.Fatal("opaque legacy codec given claims", a.Path)
		}
	}
	if count != 10 {
		t.Fatal("actual semantic coverage", count)
	}
	for _, a := range newer.Available {
		if !a.Ready || a.Data != "verified" {
			t.Fatal("new v2 capsule not verified", a)
		}
	}
	wrong = newer.Parts[0]
	wrong.Arrays = slices.Clone(wrong.Arrays)
	for i := range wrong.Arrays {
		if wrong.Arrays[i].Elements != "" {
			wrong.Arrays[i].Elements = strings.Repeat("0", 64)
			break
		}
	}
	wrong.Logical = expLogical(&wrong)
	_, data, _ = s.expCheckPart(&newer.ExperimentRecord, &wrong, true)
	if data == "verified" {
		t.Fatal("wrong new recorded v2 semantic claim accepted")
	}
	rec, e = s.ExperimentRestore(req.Series, c.Generation, filepath.Join(t.TempDir(), "new-restored"), false)
	must(e)
	if !rec.Recovered {
		t.Fatal("new v2 capsule recovery")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual historical encoded-only v2 record verified unchanged/recovered; new native capsule10 external expected semantic claims/6 opaque, wrong claimed semantic rejected")
}
