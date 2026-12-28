package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeCRAMRANSFamily2906(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/workspace/scratch/59970b1bf780/zs-cram2905"
	type row struct {
		Source, Name, SHA256 string
		Bytes                int
	}
	var rows []row
	b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	must(e)
	must(json.Unmarshal(b, &rows))
	if len(rows) != 9 {
		t.Fatal("actual nine full CRAM variants")
	}
	newStore := func() *Store { s, e := OpenStore(t.TempDir()); must(e); must(s.CreateBucket("family")); return s }
	raw, model, planner := newStore(), newStore(), newStore()
	defer raw.Close()
	defer model.Close()
	defer planner.Close()
	put := func(s *Store, key string, b []byte) manifestV1 {
		ent, e := s.PutObject("family", key, b, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		must(e)
		return m
	}
	type item struct {
		row       row
		b         []byte
		raw, rep  manifestV1
		authority bool
	}
	var items []item
	seen := map[[32]byte]*repRoot{}
	noRep := map[[32]byte]bool{}
	for _, x := range rows {
		b, e := os.ReadFile(filepath.Join(dir, x.Name))
		must(e)
		if len(b) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
			t.Fatal("actual generated source pin")
		}
		a, m := put(raw, x.Name, b), put(model, x.Name, b)
		put(planner, x.Name, b)
		sha := sha256.Sum256(b)
		r := seen[sha]
		if r == nil && !noRep[sha] {
			if e = model.repBuild(m); e != nil {
				if errors.Is(e, errRepUnsupported) {
					noRep[sha] = true
				} else {
					t.Fatal(e)
				}
			} else {
				r, e = model.loadRepRoot(m.ManifestUUID)
				must(e)
				seen[sha] = r
				rec := &authRecord{SHA: sha, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: r}
				_, _, e = model.authProve(rec, 4)
				must(e)
				must(model.authPublish(rec))
			}
		}
		if r != nil {
			t.Logf("actual graph family=%s native representation", x.Name)
		} else {
			t.Logf("actual graph family=%s ordinary fallback", x.Name)
		}
		items = append(items, item{x, b, a, m, r != nil})
	}
	measure := func(s *Store) (pack, whole int64) {
		s.sealSegments()
		rr, e := s.reachabilityScan(false, nil)
		must(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		_, e = s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
		must(e)
		must(filepath.WalkDir(s.root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				v, e := d.Info()
				if e != nil {
					return e
				}
				x := v.Sys().(*syscall.Stat_t).Blocks * 512
				whole += x
				if filepath.Ext(p) == ".pack" {
					pack += x
				}
			}
			return nil
		}))
		return
	}
	rp, rw := measure(raw)
	mp, mw := measure(model)
	t.Logf("actual full CRAM family occurrences=%d unique represented=%d unique fallback=%d packed raw=%d representation=%d total store raw=%d representation=%d", len(items), len(seen), len(noRep), rp, mp, rw, mw)
	for _, x := range items {
		check := func(s *Store, m manifestV1, off, n int64) {
			rr := s.openObjectReader(m, byteRange{off, off + n - 1})
			var out bytes.Buffer
			for {
				p, e := rr.next()
				out.Write(p)
				if e == io.EOF {
					break
				}
				must(e)
			}
			rr.close()
			if !bytes.Equal(out.Bytes(), x.b[off:off+n]) {
				t.Fatal("actual full/selected native wire", x.row.Name)
			}
		}
		check(raw, x.raw, 0, int64(len(x.b)))
		check(model, x.rep, 0, int64(len(x.b)))
		for _, off := range []int64{0, int64(len(x.b) / 2), int64(len(x.b) - 1)} {
			n := min(4096, int64(len(x.b))-off)
			check(model, x.rep, off, n)
			if x.authority {
				var rawLogical, pos int64
				for _, c := range x.raw.Chunks {
					if pos < off+n && pos+c.Length > off {
						rawLogical += c.Length
					}
					pos += c.Length
				}
				got, ok, e := model.AuthorityReadCost(x.rep, off, n)
				must(e)
				if !ok {
					t.Fatal("actual authority cost absent")
				}
				t.Logf("actual source=%s selected=%d/%d ordinary intersecting chunks logical=%d cold authority logical=%d", x.row.Name, off, n, rawLogical, got)
			}
		}
		if x.authority {
			var frame bytes.Buffer
			must(model.ExportAuthorityClosureFor(sha256.Sum256(x.b), model.AuthorityCaps(), nil, &frame))
			t.Logf("actual source=%s cold native closure transfer=%d materialized bytes=%d", x.row.Name, frame.Len(), len(x.b))
		}
	}
	for _, s := range []*Store{raw, model} {
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	// Actual optimizer dry run: no altered policy heuristics, no promotion just
	// because manually forcing a representation saved on one family.
	for _, profile := range []string{"archive", "hot"} {
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, AllowDelta: false, AllowRep: true, CodecReplay: true, MinObject: 1024, MinRepGroup: 2, Workers: 1, MaxDepth: 2, MaxBases: 1, Candidates: 4, Order: "newest", NoZN7: true}, Profile: profile, Algorithm: "global"}
		at := time.Now()
		r, e := planner.AuthorityOptimize(context.Background(), pol)
		must(e)
		if slices.Contains(planner.formatSnapshot().Features, cramRANSFeature) {
			t.Fatal("dry plan raised feature")
		}
		t.Logf("actual dry optimizer profile=%s nodes=%d options=%d planned reps=%d CDC=%d component bytes=%d logical=%d sparse=%g whole=%g wall=%s", profile, r.Nodes, r.Options, r.Planned.Reps, r.Planned.CDC, r.Planned.ComponentBytes, r.Planned.LogicalBytes, r.Planned.SparseUS, r.Planned.WholeUS, time.Since(at))
	}
}
