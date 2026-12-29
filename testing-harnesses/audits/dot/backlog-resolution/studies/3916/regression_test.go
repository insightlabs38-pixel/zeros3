package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativePredicateAdmission3916(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type span struct {
		Offset, Length int64
		SHA            string
	}
	var plan struct {
		Files []struct {
			File, SHA string
			Size      int64
		}
		Cases []struct {
			File, Kind string
			Ranges     []span
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3916/out/plan.json")
	must(e)
	must(json.Unmarshal(b, &plan))
	if len(plan.Files) != 4 || len(plan.Cases) != 25 {
		t.Fatal("exact cases")
	}
	inputs, out := os.Getenv("ZS3916_INPUT"), os.Getenv("ZS3916_OUTPUT")
	if inputs == "" || out == "" {
		t.Fatal("fixture")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, p := range plan.Files {
		path := filepath.Join(inputs, p.File)
		raw, e := os.ReadFile(path)
		must(e)
		if int64(len(raw)) != p.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
			t.Fatal("source identity")
		}
		f, e := w.OpenFile("/"+p.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(raw, 0)
		must(e)
		if n != len(raw) {
			t.Fatal("short write")
		}
		must(f.Close())
		must(os.Remove(path))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	f, e := w.OpenFile("/metadata-marker", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = f.WriteAt([]byte("independent root"), 0)
	must(e)
	must(f.Close())
	other, e := w.Commit()
	must(e)
	must(w.Close())
	if root.commit == other.commit {
		t.Fatal("distinct root")
	}
	type frame struct {
		root          *FileTreeRoot
		q             []FileTreeProofRange
		wire          []byte
		raw, selected int64
		spans         []span
	}
	frames := []frame{}
	for i, c := range plan.Cases {
		f := frame{root: root, spans: c.Ranges}
		if c.Kind == "different-root" {
			f.root = other
		}
		for _, r := range c.Ranges {
			f.q = append(f.q, FileTreeProofRange{"/" + c.File, r.Offset, r.Length})
			f.selected += r.Length
		}
		raw, e := s.FileTreeRangeProof(f.root.Tree, f.root.Gen, f.q, 32<<20, f.selected)
		must(e)
		f.raw = int64(len(raw))
		f.wire, e = EncodeRangeProofTransport(raw, 32<<20, f.raw)
		must(e)
		frames = append(frames, f)
		t.Logf("actual case=%d file=%s kind=%s selected=%d proof=%d wrapped=%d", i, c.File, c.Kind, f.selected, f.raw, len(f.wire))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.FileTreeDelete(root.Tree))
	type binding struct {
		Tree       string
		Generation uint64
		Commitment string
	}
	manifest := []binding{}
	for i, f := range frames {
		raw, e := DecodeRangeProofTransport(f.wire, int64(len(f.wire)), f.raw)
		must(e)
		got, e := VerifyFileTreeRangeProof(f.root.Tree, f.root.Gen, f.root.commit, f.q, raw, f.raw, f.selected)
		must(e)
		if len(got) != len(f.spans) {
			t.Fatal("scope")
		}
		for j, v := range got {
			r := f.spans[j]
			if !v.Found || int64(len(v.Data)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != r.SHA {
				t.Fatal("selected data")
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%d-%d.bin", i, j)), v.Data, 0600))
		}
		manifest = append(manifest, binding{f.root.Tree, f.root.Gen, fmt.Sprintf("%x", f.root.commit)})
	}
	// This binding is conveyed from our trusted local verifier, never from the proof producer.
	b, e = json.Marshal(manifest)
	must(e)
	must(os.WriteFile(filepath.Join(out, "bindings.json"), b, 0600))
}
