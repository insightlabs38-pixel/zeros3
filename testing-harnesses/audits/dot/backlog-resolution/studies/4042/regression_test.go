package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeORCSourceOnlyCompose4042(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		Path, SHA string
		Bytes     int64
	}
	var receipt struct {
		Cases []struct {
			Cohort, Codec, Merged, SHA string
			Bytes, StripeBytes         int64
			Sources                    []file
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4042/out/witness-latest.json")
	must(e)
	must(json.Unmarshal(raw, &receipt))
	if len(receipt.Cases) != 15 {
		t.Fatal("actual merge cases")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for i, c := range receipt.Cases {
		for j, x := range c.Sources {
			b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4042_INPUT"), x.Path))
			must(e)
			if int64(len(b)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
				t.Fatal("source")
			}
			op := FileTreeOp{Op: "put", Path: fmt.Sprintf("/%d-%d.orc", i, j), Data: b}
			must(w.Apply(&op))
		}
	}
	source, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	for i, c := range receipt.Cases {
		var src []ORCComposeFile
		for j := range c.Sources {
			src = append(src, ORCComposeFile{Tree: source.Tree, Generation: source.Gen, Commitment: source.Commitment(), Path: fmt.Sprintf("/%d-%d.orc", i, j)})
		}
		lim := ORCComposeLimits{MetadataBytes: 4 << 20, Entries: 100000, Sources: 8}
		into := ComposeInto{Tree: "new", Path: "/merged.orc"}
		before, e := s.Usage(UsageOptions{})
		must(e)
		if !before.Complete || before.Changed != 0 {
			t.Fatal("before usage")
		}
		got, e := s.FileTreeComposeORC(context.Background(), src, into, c.SHA, lim)
		must(e)
		if got.ComposeIntoResult == nil || got.Size != c.Bytes || got.Reused+got.Copied != c.StripeBytes {
			t.Fatal("compose receipt", c.Cohort, c.Codec, got)
		}
		rd, e := s.FileTreeOpenReader(got.Tree, got.Generation)
		must(e)
		f, e := rd.Open("/merged.orc")
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		if n != c.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != c.SHA {
			t.Fatal("actual source-only canonical assembly", c.Cohort, c.Codec)
		}
		must(rd.Close())
		s.sealSegments()
		after, e := s.Usage(UsageOptions{})
		must(e)
		if !after.Complete || after.Changed != 0 {
			t.Fatal("after usage")
		}
		bad := append([]ORCComposeFile(nil), src...)
		bad[0].Commitment[0] ^= 1
		denied, e := s.FileTreeComposeORC(context.Background(), bad, into, "", lim)
		if e == nil || denied.ComposeIntoResult != nil {
			t.Fatal("source commitment refusal")
		}
		denied, e = s.FileTreeComposeORC(context.Background(), src, into, "", ORCComposeLimits{MetadataBytes: 1, Entries: 1, Sources: 8})
		if e == nil || denied.ComposeIntoResult != nil {
			t.Fatal("metadata cap refusal")
		}
		t.Logf("actual %s %s sourceStripes=%d reused=%d copied=%d merged=%d allocatedGrowth=%d", c.Cohort, c.Codec, c.StripeBytes, got.Reused, got.Copied, got.Size, after.Allocated-before.Allocated)
	}
	rd, e := s.FileTreeOpenReader(source.Tree, source.Gen)
	must(e)
	defer rd.Close()
	for i, c := range receipt.Cases {
		for j, x := range c.Sources {
			f, e := rd.Open(fmt.Sprintf("/%d-%d.orc", i, j))
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if n != x.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
				t.Fatal("immutable source")
			}
		}
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
