package main

import (
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"testing"
)

// df117Oracle is the exact tier assignment, computed slowly and independently of the reachability scan and the
// live graph: every root (current, retained history, snapshot entries, multipart parts) is resolved through the
// policy, and its full closure -- the manifest's chunks, or, when an authority record serves the object, that
// record's own chunks and every base's, recursively, plus the representation root's closure of its manifest UUID
// -- gets the root's requested tier. A chunk's tier is the hottest any root requests; mask is every request.
func df117Oracle(t *testing.T, s *Store) map[[32]byte]chunkWant {
	t.Helper()
	pol, err := loadTierPolicy(s.root)
	mustOK(t, err)
	rs := pol.resolver()
	out := map[[32]byte]chunkWant{}
	fold := func(tr tier, refs []chunkRef) {
		for _, c := range refs {
			sum, err := decodeHexSHA256(c.SHA256)
			mustOK(t, err)
			w, ok := out[sum]
			if !ok {
				w.t = tr
			}
			w.t, w.mask = min(w.t, tr), w.mask|1<<tr
			out[sum] = w
		}
	}
	var body func(tr tier, sha [32]byte, depth int)
	body = func(tr tier, sha [32]byte, depth int) {
		if depth > authHardDepth+1 {
			t.Fatalf("oracle: record %x too deep", sha[:6])
		}
		rec, err := s.authLoad(sha)
		mustOK(t, err)
		if rec == nil {
			t.Fatalf("oracle: record %x missing", sha[:6])
		}
		own, err := s.authOwnChunks(rec)
		mustOK(t, err)
		fold(tr, own)
		for _, b := range rec.Bases {
			body(tr, b.SHA, depth+1)
		}
	}
	root := func(sc rootScope, bucket, key, uuid string, msha [32]byte) {
		tr := rs.resolve(sc, bucket, key)
		data, err := s.loadManifestBytes(uuid, msha)
		mustOK(t, err)
		var m manifestV1
		mustOK(t, unmarshalManifest(data, &m))
		obj, err := decodeHexSHA256(m.ObjectSHA256)
		mustOK(t, err)
		if rec, err := s.authLoad(obj); err == nil && rec != nil {
			body(tr, obj, 1)
		} else {
			mustOK(t, err)
			fold(tr, m.Chunks)
		}
		if rr, err := s.loadRepRoot(uuid); err == nil {
			cl, err := s.repClosureOf(rr)
			mustOK(t, err)
			fold(tr, cl.chunks)
		}
	}
	cur, err := s.snapshotNamespace()
	mustOK(t, err)
	for _, o := range cur {
		root(scopeCurrent, o.bucket, o.key, o.entry.manifestUUID, o.entry.manifestSHA256)
	}
	hist, err := s.snapshotHistory()
	mustOK(t, err)
	for _, o := range hist {
		root(scopeHistory, o.bucket, o.key, o.entry.manifestUUID, o.entry.manifestSHA256)
	}
	snaps, issues := s.scanSnapshots()
	if len(issues) > 0 {
		t.Fatalf("oracle: snapshot issues %v", issues)
	}
	for _, sn := range snaps {
		for _, e := range sn.Entries {
			sum, err := decodeHexSHA256(e.ManifestSHA256)
			mustOK(t, err)
			root(scopeSnapshot, sn.SourceBucket, e.Key, e.ManifestUUID, sum)
		}
	}
	s.mu.Lock()
	ups := s.reachUploadsLocked()
	s.mu.Unlock()
	for _, up := range ups {
		for _, p := range up.parts {
			fold(rs.resolve(scopeMultipart, up.bucket, up.key), p.chunks)
		}
	}
	return out
}

// df117Observed is the incumbent full-scan observer's target map, keyed by digest.
func df117Observed(t *testing.T, s *Store) map[[32]byte]chunkWant {
	t.Helper()
	pol, err := loadTierPolicy(s.root)
	mustOK(t, err)
	tg := &tierTargets{want: map[string]chunkWant{}}
	_, err = s.computeReachabilityObserved(false, tg.observer(pol.resolver()))
	mustOK(t, err)
	out := make(map[[32]byte]chunkWant, len(tg.want))
	for hx, w := range tg.want {
		sum, err := decodeHexSHA256(hx)
		mustOK(t, err)
		out[sum] = w
	}
	return out
}

// df117Diff lists the chunks whose effective tier (and, with masks, requested set) differ.
func df117Diff(want, got map[[32]byte]chunkWant, masks bool) []string {
	var d []string
	for _, k := range slices.SortedFunc(maps.Keys(want), func(a, b [32]byte) int { return slices.Compare(a[:], b[:]) }) {
		w, g := want[k], got[k]
		if _, ok := got[k]; !ok || w.t != g.t || masks && w.mask != g.mask {
			d = append(d, fmt.Sprintf("%s want %v/%03b got %v/%03b", hex.EncodeToString(k[:4]), w.t, w.mask, g.t, g.mask))
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			d = append(d, fmt.Sprintf("%s extra", hex.EncodeToString(k[:4])))
		}
	}
	return d
}

// A delta base pin served by a current object that policy sends cold (bucket "a") is also the base of current
// objects in a hot bucket ("z"); the hot objects need its pieces hot.
func TestDF117SharedAuthorityBaseTier(t *testing.T) {
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("a"))
	mustOK(t, s.CreateBucket("z"))
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "a", Tier: "cold"}}}))
	base := b4Body(117, 64<<10)
	put := func(b, k string, data []byte) {
		_, err := s.PutObject(b, k, data, "application/octet-stream", nil)
		mustOK(t, err)
	}
	put("a", "base", base)
	for i := range 3 {
		v := slices.Clone(base)
		v[200+i] ^= 0x33
		v = append(v, byte(i))
		put("z", fmt.Sprintf("v%d", i), v)
		df82Delta(t, s, base, v)
	}
	want := df117Oracle(t, s)
	if d := df117Diff(want, df117Observed(t, s), false); len(d) > 0 {
		t.Errorf("observer tiers differ from the oracle on %d chunks: %v", len(d), d[:min(len(d), 6)])
	}
}
