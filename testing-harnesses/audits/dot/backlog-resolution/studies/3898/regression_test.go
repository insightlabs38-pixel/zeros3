package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeHistoricalArrowFooter3898(t *testing.T) {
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
	var cases []struct {
		File, SHA, Case string
		Size            int64
		Stats           bool
		FooterRanges    []span `json:"footer_ranges"`
		SelectedRanges  []span `json:"selected_ranges"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3898/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &cases))
	if len(cases) != 10 {
		t.Fatal("actual cases")
	}
	fixtures := os.Getenv("ZS3898_INPUT")
	out := os.Getenv("ZS3898_OUTPUT")
	if fixtures == "" || out == "" {
		t.Fatal("fixture directories")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	type proof struct {
		root        *FileTreeRoot
		q           []FileTreeProofRange
		wire        []byte
		spans       []span
		maxOut      int64
		index, kind int
	}
	var root *FileTreeRoot
	var proofs []proof
	for i, c := range cases {
		raw, e := os.ReadFile(filepath.Join(fixtures, c.File))
		must(e)
		if int64(len(raw)) != c.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != c.SHA {
			t.Fatal("source bytes", i)
		}
		if i > 0 {
			w, e = s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
		}
		f, e := w.OpenFile("/source.parquet", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(raw, 0)
		must(e)
		if n != len(raw) {
			t.Fatal("short source write")
		}
		must(f.Close())
		root, e = w.Commit()
		must(e)
		must(w.Close())
		for k, ranges := range [][]span{c.FooterRanges, c.SelectedRanges} {
			p := proof{root: root, spans: ranges, index: i, kind: k}
			for _, r := range ranges {
				p.q = append(p.q, FileTreeProofRange{"/source.parquet", r.Offset, r.Length})
				p.maxOut += r.Length
			}
			p.wire, e = s.FileTreeRangeProof(root.Tree, root.Gen, p.q, 32<<20, p.maxOut)
			must(e)
			proofs = append(proofs, p)
			t.Logf("actual generation=%d case=%s stats=%t kind=%d selected=%d nativeWire=%d", root.Gen, c.Case, c.Stats, k, p.maxOut, len(p.wire))
		}
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.FileTreeDelete(root.Tree))
	for _, p := range proofs {
		v, e := VerifyFileTreeRangeProof(p.root.Tree, p.root.Gen, p.root.commit, p.q, p.wire, int64(len(p.wire)), p.maxOut)
		must(e)
		if len(v) != len(p.spans) {
			t.Fatal("scope")
		}
		for i, b := range v {
			r := p.spans[i]
			if !b.Found || int64(len(b.Data)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(b.Data)) != r.SHA {
				t.Fatal("verified output")
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%d-%d-%d.bin", p.index, p.kind, i)), b.Data, 0600))
		}
	}
	t.Logf("actual source-retired generations=%d separate native proof envelopes=%d", len(cases), len(proofs))
}
