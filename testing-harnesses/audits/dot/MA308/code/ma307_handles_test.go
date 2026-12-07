package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA307HandlePhysicalBound(t *testing.T) {
	dir := t.TempDir()
	var st remoteStats
	c := openRemoteDiskCache(dir, 1<<30, &st)
	if c == nil {
		t.Fatal("cache")
	}
	const n = 2000
	name := func(i int) string { return remoteDiskName("root", fmt.Sprintf("obj%06d", i), "sha") }
	row := func(i int) []byte {
		b := bytes.Repeat([]byte{byte(i)}, int(remotePageBytes))
		binary.LittleEndian.PutUint64(b, uint64(i))
		return b
	}
	stat := func() int64 {
		ents, e := os.ReadDir(dir)
		if e != nil {
			t.Fatal(e)
		}
		var physical int64
		for _, x := range ents {
			physical += allocatedBytes(filepath.Join(dir, x.Name()))
		}
		return physical
	}
	for i := 0; i < n; i++ {
		c.put(name(i), 0, row(i))
	}
	if n := f12CacheFDs(dir); n > 256 {
		t.Fatal("descriptors", n)
	}
	for i := 0; i < n; i++ {
		data, ok := c.get(name(i), 0, int(remotePageBytes))
		if !ok || !bytes.Equal(data, row(i)) {
			t.Fatal("exact reopened page", i, ok)
		}
	}
	if n := f12CacheFDs(dir); n > 256 {
		t.Fatal("reopened descriptors", n)
	}
	if have, want := c.bytes(), stat(); have != want {
		t.Fatal("physical budget", have, want)
	}
	for i := 0; i < n/2; i++ {
		c.forget(name(i))
	}
	if have, want := c.bytes(), stat(); have != want {
		t.Fatal("post-forget physical budget", have, want)
	}
	c.close()
	if n := f12CacheFDs(dir); n != 0 {
		t.Fatal("close descriptors", n)
	}
}
