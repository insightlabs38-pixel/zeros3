package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func ce465Save(t *testing.T, out, family string, epoch int, phase string, r OptimizeReport) {
	t.Helper()
	b, e := json.MarshalIndent(r, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, fmt.Sprintf("%s-%02d-%s.json", family, epoch, phase)), b, 0644); e != nil {
		t.Fatal(e)
	}
}
func ce465Immutable(t *testing.T, s *Store, epoch int) [32]byte {
	t.Helper()
	h := sha256.New()
	for j := 0; j <= epoch; j++ {
		o, e := s.lookupObject("b", fmt.Sprintf("ver/%02d", j))
		if e != nil {
			t.Fatal(e)
		}
		fmt.Fprintf(h, "%s|%x|%d|%d\n", o.manifestUUID, o.manifestSHA256, o.seq, o.size)
	}
	ids, e := s.authFiles()
	if e != nil {
		t.Fatal(e)
	}
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	for _, id := range ids {
		r, e := s.authLoad(id)
		if e != nil || r == nil {
			t.Fatal(id, e)
		}
		raw, e := r.marshal()
		if e != nil {
			t.Fatal(e)
		}
		h.Write(id[:])
		h.Write(raw)
	}
	fmt.Fprintf(h, "journal=%d", s.journal.writeOffset)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// Diagnostic-only graph summary on an actual plan discrepancy. Compare
// candidate identities, piece prices and layout digest separately.
func ce465Graph(t *testing.T, s *Store, pol OptimizePolicy, out, family string, epoch int, nocache bool) {
	t.Helper()
	pol.noPlanCache = nocache
	g, e := s.rgBuild(t.Context(), pol.norm())
	if e != nil {
		t.Fatal(e)
	}
	defer g.close()
	if e = g.generate(t.Context()); e != nil {
		t.Fatal(e)
	}
	type row struct {
		Target, Label, Option, Bases, Pieces, Layout string
		N                                            int
		Phys, Write, Meta                            int64
	}
	var rows []row
	for _, nd := range g.nodes {
		for _, o := range nd.opts {
			ph := sha256.New()
			var price int64
			for _, c := range o.pieces {
				fmt.Fprintf(ph, "%x/%d/%d/%t\n", g.csha[c], g.clen[c], g.cphys[c], g.craw[c])
				price += g.cphys[c]
			}
			bh := sha256.New()
			for _, b := range o.bases {
				fmt.Fprintf(bh, "%x\n", g.nodes[b].sha)
			}
			lh := sha256.New()
			fmt.Fprintf(lh, "%v/%v/%v/%v", o.units, o.copies, o.dicts, o.dictN)
			rows = append(rows, row{Target: fmt.Sprintf("%x", nd.sha), Label: o.label, Option: fmt.Sprintf("%x", o.sum), Bases: fmt.Sprintf("%x", bh.Sum(nil)), Pieces: fmt.Sprintf("%x", ph.Sum(nil)), Layout: fmt.Sprintf("%x", lh.Sum(nil)), N: len(o.pieces), Phys: price, Write: o.write, Meta: o.meta})
		}
	}
	slices.SortFunc(rows, func(a, b row) int {
		return bytes.Compare([]byte(a.Target+a.Label+a.Option+a.Bases), []byte(b.Target+b.Label+b.Option+b.Bases))
	})
	raw, e := json.MarshalIndent(rows, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, fmt.Sprintf("%s-%02d-graph-nocache%t.json", family, epoch, nocache)), raw, 0644); e != nil {
		t.Fatal(e)
	}
}

func TestBacklogCacheEquiv465(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	out := os.Getenv("ZEROS3_CACHE465_RECEIPTS")
	if out == "" {
		t.Fatal("receipt directory")
	}
	for _, f := range []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"}},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			var data [][]byte
			for _, p := range f.paths {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				data = append(data, b)
				t.Logf("fixture=%s size=%d sha=%x", p, len(b), sha256.Sum256(b))
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			if e = s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true}
			for i, b := range data {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("ver/%02d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
					t.Fatal(e)
				}
				// Native dry-run A/B/B/A on identically ingested, archived and
				// immutable authoritative state, not independently generated stores.
				var results []OptimizeReport
				physical := func() int64 {
					_, n := o447Bytes(t, dir)
					if _, e := os.Stat(filepath.Join(dir, "plan-cache")); e == nil {
						_, cache := o447Bytes(t, filepath.Join(dir, "plan-cache"))
						n -= cache
					}
					return n
				}
				before := physical()
				immutable := ce465Immutable(t, s, i)
				for j, nocache := range []bool{true, false, false, true} {
					q := pol
					q.noPlanCache = nocache
					at := time.Now()
					r, e := s.AuthorityOptimize(t.Context(), q)
					wall := time.Since(at)
					if e != nil || r.Failed != 0 {
						t.Fatal("dry", e, r.Failed)
					}
					ce465Save(t, out, f.name, i, fmt.Sprintf("dry%d", j), r)
					results = append(results, r)
					if n := physical(); n != before {
						t.Errorf("dry changed non-cache physical state %d -> %d", before, n)
					}
					if got := ce465Immutable(t, s, i); got != immutable {
						t.Errorf("dry changed immutable namespace/authority/journal receipt %x -> %x", immutable, got)
					}
					t.Logf("epoch=%d dry=%d no_cache=%t wall=%s current=%d planned=%d opts=%d encodes=%d work=%d changes=%+v reuse=%+v", i, j, nocache, wall, r.Current.Bytes, r.Planned.Bytes, r.Options, r.Encodes, r.WorkBytes, r.Changes, r.Reuse)
				}
				eq := func(a, b OptimizeReport) bool {
					return a.Planned == b.Planned && a.Current == b.Current && a.Options == b.Options && reflect.DeepEqual(a.Changes, b.Changes)
				}
				aa := eq(results[0], results[3])
				bb := eq(results[1], results[2])
				ab := eq(results[0], results[1])
				warm := eq(results[0], results[2])
				t.Logf("epoch=%d same_store_exact uncached_AA=%t cache_BB=%t cached_AB=%t warm_AB=%t", i, aa, bb, ab, warm)
				// Keep running remaining generations to expose independent mismatches.
				// This is a diagnostic failure, not a relaxed qualification assertion.
				if !(aa && bb && ab && warm) {
					t.Errorf("same-state plan equality mismatch epoch=%d AA=%t BB=%t AB=%t warm=%t", i, aa, bb, ab, warm)
					ce465Graph(t, s, pol, out, f.name, i, true)
					ce465Graph(t, s, pol, out, f.name, i, false)
				}
				q := pol
				q.Apply = true
				r, e := s.AuthorityOptimize(t.Context(), q)
				if e != nil || r.Failed != 0 {
					t.Fatal("apply", e, r.Failed)
				}
				ce465Save(t, out, f.name, i, "apply", r)
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
					t.Fatal(e)
				}
				for j := 0; j <= i; j++ {
					o447Check(t, s, fmt.Sprintf("ver/%02d", j), data[j])
				}
			}
			o447Deep(t, s)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			for j, b := range data {
				o447Check(t, s, fmt.Sprintf("ver/%02d", j), b)
			}
			o447Deep(t, s)
		})
	}
}
