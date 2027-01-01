package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type cdfRevisionOracle5319 struct {
	Label, Old, Target string
	TargetSHA          string `json:"target_sha"`
	OldSHA             string `json:"old_sha"`
	NamedBytes         int64  `json:"named_bytes"`
	LiteralBytes       int64  `json:"literal_bytes"`
	Merged             []json.RawMessage
}

func must5319(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

type mutate5319 struct {
	r    *bytes.Reader
	zero int
}

func (r *mutate5319) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(p, off)
	if off == 0 {
		r.zero++
		if r.zero >= 3 && n > 0 {
			p[0] ^= 1
		}
	}
	return n, e
}
func TestCDFRevisionNative5319(t *testing.T) {
	base := os.Getenv("ZS_CDF_ROOT5293")
	b, e := os.ReadFile(filepath.Join(base, "studies/5306/out/plan.json"))
	must5319(t, e)
	var plans []cdfRevisionOracle5319
	must5319(t, json.Unmarshal(b, &plans))
	ctx := context.Background()
	for i, x := range plans {
		old, e := os.ReadFile(filepath.Join("/tmp/zs-cdf5306", x.Old))
		must5319(t, e)
		target, e := os.ReadFile(filepath.Join("/tmp/zs-cdf5306", x.Target))
		must5319(t, e)
		s, e := OpenStore(t.TempDir())
		must5319(t, e)
		root, e := s.FileTreeCreate()
		must5319(t, e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must5319(t, e)
		must5319(t, w.Apply(&FileTreeOp{Op: "put", Path: "old.nc", Data: old}))
		root, e = w.Commit()
		must5319(t, e)
		w.Close()
		commitment := fmt.Sprintf("%x", root.commit)
		importIt := func(r io.ReaderAt, expect uint64, digest string, limit int, path, sourceCommit string) (CDFRevisionResult, error) {
			return s.FileTreeImportCDFRevision(ctx, root.Tree, expect, path, root.Tree, root.Gen, sourceCommit, "old.nc", r, int64(len(target)), CDFRevisionOptions{ExpectedSHA256: digest, MaxSpans: limit})
		}
		checkHead := func(gen uint64) {
			rr, e := s.FileTreeOpenReader(root.Tree, 0)
			must5319(t, e)
			defer rr.Close()
			if rr.root.Gen != gen {
				t.Fatal("failed revision published", rr.root.Gen, gen)
			}
		}
		if _, e = importIt(bytes.NewReader(target), root.Gen, strings.Repeat("0", 64), 64, "bad.nc", commitment); e == nil {
			t.Fatal("wrong expected SHA")
		}
		checkHead(root.Gen)
		if _, e = importIt(bytes.NewReader(target), root.Gen, x.TargetSHA, 64, "bad.nc", strings.Repeat("0", 64)); e == nil {
			t.Fatal("old commitment")
		}
		checkHead(root.Gen)
		if i == 0 {
			m := &mutate5319{r: bytes.NewReader(target)}
			if _, e = importIt(m, root.Gen, x.TargetSHA, 64, "bad.nc", commitment); e == nil || m.zero < 3 {
				t.Fatal("source changed during literal phase", e, m.zero)
			}
			checkHead(root.Gen)
		}
		result, e := importIt(bytes.NewReader(target), root.Gen, x.TargetSHA, 64, "target.nc", commitment)
		must5319(t, e)
		p := result.Plan
		if p.TargetSHA256 != x.TargetSHA || p.NamedBytes != x.NamedBytes || p.LiteralBytes != x.LiteralBytes || len(p.Spans) != len(x.Merged) || p.Fallback || result.Root.Gen != root.Gen+1 {
			t.Fatal("actual plan", x.Label, p)
		}
		r, e := s.FileTreeOpenReader(result.Root.Tree, result.Root.Gen)
		must5319(t, e)
		f, e := r.Open("target.nc")
		must5319(t, e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		must5319(t, e)
		if n != int64(len(target)) || fmt.Sprintf("%x", h.Sum(nil)) != x.TargetSHA {
			t.Fatal("actual target")
		}
		r.Close()
		oldR, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must5319(t, e)
		f, e = oldR.Open("old.nc")
		must5319(t, e)
		h.Reset()
		_, e = io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		must5319(t, e)
		if fmt.Sprintf("%x", h.Sum(nil)) != x.OldSHA {
			t.Fatal("old source")
		}
		oldR.Close()
		if _, e = importIt(bytes.NewReader(target), root.Gen, x.TargetSHA, 64, "stale.nc", commitment); e == nil {
			t.Fatal("stale destination head")
		}
		checkHead(result.Root.Gen)
		if i == 0 {
			fallback, e := importIt(bytes.NewReader(target), result.Root.Gen, x.TargetSHA, 1, "ordinary.nc", commitment)
			must5319(t, e)
			if !fallback.Plan.Fallback || fallback.Plan.NamedBytes != 0 || fallback.Plan.LiteralBytes != int64(len(target)) || fallback.Plan.TargetSHA256 != x.TargetSHA {
				t.Fatal("fallback", fallback.Plan)
			}
		}
		t.Logf("%s native named=%d copied=%d literal=%d ranges=%d compared=%d", x.Label, result.NamedBytes, result.CopiedBytes, p.LiteralBytes, len(p.Spans), p.ComparedBytes)
		must5319(t, s.Close())
	}
	if len(plans) != 3 {
		t.Fatal("actual source count")
	}
}
