package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogReorderedPlanner2766(t *testing.T) {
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
		raw               []byte
		sha               [32]byte
	}
	rows := []fixture{{bucket: "same", key: "a/weights.safetensors", path: filepath.Join(root, "early-a.safetensors")}, {bucket: "same", key: "b/weights.safetensors", path: filepath.Join(root, "early-b-reverse.safetensors")}, {bucket: "same", key: "c/weights.safetensors", path: filepath.Join(root, "late-a.safetensors")}, {bucket: "same", key: "d/weights.safetensors", path: filepath.Join(root, "late-b.safetensors")}, {bucket: "same", key: "x/weights.safetensors", path: "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data/t5.safetensors"}, {bucket: "other", key: "b/weights.safetensors", path: filepath.Join(root, "early-b.safetensors")}}
	for i := range rows {
		r := &rows[i]
		r.raw, e = os.ReadFile(r.path)
		must(e)
		r.sha = sha256.Sum256(r.raw)
		_, e = s.PutObject(r.bucket, r.key, r.raw, "application/octet-stream", nil)
		must(e)
	}
	_, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0)
	must(e)
	p := defaultServeOptimizePolicy()
	p.Order = "oldest"
	p.Profile = "archive"
	p.Bucket = "same"
	p.Workers = 1
	p.noPlanCache = true
	p.AllowDelta = true
	p.AllowRep = false
	p.MinSaving = .01
	p.Apply = false
	defer func() { rgZN7Reordered2745 = false }()
	// Exact committed physical and logical starting state. The optimizer's
	// modeled current price can change as the option graph changes; it is
	// not the identity of the store.
	snapshot := func() [32]byte {
		h := sha256.New()
		var word [8]byte
		binary.LittleEndian.PutUint64(word[:], uint64(s.journal.end.Load()))
		h.Write(word[:])
		for _, r := range rows {
			ent, e := s.lookupObject(r.bucket, r.key)
			must(e)
			h.Write([]byte(ent.manifestUUID))
			h.Write([]byte(ent.manifestSHA256))
			rec, e := s.authLoad(r.sha)
			must(e)
			if rec != nil {
				b, e := rec.marshal()
				must(e)
				h.Write(b)
			} else {
				h.Write([]byte{0})
			}
		}
		var paths []string
		for _, p := range s.packSnap().packs {
			paths = append(paths, p.path)
		}
		slices.Sort(paths)
		for _, p := range paths {
			f, e := os.Open(p)
			must(e)
			x := sha256.New()
			n, e := io.Copy(x, f)
			must(e)
			must(f.Close())
			h.Write([]byte(p))
			binary.LittleEndian.PutUint64(word[:], uint64(n))
			h.Write(word[:])
			h.Write(x.Sum(nil))
		}
		var out [32]byte
		h.Sum(out[:0])
		return out
	}
	baseline := snapshot()
	t.Logf("exact committed physical/logical baseline=%x", baseline)
	for repNo, on := range []bool{false, true, true, false} {
		if snapshot() != baseline {
			t.Fatal("native baseline before dry plan changed", repNo)
		}
		rgZN7Reordered2745 = on
		g, e := s.rgBuild(t.Context(), p.norm())
		must(e)
		for i, nd := range g.nodes {
			if nd.obj == nil || nd.obj.bucket != "same" || !nd.live || nd.fixed {
				continue
			}
			near, _ := g.zn7FamilyNear(int32(i))
			if nd.obj.key == "x/weights.safetensors" && len(near) != 0 {
				t.Fatal("unrelated admitted")
			}
			if nd.obj.key == "b/weights.safetensors" {
				if (len(near) > 0) != on {
					t.Fatal("reordered group", on, near)
				}
				for _, u := range near {
					if g.nodes[u].obj.bucket != "same" || g.nodes[u].obj.key == "x/weights.safetensors" {
						t.Fatal("invalid fallback scope")
					}
				}
				t.Logf("actual reordered graph enabled=%v near=%d", on, len(near))
			}
		}
		g.close()
		at := time.Now()
		rep, e := s.AuthorityOptimize(t.Context(), p)
		must(e)
		if rep.Failed != 0 || rep.Applied != 0 || rep.Written != 0 {
			t.Fatal("dry planner mutated", rep.Failed, rep.Applied, rep.Written)
		}
		if snapshot() != baseline {
			t.Fatal("native committed baseline after dry plan changed", repNo)
		}
		t.Logf("actual immutable-baseline full planner rep=%d enabled=%v live=%d options=%d modeled_current=%d planned=%d own_saving=%d wall=%s", repNo, on, rep.Live, rep.Options, rep.Current.Bytes, rep.Planned.Bytes, rep.Current.Bytes-rep.Planned.Bytes, time.Since(at))
	}
	// Test the actual candidate publication, independent from the separate scoped nomination patch.
	rgZN7Reordered2745 = true
	p.Apply = true
	rep, e := s.AuthorityOptimize(t.Context(), p)
	must(e)
	if rep.Failed != 0 {
		t.Fatal(rep.Failed)
	}
	t.Logf("actual enabled apply transitions=%d written=%d", rep.Applied, rep.Written)
	for _, r := range rows {
		_, v, e := s.GetObject(r.bucket, r.key)
		must(e)
		if !bytes.Equal(v, r.raw) {
			t.Fatal("exact original", r.key)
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
				t.Fatal("exact active body", r.key)
			}
			c.close()
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
