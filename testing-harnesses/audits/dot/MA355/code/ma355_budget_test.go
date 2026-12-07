package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA355ChargedBudget(t *testing.T) {
	c := &remoteReadIndexes
	c.Lock()
	oldLimit, oldM, oldOldest, oldNewest, oldUsed := remoteReadIndexCacheBytes, c.m, c.oldest, c.newest, c.used
	c.m = map[remoteReadIndexKey]*remoteIndexNode149{}
	c.oldest = nil
	c.newest = nil
	c.used = 0
	c.Unlock()
	defer func() {
		c.Lock()
		remoteReadIndexCacheBytes, c.m, c.oldest, c.newest, c.used = oldLimit, oldM, oldOldest, oldNewest, oldUsed
		c.Unlock()
	}()
	wire := ma355Fixture(t, 257)
	n := int(binary.LittleEndian.Uint32(wire[8:12]))
	remoteReadIndexCacheBytes = 2*int64(len(wire)) + int64(n)
	p := filepath.Join(t.TempDir(), "stub")
	if err := os.WriteFile(p, append(make([]byte, packHeaderSize), wire...), 0600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(wire)
	b := &remoteBody{side: remoteSidecar{ReadIndexBytes: int64(len(wire)), ReadIndexSHA256: hex.EncodeToString(sum[:])}}
	for i := 0; i < 3; i++ {
		q := fmt.Sprintf("%s-%d", p, i)
		if err := os.Link(p, q); err != nil {
			t.Fatal(err)
		}
		ri := b.readIndex(q)
		if ri == nil {
			t.Fatal("no read index")
		}
		if e, ok := ri.find(ma355Probe(wire, 256)); !ok || e.kind != byte(256%3) {
			t.Fatal("cache returned wrong index", e)
		}
	}
	c.Lock()
	defer c.Unlock()
	if len(c.m) != 1 || c.used > remoteReadIndexCacheBytes {
		t.Fatalf("cache retained %d indexes, charged %d, limit %d", len(c.m), c.used, remoteReadIndexCacheBytes)
	}
	t.Logf("retained %d, charged %d of %d", len(c.m), c.used, remoteReadIndexCacheBytes)
}
