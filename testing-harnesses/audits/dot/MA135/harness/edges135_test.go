package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMA135DiscardWidths(t *testing.T) {
	page := int(remotePageBytes)
	for _, width := range []int{1, 8, 73, 731, page / 2, page - 1, page} {
		dir := t.TempDir()
		name := remoteDiskName("test", "known", "bundle")
		c := openRemoteDiskCache(dir, 64<<20, &remoteStats{})
		left, right := bytes.Repeat([]byte{33}, page), bytes.Repeat([]byte{81}, width)
		c.put(name, 0, left)
		c.put(name, 7, right)
		st, e := os.Stat(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		c.dropSized(name, 7, int64(width))
		c.close()
		after, e := os.Stat(filepath.Join(dir, name))
		if e != nil || after.Size() != st.Size() {
			t.Fatal("layout changed", width, after, e)
		}
		stale := openRemoteDiskCache(dir, 64<<20, &remoteStats{})
		if _, ok := stale.get(name, 7, width); ok {
			t.Fatal("discarded page returned", width)
		}
		if got, ok := stale.get(name, 0, page); !ok || !bytes.Equal(got, left) {
			t.Fatal("intact left page lost", width)
		}
		stale.close()
	}
}
