package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeExplicitRangeProof3879(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var files []struct {
		Name, Path, SHA string
		Size            int64
		Queries         []struct {
			Group, Cols int
			Ranges      []struct {
				Offset, Length int64
				SHA            string
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3837/out/producer.json")
	must(e)
	must(json.Unmarshal(raw, &files))
	if len(files) != 5 {
		t.Fatal("actual Arrow count")
	}
	dir := t.TempDir()
	for _, x := range files {
		b, e := os.ReadFile(x.Path)
		must(e)
		if int64(len(b)) != x.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("source identity")
		}
		must(os.WriteFile(filepath.Join(dir, x.Name), b, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(dir))
	var q []FileTreeProofRange
	var shas []string
	var bytesRequested int64
	for _, x := range files {
		for _, g := range x.Queries {
			if g.Cols > 8 {
				continue
			}
			for _, r := range g.Ranges {
				q = append(q, FileTreeProofRange{"/" + x.Name, r.Offset, r.Length})
				shas = append(shas, r.SHA)
				bytesRequested += r.Length
			}
		}
	}
	if len(q) < 50 {
		t.Fatal("actual selected range geometry")
	}
	q = append(q, FileTreeProofRange{"/missing", 0, 1})
	bytesRequested++
	q = append(q, FileTreeProofRange{"/" + files[0].Name, files[0].Size, 12})
	bytesRequested += 12
	wire, e := s.FileTreeRangeProof(root.Tree, root.Gen, q, 32<<20, bytesRequested)
	must(e)
	if len(wire) < 1024 {
		t.Fatal("actual proof")
	}
	out, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, wire, int64(len(wire)), bytesRequested)
	must(e)
	if len(out) != len(q) {
		t.Fatal("scope count")
	}
	for i, want := range shas {
		if !out[i].Found || fmt.Sprintf("%x", sha256.Sum256(out[i].Data)) != want {
			t.Fatal("actual selected SHA", i)
		}
	}
	if out[len(shas)].Found || out[len(shas)].Data != nil || !out[len(shas)+1].Found || len(out[len(shas)+1].Data) != 0 {
		t.Fatal("absence or EOF")
	}
	again, e := s.FileTreeRangeProof(root.Tree, root.Gen, q, int64(len(wire)), bytesRequested)
	must(e)
	if !bytes.Equal(again, wire) {
		t.Fatal("canonical exact wire budget")
	}
	if _, e = s.FileTreeRangeProof(root.Tree, root.Gen, q, int64(len(wire))-1, bytesRequested); e == nil {
		t.Fatal("producer wire budget")
	}
	if _, e = s.FileTreeRangeProof(root.Tree, root.Gen, q, int64(len(wire)), bytesRequested-1); e == nil {
		t.Fatal("producer output budget")
	}
	if _, e = VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, wire, int64(len(wire))-1, bytesRequested); e == nil {
		t.Fatal("recipient wire budget")
	}
	if _, e = VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, wire, int64(len(wire)), bytesRequested-1); e == nil {
		t.Fatal("recipient output budget")
	}
	changed := append([]FileTreeProofRange(nil), q...)
	changed[0].Off++
	if _, e = VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, changed, wire, int64(len(wire)), bytesRequested); e == nil {
		t.Fatal("different caller scope")
	}
	wrong := root.commit
	wrong[0] ^= 1
	if _, e = VerifyFileTreeRangeProof(root.Tree, root.Gen, wrong, q, wire, int64(len(wire)), bytesRequested); e == nil {
		t.Fatal("different trusted root")
	}
	damaged := bytes.Clone(wire)
	damaged[len(damaged)-1] ^= 1
	if _, e = VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, damaged, int64(len(wire)), bytesRequested); e == nil {
		t.Fatal("damaged proof")
	}
	if _, e = VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, wire[:len(wire)-1], int64(len(wire)), bytesRequested); e == nil {
		t.Fatal("truncated proof")
	}
	empty, e := s.FileTreeRangeProof(root.Tree, root.Gen, nil, 1<<20, 0)
	must(e)
	es, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, nil, empty, int64(len(empty)), 0)
	must(e)
	if len(es) != 0 {
		t.Fatal("empty scope")
	}
	// Source root itself can be retired; recipient has only trusted identity and envelope.
	must(s.FileTreeDelete(root.Tree))
	got, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, wire, int64(len(wire)), bytesRequested)
	must(e)
	if !reflect.DeepEqual(out, got) {
		t.Fatal("source retired recipient")
	}
	t.Logf("actual native range proof files=%d scopes=%d requested=%d wire=%d empty=%d ordered exact budget and independent source-retired verification", len(files), len(q), bytesRequested, len(wire), len(empty))
}
