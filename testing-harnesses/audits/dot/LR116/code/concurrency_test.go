package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestLR116ContendingColdWriters(t *testing.T) {
	for _, scope := range []string{"same", "separate"} {
		for _, count := range []int{1, 4} {
			for _, rep := range []int{0, 1, 2, 3} {
				for _, step := range []int{0, 1, 2} {
					width := []int{1, 4, 0}[(rep+step)%3]
					root := t.TempDir()
					s, e := OpenStore(root)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.enableSnapshotPages(); e != nil {
						t.Fatal(e)
					}
					d := lr115ColdDesc(4096)
					descs := make([]snapshotDescriptorV1, count)
					wires := make([][]byte, count)
					for i := range count {
						descs[i] = d
						descs[i].SnapshotID = newUUIDv7()
						if scope == "separate" {
							descs[i].Entries = append([]snapshotEntryV1(nil), d.Entries...)
							for j := range descs[i].Entries {
								descs[i].Entries[j].Key = fmt.Sprintf("stream-%d/%s", i, d.Entries[j].Key)
							}
						}
						wires[i], e = encodeSnapshotDescriptor(descs[i])
						if e != nil {
							t.Fatal(e)
						}
					}
					var wg sync.WaitGroup
					start := make(chan struct{})
					failures := make([]error, count)
					duration := make([]time.Duration, count)
					candidates := make([]lr115PageCounts, count)
					for i := range count {
						wg.Go(func() {
							<-start
							begin := time.Now()
							defer func() { duration[i] = time.Since(begin) }()
							lanes := &lr115WriteLanes{dir: filepath.Join(root, snapshotPagesDir), tmp: filepath.Join(root, "tmp"), width: width, adaptive: width == 0}
							c := &candidates[i]
							frame, err := s.lr115BuildPages(descs[i], nil, wires[i], sha256.Sum256(wires[i]), &bytes.Buffer{}, c, lanes)
							if err != nil {
								failures[i] = err
								return
							}
							s.snapshotMu.Lock()
							failures[i] = s.publishSnapshotFrame(descs[i].SnapshotID, frame)
							s.snapshotMu.Unlock()
						})
					}
					startAt := time.Now()
					close(start)
					wg.Wait()
					span := time.Since(startAt)
					var slow time.Duration
					var emitted, shared int
					for i, e := range failures {
						if e != nil {
							t.Fatal(e)
						}
						r, e := os.ReadFile(s.snapshotPath(descs[i].SnapshotID))
						if e != nil {
							t.Fatal(e)
						}
						_, p, e := s.decodeStoredSnapshot(r, nil)
						if e != nil || !bytes.Equal(p, wires[i]) {
							t.Fatal("failed to recover exact index", i, e)
						}
						emitted += candidates[i].new
						shared += candidates[i].hits
						slow = max(slow, duration[i])
					}
					fmt.Printf("LR116CONT %s %d %d %d %d %d %d %d\n", scope, count, rep, width, emitted, shared, span.Nanoseconds(), slow.Nanoseconds())
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
	}
}
