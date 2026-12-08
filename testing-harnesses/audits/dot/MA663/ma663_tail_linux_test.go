package main

import (
	"bytes"
	"testing"
)

func TestMA663InvalidatePartialTailWithoutAllocating(t *testing.T) {
	concurrentReceipts660 = true
	defer func() { concurrentReceipts660 = false }()
	r := &remoteStore{}
	r.disk = openRemoteDiskCache(t.TempDir(), 2<<20, &r.stats)
	if r.disk == nil {
		t.Fatal("cache setup")
	}
	defer r.disk.close()
	const name = "tail-proof.rpc"
	const key = "owned-object"
	r.names.Store(key, name)
	full := genRandomBytes(663, int(remotePageBytes))
	tail := genRandomBytes(664, 91)
	r.disk.put(name, 0, full)
	r.disk.put(name, 2, tail)
	prior, n := cachePhysical656(t, r.disk.dir)
	if n != 1 || prior == 0 {
		t.Fatal("missing sparse owned file")
	}
	// Index 1 is an unpopulated slot. Index 2 is the tiny final page.
	r.invalidate(key, remotePageBytes+1, remotePageBytes+30, 2*remotePageBytes+int64(len(tail)))
	if _, ok := r.disk.get(name, 1, len(full)); ok {
		t.Fatal("forgotten hole unexpectedly hit")
	}
	if _, ok := r.disk.get(name, 2, len(tail)); ok {
		t.Fatal("invalidated partial tail still hit")
	}
	if got, ok := r.disk.get(name, 0, len(full)); !ok || !bytes.Equal(got, full) {
		t.Fatal("unaffected page differs")
	}
	got, m := cachePhysical656(t, r.disk.dir)
	if got != prior || m != n || r.disk.bytes() != got {
		t.Fatalf("invalidating an absent slot or retained trailer allocated bytes: %d to %d, accounted %d", prior, got, r.disk.bytes())
	}
}
