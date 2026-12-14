package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA3028HashBounds(t *testing.T) {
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
	t.Log("MA3028 hash limit parity exact=30")
}

func TestMA3028Selector(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	cases := []struct {
		name  string
		n     int
		shape string
		put   int
		want  bool
	}{
		{"none", 0, "canonical", 0, false}, {"missing", 1, "canonical", 0, false},
		{"one", 1, "canonical", 64, true}, {"at_bound", 1, "canonical", metaPageLimit, true},
		{"over_bound", 1, "canonical", metaPageLimit + 1, false}, {"unexpected", 1, "not-snap", 64, false},
		{"large", 65, "canonical", 64, false}, {"mixed", 2, "mixed", 64, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for i := range tc.n {
				id := fmt.Sprintf("%08x-0000-0000-0000-000000000000", i+1)
				fn := id + ".snap"
				if tc.shape == "not-snap" {
					fn = id + ".old"
				}
				mustOK(t, os.WriteFile(filepath.Join(dir, fn), []byte{0}, 0o600))
				if tc.put > 0 {
					sz := tc.put
					if tc.shape == "mixed" && i == 1 {
						sz = metaPageLimit + 1
					}
					s.snapMemoPut(id, &snapshotMemo{frameBytes: sz})
				} else {
					s.snapMemoForget(id)
				}
			}
			entries, e := os.ReadDir(dir)
			mustOK(t, e)
			if got := s.smallSnapshotCatalogScratch(entries); got != tc.want {
				t.Fatal(tc.name, got, tc.want)
			}
		})
	}
	t.Log("MA3028 selector exact=8")
}
