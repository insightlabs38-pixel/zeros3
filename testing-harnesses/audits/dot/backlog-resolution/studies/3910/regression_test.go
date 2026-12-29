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

func TestBacklogNativePageProjection3910(t *testing.T) {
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
	var pins []struct {
		File, SHA string
		Size      int64
	}
	var cases []struct {
		File         string
		SourceRanges []span `json:"source_ranges"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3909/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &pins))
	b, e = os.ReadFile("/tmp/zs-resume/studies/3909/out/result.json")
	must(e)
	must(json.Unmarshal(b, &cases))
	if len(pins) != 2 || len(cases) != 40 {
		t.Fatal("exact source and cases")
	}
	fixtures, out := os.Getenv("ZS3910_INPUT"), os.Getenv("ZS3910_OUTPUT")
	if fixtures == "" || out == "" {
		t.Fatal("fixture directories")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, p := range pins {
		path := filepath.Join(fixtures, p.File)
		raw, e := os.ReadFile(path)
		must(e)
		if int64(len(raw)) != p.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
			t.Fatal("source identity")
		}
		f, e := w.OpenFile("/"+p.File, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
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
	type frame struct {
		q                []FileTreeProofRange
		wire             []byte
		rawLen, selected int64
		spans            []span
	}
	frames := make([]frame, 0, len(cases))
	var selected, rawTotal, wrappedTotal int64
	for i, c := range cases {
		f := frame{spans: c.SourceRanges}
		for _, r := range c.SourceRanges {
			f.q = append(f.q, FileTreeProofRange{"/" + c.File, r.Offset, r.Length})
			f.selected += r.Length
		}
		raw, e := s.FileTreeRangeProof(root.Tree, root.Gen, f.q, 32<<20, f.selected)
		must(e)
		f.rawLen = int64(len(raw))
		f.wire, e = EncodeRangeProofTransport(raw, 32<<20, f.rawLen)
		must(e)
		decoded, e := DecodeRangeProofTransport(f.wire, int64(len(f.wire)), f.rawLen)
		must(e)
		if !bytes.Equal(raw, decoded) {
			t.Fatal("canonical bytes changed")
		}
		frames = append(frames, f)
		selected += f.selected
		rawTotal += f.rawLen
		wrappedTotal += int64(len(f.wire))
		t.Logf("case=%d file=%s ranges=%d selected=%d raw=%d wrapped=%d", i, c.File, len(f.q), f.selected, len(raw), len(f.wire))
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.FileTreeDelete(root.Tree))
	for i, f := range frames {
		raw, e := DecodeRangeProofTransport(f.wire, int64(len(f.wire)), f.rawLen)
		must(e)
		values, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, f.q, raw, f.rawLen, f.selected)
		must(e)
		if len(values) != len(f.spans) {
			t.Fatal("scope")
		}
		for j, v := range values {
			r := f.spans[j]
			if !v.Found || int64(len(v.Data)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != r.SHA {
				t.Fatal("range identity")
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%d-%d.bin", i, j)), v.Data, 0600))
		}
	}
	t.Logf("source retired cases=%d selected=%d raw=%d wrapped=%d", len(frames), selected, rawTotal, wrappedTotal)
}
