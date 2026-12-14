package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMA3002HashBounds(t *testing.T) {
	p := filepath.Join(t.TempDir(), "payload")
	buf := make([]byte, 256<<10)
	for _, n := range []int{0, 1, 4096, 256 << 10, (256 << 10) + 2, 1 << 20} {
		mustOK(t, os.WriteFile(p, genRandomBytes(int64(3000012+n), n), 0o600))
		for _, limit := range []int64{0, 1, 4096, 256 << 10, 1 << 20} {
			h, hn, e := hashBoundedFile(p, limit)
			got, gn, gerr := hashBoundedFileWithScratch(p, limit, buf)
			if e != nil || gerr != nil || h != got || hn != gn {
				t.Fatal(n, limit, hn, gn, e, gerr)
			}
		}
	}
	if _, _, e := hashBoundedFileWithScratch(p+"missing", 5, buf); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	t.Log("MA3002 hash limit parity exact=30")
}
