package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"testing"
	"time"
)

func TestMA4654ActualWideOffload(t *testing.T) {
	r := newDF22Remote(t)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.Close())
	df22Init(t, root, r, "ma4654-wide")
	s, e = OpenStore(root)
	must(e)
	defer closeRemoteStore(root)
	defer s.Close()
	must(s.prepareTier(tierCold))
	makePack := func(i int) packInfo {
		t.Helper()
		body := make([]byte, 6144+(i%13)*32)
		for j := range body {
			body[j] = byte(i*71 + j*19 + j/31)
		}
		binary.LittleEndian.PutUint64(body[:8], uint64(i+1))
		b, e := s.newPackBuilder(tierCold, nil, 1)
		must(e)
		defer b.Abort()
		b.addEncoded(sha256.Sum256(body), len(body), body, packCodecRaw)
		path, entries, e := b.Finish()
		must(e)
		info, e := s.publishPack(tierCold, path, entries)
		must(e)
		return info
	}
	const live = 256
	cohort := remoteCohort(map[string]struct{}{"declared-synthetic-owner": {}}, false)
	candidates := make([]offloadMember, live)
	for i := range candidates {
		candidates[i] = offloadMember{info: makePack(i), mod: time.Unix(1+int64(i), 0), cohort: cohort}
	}
	def := DefaultRemoteOffloadOptions()
	groups := planRemoteObjects(candidates, def)
	if len(groups) != 1 || len(groups[0]) != live {
		t.Fatal("stock grouping did not create a wide offload", len(groups))
	}
	remote, e := remoteStoreFor(root)
	must(e)
	size, verified, stubs, e := s.offloadObject(t.Context(), remote, groups[0], false)
	must(e)
	if verified != size || size > def.BundleTarget || stubs <= 0 {
		t.Fatal("real signed offload geometry", size, verified, stubs)
	}
	objs, e := imageRemoteInventory(root)
	must(e)
	if len(objs) != 1 {
		t.Fatal("expected one native bundle inventory row", len(objs))
	}
	var key string
	var object *imageObject
	for key, object = range objs {
	}
	if object.entry.Kind != 2 || object.entry.Size != size || len(object.members) != live {
		t.Fatal("native inventory proof roster")
	}
	unsorted := false
	for i := 1; i < len(object.members); i++ {
		if object.members[i-1].Offset > object.members[i].Offset {
			unsorted = true
		}
	}
	if !unsorted {
		t.Fatal("wanted sidecar ID order, not written offset order")
	}
	t.Logf("MA4654 real_offload_member_count=%d certified_bytes=%d stubs=%d target=%d", live, size, stubs, def.BundleTarget)
	f := [2]func(context.Context, *remoteStore, string, *imageObject) error{verifyRemoteObject, verifyRemoteObjectMA4632}
	for round := 0; round < 4; round++ {
		for k := 0; k < 2; k++ {
			arm := (k + round) % 2
			start := time.Now()
			before := remote.snapshot()
			must(f[arm](t.Context(), remote, key, object))
			dt := time.Since(start)
			after := remote.snapshot()
			if after.Gets-before.Gets != 1 || after.GetBytes-before.GetBytes != size {
				t.Fatal("full proof I/O changed", before, after)
			}
			t.Logf("MA4654 full_proof round=%d variant=%t bytes=%d elapsed_us=%d", round, arm == 1, size, dt.Microseconds())
		}
	}
}
