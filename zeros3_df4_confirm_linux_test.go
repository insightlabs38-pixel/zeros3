//go:build linux

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDF4Confirmation(t *testing.T) {
	root := os.Getenv("ZEROS3_DF4_CONFIRMATION")
	if root == "" {
		t.Skip("requires independently fetched DF4 confirmation releases")
	}
	manifest, err := os.ReadFile("testing-harnesses/deep-frontier/DF4/confirmation-fixtures.tsv")
	mustOK(t, err)
	round := 0
	if os.Getenv("ZEROS3_DF4_REVERSE") == "1" {
		round = 1
	}
	for _, family := range []struct {
		name   string
		budget int
	}{{"libuv", 2 << 20}, {"ninja", 384 << 10}} {
		t.Run(family.name, func(t *testing.T) {
			var objects []df0Object
			for line := range strings.SplitSeq(strings.TrimSpace(string(manifest)), "\n") {
				fields := strings.Split(line, "\t")
				if len(fields) != 4 {
					t.Fatal("invalid DF4 fixture manifest")
				}
				if fields[0] != family.name {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(root, fields[2]))
				mustOK(t, err)
				if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != fields[3] {
					t.Fatalf("%s SHA-256 is %s, expected %s", fields[2], got, fields[3])
				}
				df0Log(t, "DF4FIXTURE", map[string]any{"family": family.name, "file": fields[2], "sha256": fields[3], "bytes": len(raw)})
				objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", len(objects)), raw: raw})
			}
			if len(objects) != 4 {
				t.Fatal("incomplete DF4 confirmation history")
			}
			seed := df4Palette(t, family.name, objects)
			for _, clients := range []int{2, 8, 32} {
				t.Run(fmt.Sprint(clients), func(t *testing.T) {
					modes := []string{"baseline", "merge", "fixed-hot", "lru", "two-hit", "lru-ranges"}
					if os.Getenv("ZEROS3_DF4_NATIVE_CHECK") == "1" {
						modes = []string{"lru-ranges", "native-ranges"}
					}
					if round == 1 {
						slices.Reverse(modes)
					}
					for _, mode := range modes {
						t.Run(mode, func(t *testing.T) {
							df4Trial(t, seed, objects, mode, clients, round, 896, family.budget, true)
						})
					}
				})
			}
		})
	}
}
