package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestMA653WholePackReaderContracts(t *testing.T) {
	useProductionLayout(t)
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy-%t", legacy), func(t *testing.T) {
			if legacy {
				t.Setenv("ZEROS3_PACK_FORMAT", "1")
			} else {
				t.Setenv("ZEROS3_PACK_FORMAT", "")
			}
			for _, n := range []int{0, 3, 24} {
				t.Run(fmt.Sprintf("records-%d", n), func(t *testing.T) {
					s, err := OpenStore(t.TempDir())
					mustOK(t, err)
					defer s.Close()
					b, err := s.newPackBuilder(tierHot, newCompressor(true), n)
					mustOK(t, err)
					defer b.Abort()
					for i := range n {
						p := b5Text(uint64(i+653), 131072)
						b.Add(sha256.Sum256(p), p)
					}
					path, want, err := b.Finish()
					mustOK(t, err)
					inf, got, err := verifyPackFile(path)
					mustOK(t, err)
					if len(got) != len(want) {
						t.Fatal("wrong verified entry count")
					}
					for i, e := range got {
						if e != want[i] || e.v2 == legacy {
							t.Fatalf("record format or identity changed at %d", i)
						}
					}
					seen := 0
					v, _, err := verifyPackFileWhile(path, func(packEntry, []byte, []byte) bool { seen++; return false })
					if n == 0 {
						if err != nil || seen != 0 || v.id != inf.id {
							t.Fatalf("empty pack altered: %d %v", seen, err)
						}
					} else if !errors.Is(err, errPackNeedsRewrite) || seen != 1 {
						t.Fatalf("caller abort changed: %d %v", seen, err)
					}
					// Owned truncation-only recovery check. It must still fail the complete proof.
					raw, err := os.ReadFile(path)
					mustOK(t, err)
					if len(raw) < packFooterSize {
						t.Fatal("fixture not a normal pack")
					}
					partial := path + ".partial"
					mustOK(t, os.WriteFile(partial, raw[:len(raw)-1], 0600))
					if _, _, err = verifyPackFile(partial); err == nil {
						t.Fatal("truncated pack accepted")
					}
				})
			}
		})
	}
}
