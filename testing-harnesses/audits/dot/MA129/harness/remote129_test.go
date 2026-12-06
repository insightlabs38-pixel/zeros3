package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA129RemoteFullVerify(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	r := newDF22Remote(t)
	dir := df23Native(t, map[string][]byte{"a": b5Text(371, 3<<20), "b": b5Text(372, 1<<20)})
	local, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	type record struct {
		count           int
		logical, stored int64
		digest          string
	}
	run := func(path string) (string, record) {
		t.Helper()
		h := sha256.New()
		result := record{}
		info, entries, err := verifyPackFileReport(path, func(_ packEntry, data, stored []byte) bool {
			logicalSHA, storedSHA := sha256.Sum256(data), sha256.Sum256(stored)
			h.Write(logicalSHA[:])
			h.Write(storedSHA[:])
			result.count++
			result.logical += int64(len(data))
			result.stored += int64(len(stored))
			return true
		}, func(kind string, i int, _ packEntry, cause error) { t.Errorf("%s %d: %v", kind, i, cause) })
		if err != nil || len(entries) != result.count || result.count == 0 {
			t.Fatalf("%v, entries=%d accepted=%d", err, len(entries), result.count)
		}
		result.digest = fmt.Sprintf("%x", h.Sum(nil))
		return info.id, result
	}
	before := map[string]record{}
	for _, p := range local.packSnap().packs {
		id, rec := run(p.path)
		before[id] = rec
	}
	if err := local.Close(); err != nil {
		t.Fatal(err)
	}
	remote := df23Offload(t, dir, r, "")
	defer remote.Close()
	count := 0
	for _, p := range remote.packSnap().packs {
		if remoteBodyAt(p.path) == nil {
			continue
		}
		id, rec := run(p.path)
		if before[id] != rec {
			t.Fatalf("pack %s: local %+v remote %+v", id, before[id], rec)
		}
		fmt.Printf("REMOTE129\t%s\t%d\t%d\t%d\t%s\n", id, rec.count, rec.logical, rec.stored, rec.digest)
		count++
	}
	if count == 0 {
		t.Fatal("no packs were verified through the offloaded handle")
	}
}
