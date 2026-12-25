package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
	"time"
)

func TestBacklogSchedulerFamily776(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, b := range []string{"same", "other"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
	}
	type root struct {
		bucket, key, path string
		sha               [32]byte
	}
	roots := []root{
		{"same", "dawn/weights.safetensors", "/tmp/zs-pythia772/early-a-subset.safetensors", [32]byte{}},
		{"same", "coral/weights.safetensors", "/tmp/zs-pythia772/early-b-subset.safetensors", [32]byte{}},
		{"same", "ember/weights.safetensors", "/tmp/zs-pythia772/late-a-subset.safetensors", [32]byte{}},
		{"same", "forest/weights.safetensors", "/tmp/zs-pythia772/late-b-subset.safetensors", [32]byte{}},
		{"same", "unrelated/general.safetensors", "/tmp/zs-qwen572/base-subset.safetensors", [32]byte{}},
		{"other", "coral/weights.safetensors", "/tmp/zs-pythia772/late-b-subset.safetensors", [32]byte{}},
	}
	for i := range roots {
		r := &roots[i]
		r.sha, e = put770(s, r.bucket, r.key, r.path)
		if e != nil {
			t.Fatal(e)
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	var sh []shape770
	e = s.eachLiveManifest(nil, func(lm liveMan) error {
		x, e := nativeShape770(s, lm)
		if e != nil {
			return e
		}
		sh = append(sh, x)
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	// Shape association is just a filter, never inferred ancestry or authorization.
	var target shape770
	for _, x := range sh {
		if x.lm.bucket == "same" && x.lm.key == roots[1].key {
			target = x
		}
	}
	scopes := []optScope{{"same", "coral/"}}
	expanded := slices.Clone(scopes)
	for _, r := range roots {
		if r.bucket != "same" || r.key == target.lm.key {
			continue
		}
		for _, x := range sh {
			if x.lm.bucket == r.bucket && x.lm.key == r.key && x.shape == target.shape {
				prefix := r.key[:len(r.key)-len("weights.safetensors")]
				expanded = append(expanded, optScope{r.bucket, prefix})
			}
		}
	}
	if len(expanded) != 4 || newOptSiblings(scopes) != nil {
		t.Fatal("expected arbitrary dirs / three same-schema candidates", expanded)
	}
	// This is explicit local research scope expansion, not changing scheduler or public scope semantics.
	base := defaultServeOptimizePolicy()
	base.Order = "oldest"
	base.Profile = "archive"
	base.Apply = false
	base.Workers = 1
	base.noPlanCache = true
	base.AllowDelta = true
	base.AllowRep = false
	base.MinSaving = .01
	run := func(name string, sc []optScope, apply bool) OptimizeReport {
		pol := base
		pol.scopes = sc
		pol.Apply = apply
		g, e := s.rgBuild(t.Context(), pol.norm())
		if e != nil {
			t.Fatal(e)
		}
		for _, nd := range g.nodes {
			if nd.obj == nil || !nd.live || nd.fixed {
				continue
			}
			if nd.obj.bucket != "same" || nd.obj.key == "unrelated/general.safetensors" {
				t.Fatal("outside admitted", nd.obj.bucket, nd.obj.key)
			}
		}
		n := len(g.nodes)
		g.close()
		start := time.Now()
		rep, e := s.AuthorityOptimize(t.Context(), pol)
		if e != nil {
			t.Fatal(name, e)
		}
		if rep.Failed != 0 {
			t.Fatal(name, "failed", rep.Failed)
		}
		rs, _ := json.Marshal(rep)
		t.Logf("scheduler776 name=%s graph_nodes=%d elapsed=%s report=%s", name, n, time.Since(start), rs)
		return rep
	}
	iso := run("isolated", scopes, false)
	if iso.Live != 1 {
		t.Fatal("isolated scope", iso.Live)
	}
	exp := run("explicit-same-schema", expanded, false)
	if exp.Live != 4 {
		t.Fatal("family scope", exp.Live)
	}
	applied := run("explicit-apply", expanded, true)
	t.Logf("scheduler776 summary baseline_live=%d baseline_bytes=%d baseline_options=%d family_live=%d current=%d planned=%d family_options=%d applied=%d written=%d", iso.Live, iso.Planned.Bytes, iso.Options, exp.Live, exp.Current.Bytes, exp.Planned.Bytes, exp.Options, applied.Applied, applied.Written)
	// Read through actual native active representation; exact every full object and deterministic ranges.
	for _, r := range roots {
		ent, e := s.lookupObject(r.bucket, r.key)
		if e != nil {
			t.Fatal(e)
		}
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		rec, e := s.authLoad(r.sha)
		if e != nil {
			t.Fatal(e)
		}
		if rec != nil && rec.Form != authFormPin {
			c := s.newAuthCtx()
			body, _, e := c.body(r.sha, m.TotalLength, 0)
			if e != nil {
				c.close()
				t.Fatal("authority body", e)
			}
			h := sha256.New()
			if _, e = io.Copy(h, io.NewSectionReader(body, 0, m.TotalLength)); e != nil || !bytes.Equal(h.Sum(nil), r.sha[:]) {
				c.close()
				t.Fatal("authority exact without fallback", r.key, e)
			}
			t.Logf("scheduler776 authority form=%d key=%s", rec.Form, r.key)
			c.close()
		}
		at := s.newAuthObjAt(m)
		h := sha256.New()
		if _, e = io.Copy(h, io.NewSectionReader(at, 0, m.TotalLength)); e != nil {
			at.close()
			t.Fatal(e)
		}
		if !bytes.Equal(h.Sum(nil), r.sha[:]) {
			at.close()
			t.Fatal("full", r.key)
		}
		original, e := os.Open(r.path)
		if e != nil {
			at.close()
			t.Fatal(e)
		}
		a, b := make([]byte, 4096), make([]byte, 4096)
		for i := 0; i < 12; i++ {
			off := int64(i*419431+113) % (m.TotalLength - 4096)
			if _, e = at.ReadAt(a, off); e != nil {
				t.Fatal(e)
			}
			if _, e = original.ReadAt(b, off); e != nil || !bytes.Equal(a, b) {
				t.Fatal("range", r.key, off, e)
			}
		}
		original.Close()
		at.close()
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native verify", fmt.Sprint(vr.Issues), e)
	}
}
