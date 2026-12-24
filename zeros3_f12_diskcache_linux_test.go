package main

// F12-004 regression: the remote disk page cache holds a bounded number of
// file handles however many remote objects it caches, and a page whose
// handle was closed reads back intact through a reopened one.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func f12CacheFDs(dir string) int {
	ents, _ := os.ReadDir("/proc/self/fd")
	n := 0
	for _, e := range ents {
		if target, err := os.Readlink(filepath.Join("/proc/self/fd", e.Name())); err == nil && strings.HasPrefix(target, dir) {
			n++
		}
	}
	return n
}

func TestF12RemoteDiskCacheHandleBound(t *testing.T) {
	dir := t.TempDir()
	var stats remoteStats
	c := openRemoteDiskCache(dir, 1<<30, &stats)
	const objects = 2000
	page := func(i int) []byte {
		p := bytes.Repeat([]byte{byte(i)}, int(remotePageBytes))
		binary.LittleEndian.PutUint64(p, uint64(i))
		return p
	}
	name := func(i int) remoteObjID { return remoteDiskID("root", fmt.Sprintf("obj%06d", i), "sha") }
	for i := range objects { // one page of each of many remote objects, as sparse reads do
		c.put(name(i), 0, page(i), 65)
	}
	if n := f12CacheFDs(dir); n > 256 {
		t.Fatalf("%d cache files of %d objects are open; want at most 256", n, objects)
	}
	for i := range objects { // read every page back, reopening closed handles
		got, ok := c.get(name(i), 0, int(remotePageBytes), 65)
		if !ok || !bytes.Equal(got, page(i)) {
			t.Fatalf("object %d: page lost after its handle was closed (ok=%v)", i, ok)
		}
	}
	if n := f12CacheFDs(dir); n > 256 {
		t.Fatalf("%d cache files open after reading back; want at most 256", n)
	}
	index := (int64(objects+1)*remoteDiskRecord + 4095) &^ 4095
	if want := int64(objects)*remotePageBytes + index; c.bytes() != want {
		t.Fatalf("cache accounts %d bytes, want %d", c.bytes(), want)
	}
	for i := range objects / 2 {
		c.forget(name(i))
	}
	if want := int64(objects/2)*remotePageBytes + index; c.bytes() != want {
		t.Fatalf("after forgetting half: cache accounts %d bytes, want %d", c.bytes(), want)
	}
	c.close()
	if n := f12CacheFDs(dir); n != 0 {
		t.Fatalf("%d cache files open after close", n)
	}
}
