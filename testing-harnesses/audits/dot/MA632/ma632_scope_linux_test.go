package main

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func ma632CheckStore(t *testing.T, dir string) {
	t.Helper()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	pol, e := loadTierPolicy(dir)
	mustOK(t, e)
	a := &tierTargets{raw616: map[[32]byte]chunkWant{}}
	b := &tierTargets{ord632: &tierOrdinal632{}}
	r0, e := s.tierPlacementScan618(a, pol.resolver(), true)
	mustOK(t, e)
	r1, e := s.tierPlacementScan618(b, pol.resolver(), true)
	mustOK(t, e)
	if !r0.OK() || !r1.OK() {
		t.Fatalf("owned healthy fixture rejected: %v %v", r0.Issues, r1.Issues)
	}
	if !reflect.DeepEqual(r0.ManifestSHA, r1.ManifestSHA) || !reflect.DeepEqual(a.want, b.want) {
		t.Fatalf("manifest or textual targets differ: legacy old=%v new=%v", a.want, b.want)
	}
	if r0.tbl.len() != r1.tbl.len() {
		t.Fatalf("membership cardinality differs: %d vs %d", r0.tbl.len(), r1.tbl.len())
	}
	// Independently reopened/mapped uploads can enumerate differently even
	// with both old scans. Compare the exact authoritative association by
	// digest; each column must point to its own scan's actual ordinals.
	if !slices.Equal(r0.tbl.keys, r1.tbl.keys) {
		t.Log("independent upload enumeration changed ordinal order; checking exact membership by digest")
	}
	if b.ord632.table != r1.tbl {
		t.Fatal("policy column does not reference its authoritative table")
	}
	assigned := 0
	for _, mask := range b.ord632.requested {
		if mask != 0 {
			assigned++
		}
	}
	if assigned != len(a.raw616) {
		t.Fatalf("nonempty ordinal targets differ: %d vs %d", assigned, len(a.raw616))
	}
	if len(a.raw616) < 2 || len(b.ord632.requested) < 2 {
		t.Fatal("typed differential vacuous")
	}
	for i, k := range r0.tbl.keys {
		at := r1.tbl.find(k)
		if at < 0 || r0.tbl.lens[i] != r1.tbl.lens[at] {
			t.Fatalf("authoritative length or membership changed at %x", k)
		}
		u, ok := a.of(k)
		v, other := b.of(k)
		if u != v || ok != other {
			t.Fatalf("ordinal %d effective/requested differs %x: %+v/%t vs %+v/%t", i, k, u, ok, v, other)
		}
	}
	opt := rebalanceOptions{TargetBytes: 64 << 10}
	x, e := s.rebalance(r0, a, opt)
	mustOK(t, e)
	y, e := s.rebalance(r1, b, opt)
	mustOK(t, e)
	xj, e := json.Marshal(x)
	mustOK(t, e)
	yj, e := json.Marshal(y)
	mustOK(t, e)
	if !bytes.Equal(xj, yj) {
		t.Fatal("complete native dry-run differs between two real scanner routes")
	}
}

func TestMA632ExactOwnedScanner(t *testing.T) {
	seed := os.Getenv("MA627_SEED")
	if seed == "" {
		t.Skip("pinned native smoke seed required")
	}
	for _, shape := range []string{"loose", "production"} {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(seed+"/"+shape)))
			ma632CheckStore(t, dir)
		})
	}
}

func TestMA632CanonicalLegacyPartRoots(t *testing.T) {
	// Check both stored liveness and separate textual placement inference.
	dir := t.TempDir()
	pole := tierPolicy{rules: []tierPolicyRule{{Scope: "multipart", Bucket: "site", Prefix: "new/", Tier: "warm"}, {Scope: "multipart", Bucket: "site", Prefix: "legacy/", Tier: "cold"}}}
	for _, r := range pole.rules {
		mustOK(t, r.validate())
	}
	mustOK(t, saveTierPolicy(dir, pole))
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("site"))
	mustPutObject(t, s, "site", "ordinary/current", []byte("owned canonical current fixture"), "text/plain", nil)
	for i, key := range []string{"new/value", "legacy/value"} {
		body := bytes.Repeat([]byte{byte(55 + i)}, 4096)
		id, e := s.CreateMultipartUpload("site", key, "application/octet-stream", nil)
		mustOK(t, e)
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{})
		mustOK(t, e)
		if len(ing.chunks) != 1 {
			t.Fatalf("part split into %d records", len(ing.chunks))
		}
		if i == 1 {
			ing.chunks[0].SHA256 = strings.ToUpper(ing.chunks[0].SHA256)
		}
		_, e = s.commitPart("site", key, id, 1, ing)
		mustOK(t, e)
	}
	mustOK(t, s.Close())
	// Legacy route must still be exercised after reopening from the journal.
	s, e = OpenStore(dir)
	mustOK(t, e)
	args := &tierTargets{ord632: &tierOrdinal632{}}
	rr, e := s.tierPlacementScan618(args, pole.resolver(), true)
	mustOK(t, e)
	mustOK(t, s.Close())
	if rr.MultipartRootCount != 2 || len(args.want) != 1 {
		t.Fatalf("expected two actual part roots and one legacy target, got %d and %v", rr.MultipartRootCount, args.want)
	}
	for old, w := range args.want {
		d, err := decodeHexSHA256(old)
		mustOK(t, err)
		if !rr.tbl.has(d) || w.t != tierCold {
			t.Fatalf("legacy part lost liveness or textual request: %q %+v", old, w)
		}
		if _, ok := args.of(d); ok {
			t.Fatal("legacy textual request improperly became a binary cold placement")
		}
	}
	ma632CheckStore(t, dir)
}

func TestMA632ExactPromotedAuthority(t *testing.T) {
	l := authMigratedLab(t)
	l.reclaim()
	l.verifyOK("before typed ordinal scan")
	l.offline(func() { ma632CheckStore(t, l.dir) })
	l.exact("after typed ordinal scan")
}
