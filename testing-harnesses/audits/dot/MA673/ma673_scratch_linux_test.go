package main

import (
	"bytes"
	"testing"
)

func TestMA673ScratchDoesNotAliasReturnedPages(t *testing.T) {
	var st remoteStats
	dir := t.TempDir()
	c := openRemoteDiskCache(dir, 2<<20, &st)
	if c == nil {
		t.Fatal("missing owned cache")
	}
	var scratch []byte
	const name = "owned.rpc"
	payloads := [][]byte{genRandomBytes(674, 91), genRandomBytes(673, int(remotePageBytes)), genRandomBytes(675, 125)}
	held := make([][]byte, len(payloads))
	for i, p := range payloads {
		c.putWithScratch(name, int64(i), p, &scratch)
		got, ok := c.get(name, int64(i), len(p))
		if !ok || !bytes.Equal(got, p) {
			t.Fatalf("bad native cache page %d", i)
		}
		held[i] = got
	}
	for i, p := range held {
		if !bytes.Equal(p, payloads[i]) {
			t.Fatal("writer reused returned bytes")
		}
	}
	if len(scratch) != int(c.slot()) || st.DiskWrites.Load() != 3 {
		t.Fatal("not the native allocation/writes path")
	}
	c.close()
	c = openRemoteDiskCache(dir, 2<<20, &st)
	defer c.close()
	for i, p := range payloads {
		got, ok := c.get(name, int64(i), len(p))
		if !ok || !bytes.Equal(got, p) {
			t.Fatalf("bad persisted page %d", i)
		}
	}
}
