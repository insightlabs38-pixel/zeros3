package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeModelScope2736(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("same"))
	must(s.CreateBucket("other"))
	root := "/workspace/scratch/59970b1bf780/zs-pythia2736"
	type fixture struct {
		bucket, key, path string
		sha               [32]byte
		v                 []byte
	}
	rows := []fixture{
		{bucket: "same", key: "dawn/weights.safetensors", path: filepath.Join(root, "early-a.safetensors")},
		{bucket: "same", key: "coral/weights.safetensors", path: filepath.Join(root, "early-b.safetensors")},
		{bucket: "same", key: "ember/weights.safetensors", path: filepath.Join(root, "late-a.safetensors")},
		{bucket: "same", key: "forest/weights.safetensors", path: filepath.Join(root, "late-b.safetensors")},
		{bucket: "same", key: "unrelated/model.safetensors", path: "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data/t5.safetensors"},
		{bucket: "other", key: "coral/weights.safetensors", path: filepath.Join(root, "late-b.safetensors")},
	}
	for i := range rows {
		r := &rows[i]
		r.v, e = os.ReadFile(r.path)
		must(e)
		r.sha = sha256.Sum256(r.v)
		_, e = s.PutObject(r.bucket, r.key, r.v, "application/octet-stream", nil)
		must(e)
	}
	bad, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	bad = bad[:2<<20]
	_, e = s.PutObject("same", "noise/model.safetensors", bad, "", nil)
	must(e)
	_, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0)
	must(e)
	pol := defaultServeOptimizePolicy()
	pol.Order = "oldest"
	pol.Profile = "archive"
	pol.Apply = false
	pol.Workers = 1
	pol.noPlanCache = true
	pol.AllowDelta = true
	pol.AllowRep = false
	pol.MinSaving = .01
	checkGraph := func(p OptimizePolicy, want int) {
		g, e := s.rgBuild(t.Context(), p.norm())
		must(e)
		defer g.close()
		actual := 0
		for _, nd := range g.nodes {
			if nd.obj == nil || !nd.live || nd.fixed {
				continue
			}
			if nd.obj.bucket != "same" || nd.obj.key == "unrelated/model.safetensors" || nd.obj.key == "noise/model.safetensors" {
				t.Fatal("unrelated scope admitted", nd.obj.bucket, nd.obj.key)
			}
			actual++
		}
		if actual != want {
			t.Fatal("actual native graph scope", actual, want, g.nominated)
		}
		t.Logf("actual model scope explicit=%s internal=%v noZN7=%v noKin=%v live=%d nominated=%d", p.Prefix, p.scopes, p.NoZN7, p.noKin, actual, g.nominated)
	}
	direct := pol
	direct.Bucket = "same"
	direct.Prefix = "coral/"
	checkGraph(direct, 1)
	scoped := pol
	scoped.scopes = []optScope{{"same", "coral/"}}
	checkGraph(scoped, 4)
	low := scoped
	low.WorkBudget = 1
	checkGraph(low, 1)
	bounded := scoped
	bounded.WorkBudget = 16 << 10
	g, e := s.rgBuild(t.Context(), bounded.norm())
	must(e)
	if g.work <= 0 || g.work > bounded.WorkBudget {
		t.Fatal("exact bounded header analysis work", g.work, bounded.WorkBudget)
	}
	t.Logf("actual model metadata analysis charged work=%d budget=%d", g.work, bounded.WorkBudget)
	g.close()

	no := scoped
	no.NoZN7 = true
	checkGraph(no, 1)
	disabled := scoped
	disabled.noKin = true
	checkGraph(disabled, 1)
	iso, e := s.AuthorityOptimize(t.Context(), direct)
	must(e)
	if iso.Failed != 0 || iso.Live != 1 {
		t.Fatal("isolated plan", iso.Failed, iso.Live)
	}
	at := time.Now()
	rep, e := s.AuthorityOptimize(t.Context(), scoped)
	must(e)
	if rep.Failed != 0 || rep.Live != 4 {
		t.Fatal("actual scoped native plan", rep.Failed, rep.Live)
	}
	t.Logf("actual scheduled native baseline live=%d options=%d current=%d planned=%d expanded live=%d options=%d current=%d planned=%d wall=%s", iso.Live, iso.Options, iso.Current.Bytes, iso.Planned.Bytes, rep.Live, rep.Options, rep.Current.Bytes, rep.Planned.Bytes, time.Since(at))
	apply := scoped
	apply.Apply = true
	at = time.Now()
	applied, e := s.AuthorityOptimize(t.Context(), apply)
	must(e)
	if applied.Failed != 0 {
		t.Fatal("actual apply", applied.Failed)
	}
	t.Logf("actual scheduled native apply transitions=%d written=%d wall=%s", applied.Applied, applied.Written, time.Since(at))
	for _, r := range rows {
		_, out, e := s.GetObject(r.bucket, r.key)
		must(e)
		if !bytes.Equal(out, r.v) {
			t.Fatal("exact native original", r.key)
		}
		ent, e := s.lookupObject(r.bucket, r.key)
		must(e)
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		must(e)
		rec, e := s.authLoad(r.sha)
		must(e)
		if rec != nil && rec.Form != authFormPin {
			c := s.newAuthCtx()
			body, _, e := c.body(r.sha, m.TotalLength, 0)
			must(e)
			h := sha256.New()
			_, e = io.Copy(h, io.NewSectionReader(body, 0, m.TotalLength))
			must(e)
			if !bytes.Equal(h.Sum(nil), r.sha[:]) {
				t.Fatal("exact active native authority body")
			}
			for _, off := range []int64{0, int64(len(r.v)) / 2, int64(len(r.v)) - 4096} {
				out := make([]byte, 4096)
				nn, e := body.ReadAt(out, off)
				if e != nil && e != io.EOF {
					t.Fatal(e)
				}
				if nn != len(out) || !bytes.Equal(out, r.v[off:off+4096]) {
					t.Fatal("exact authority range", r.key, off)
				}
			}
			c.close()
		}
	}
	_, out, e := s.GetObject("same", "noise/model.safetensors")
	must(e)
	if !bytes.Equal(out, bad) {
		t.Fatal("unrelated source changed")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(fmt.Sprint(v.Issues))
	}
}
