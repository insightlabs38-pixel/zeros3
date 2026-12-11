package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA1411StageOwnership(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, shape := range []string{"compressible", "mixed", "incompressible"} {
		t.Run(shape, func(t *testing.T) {
			const n = 144
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			raw := make([][]byte, n)
			keys := make([]string, n)
			for i := range n {
				keys[i] = fmt.Sprintf("p/%04d", i)
				width := 32768
				if i%3 == 0 {
					width = 131072
				}
				if shape == "incompressible" || (shape == "mixed" && i%2 == 0) {
					raw[i] = b4Body(i+500, width)
				} else {
					raw[i] = df72Text(i+500, width)
				}
				_, e = s.PutObject("b", keys[i], raw[i], "text/plain", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())

			for pair := range 2 {
				var ids []string
				for slot := range 2 {
					mode := (pair + slot) % 2
					t.Setenv("ZEROS3_MAINT_WORKERS", fmt.Sprint(mode+1))
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					r, e := repackStore(dir, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Recompress: true, Compress: true})
					mustOK(t, e)
					if r.PacksWritten == 0 {
						t.Fatal("no native rewrite")
					}
					s, e := OpenStore(dir)
					mustOK(t, e)
					v, e := s.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("verify")
					}
					pids := []string{}
					for _, p := range s.packSnap().packs {
						pids = append(pids, filepath.Base(p.path))
					}
					slices.Sort(pids)
					if slot == 0 {
						ids = pids
					} else if !slices.Equal(ids, pids) {
						t.Fatal("staging byte changes", ids, pids)
					}
					for i, k := range keys {
						if i%5 != 0 {
							continue
						}
						_, got, e := s.GetObject("b", k)
						mustOK(t, e)
						if !bytes.Equal(got, raw[i]) {
							t.Fatal("visible body", k)
						}
					}
					mustOK(t, s.Close())
					t.Logf("MA1411 shape=%s workers=%d pair=%d written=%d", shape, mode+1, pair, r.PacksWritten)
				}
			}
		})
	}
}
