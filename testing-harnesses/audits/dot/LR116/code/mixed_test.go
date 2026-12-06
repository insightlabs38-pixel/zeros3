package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func lr116MutateRows(d snapshotDescriptorV1, shape string) snapshotDescriptorV1 {
	d.Entries = append([]snapshotEntryV1(nil), d.Entries...)
	for i := range d.Entries {
		change := false
		switch shape {
		case "same":
			change = false
		case "one":
			change = i == len(d.Entries)/2
		case "edge":
			change = i >= len(d.Entries)*15/16
		case "spread":
			change = i%137 == 0
		case "cold":
			change = true
		}
		if !change {
			continue
		}
		h := sha256.Sum256([]byte("held-out alternate " + d.Entries[i].Key))
		d.Entries[i].ManifestSHA256 = hex.EncodeToString(h[:])
		d.Entries[i].ETag = hex.EncodeToString(h[:16])
	}
	return d
}
func TestLR116NativeShapePanel(t *testing.T) {
	for _, rows := range []int{512, 8192} {
		t.Run(fmt.Sprint(rows), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.enableSnapshotPages(); e != nil {
				t.Fatal(e)
			}
			base := lr115ColdDesc(rows)
			if e = s.publishSnapshot(base); e != nil {
				t.Fatal(e)
			}
			orig := filepath.Join(s.root, snapshotPagesDir)
			files, e := os.ReadDir(orig)
			if e != nil {
				t.Fatal(e)
			}
			for _, shape := range []string{"same", "one", "edge", "spread", "cold"} {
				d := lr116MutateRows(base, shape)
				d.SnapshotID = newUUIDv7()
				legacy, e := encodeSnapshotDescriptor(d)
				if e != nil {
					t.Fatal(e)
				}
				digest := sha256.Sum256(legacy)
				var want []byte
				var visits, hit, made int
				for rep := range 5 {
					widths := []int{1, 4, 8, 0}
					for step := range widths {
						width := widths[(rep+step)%len(widths)]
						dir, e := os.MkdirTemp(s.root, "pair-")
						if e != nil {
							t.Fatal(e)
						}
						if shape != "cold" {
							for _, f := range files {
								if e = os.Link(filepath.Join(orig, f.Name()), filepath.Join(dir, f.Name())); e != nil {
									t.Fatal(e)
								}
							}
							if e = syncDir(dir); e != nil {
								t.Fatal(e)
							}
						}
						lanes := &lr115WriteLanes{dir: dir, tmp: filepath.Join(s.root, "tmp"), width: width, adaptive: width == 0}
						var c lr115PageCounts
						at := time.Now()
						got, e := s.lr115BuildPages(d, nil, legacy, digest, &bytes.Buffer{}, &c, lanes)
						elapsed := time.Since(at).Nanoseconds()
						if e != nil {
							t.Fatal(e)
						}
						if want == nil {
							want = got
							visits = c.visits
							hit = c.hits
							made = c.new
						} else if !bytes.Equal(want, got) || c.visits != visits || c.hits != hit || c.new != made {
							t.Fatal("shape changed", rows, shape, width, c)
						}
						fmt.Printf("LR116SHAPE %d %s %d %d %d %d %d %d %d\n", rows, shape, rep, width, c.visits, c.hits, c.new, c.writeBytes, elapsed)
						if width == 0 {
							fmt.Printf("LR116ADAPT %d %s %d %d %d %d\n", rows, shape, rep, lanes.probes, lanes.slow, lanes.width)
						}
						if e = os.RemoveAll(dir); e != nil {
							t.Fatal(e)
						}
					}
				}
			}
		})
	}
}
