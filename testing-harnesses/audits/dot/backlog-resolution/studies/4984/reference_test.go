package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestExperimentStatementSet4984(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	parent := os.Getenv("ZS_BACKLOG_ROOT4984")
	out := os.Getenv("ZS_DSSE4984_OUT")
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	create := func(name string, data []byte) *FileTreeRoot {
		r, e := s.FileTreeCreate()
		must(e)
		x, e := s.FileTreeApply(r.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			return fn(1, &FileTreeOp{Op: "put", Path: name, Data: data})
		})
		must(e)
		return x.Root
	}
	source, e := os.ReadFile(filepath.Join(parent, "studies/4972/main.go"))
	must(e)
	binary, e := os.ReadFile("/tmp/zeros3-bgzf-reference4972")
	must(e)
	corpus, e := os.ReadFile(filepath.Join(parent, "studies/4979/out/events.jsonl.gz"))
	must(e)
	report, e := os.ReadFile(filepath.Join(parent, "studies/4982/out/reference.jsonl"))
	must(e)
	src := create("main.go", source)
	program := create("bgzf-reference", binary)
	input := create("events.jsonl.gz", corpus)
	result := create("session-reference.jsonl", report)
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Name: "public-research-fixture", Operation: newUUIDv7(), Experiment: &ExperimentRequest{Roles: []ExperimentRole{
		{Member: "source", Role: "data"}, {Member: "artifact", Role: "data", From: []string{"source"}, Builder: "local go build research reference"},
		{Member: "input", Role: "data"}, {Member: "result", Role: "data", From: []string{"input"}, Builder: "local independent session model"}}}}
	for _, x := range []struct {
		name string
		r    *FileTreeRoot
	}{{"source", src}, {"artifact", program}, {"input", input}, {"result", result}} {
		req.Members = append(req.Members, CaptureMember{Name: x.name, Kind: "tree", ID: x.r.Tree, Generation: x.r.Gen})
	}
	_, e = s.CaptureTake(req, nil)
	must(e)
	x, e := s.ExperimentShow(req.Series, 0, true)
	must(e)
	for _, p := range x.Available {
		if !p.Ready || p.Data != "verified" {
			t.Fatalf("not verified %+v", p)
		}
	}
	export := filepath.Join(out, "capsule")
	r, e := s.ExperimentExportLayout(req.Series, x.Generation, export)
	must(e)
	if !r.Recovered {
		t.Fatalf("export not recovered %+v", r)
	}
	stmts, e := expStatementsOf(&x.ExperimentRecord)
	must(e)
	data, e := os.ReadFile(filepath.Join(export, expStatements))
	must(e)
	if !bytes.Equal(stmts, data) {
		t.Fatal("native statement mismatch")
	}
	if len(bytes.Split(bytes.TrimSuffix(data, []byte{'\n'}), []byte{'\n'})) != 2 {
		t.Fatal("statement count")
	}
	record, e := os.ReadFile(filepath.Join(export, experimentFile))
	must(e)
	// Detached, external caller-required capsule binding, not stored in the capsule.
	receipt := map[string]any{"series": x.Series, "generation": x.Generation, "commitment": x.Capture.Commitment, "record_sha256": fmt.Sprintf("%x", sha256.Sum256(record)), "statements_sha256": fmt.Sprintf("%x", sha256.Sum256(data)), "statements": 2}
	b, e := json.Marshal(receipt)
	must(e)
	must(os.WriteFile(filepath.Join(out, "binding.json"), append(b, '\n'), 0600))
	t.Logf("actual native series=%s generation=%d commitment=%s statements=2 record_sha=%x statement_sha=%x", x.Series, x.Generation, x.Capture.Commitment, sha256.Sum256(record), sha256.Sum256(data))
}
