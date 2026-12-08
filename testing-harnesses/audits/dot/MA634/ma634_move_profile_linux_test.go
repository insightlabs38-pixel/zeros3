package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func ma634PackDigests(t *testing.T, dir string, s *Store) [][32]byte {
	t.Helper()
	files, e := listPackInventory(dir, s.formatSnapshot().StoreFormatVersion)
	mustOK(t, e)
	d := make([][32]byte, 0, len(files))
	for _, f := range files {
		b, e := os.ReadFile(f.path)
		mustOK(t, e)
		d = append(d, sha256.Sum256(b))
	}
	slices.SortFunc(d, func(x, y [32]byte) int { return bytes.Compare(x[:], y[:]) })
	return d
}

func TestMA634NativeWholeMoveProofSpan(t *testing.T) {
	corpus := os.Getenv("LR304_CORPUS")
	if corpus == "" {
		t.Skip("pinned real release corpus required")
	}
	useLooseLayout(t, "whole moves require ordinary packed payloads without unrelated inline manifest placement")
	for _, row := range []struct{ family, old, new string }{
		{"curl", "curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz"},
		{"jq", "jq-1.8.1.tar.gz", "jq-1.8.2.tar.gz"},
	} {
		t.Run(row.family, func(t *testing.T) {
			seed := t.TempDir()
			s, e := OpenStore(seed)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("source"))
			old, _ := lr304OneArchive(t, s, filepath.Join(corpus, row.old), nil)
			tierPublishSnapshot(t, s, "source")
			newest, _ := lr304OneArchive(t, s, filepath.Join(corpus, row.new), old)
			mustOK(t, s.Close())
			targets := []int64{256 << 10, 8 << 20}
			if os.Getenv("LR306_REVERSE") == "1" {
				slices.Reverse(targets)
			}
			for _, target := range targets {
				dir := t.TempDir()
				mustOK(t, os.CopyFS(dir, os.DirFS(seed)))
				made, e := compactStore(dir, compactOptions{TargetBytes: target})
				mustOK(t, e)
				if made.PacksWritten == 0 {
					t.Fatal("payload pack setup produced no files")
				}
				for _, sc := range []string{"current", "history", "snapshot"} {
					tierMustSet(t, dir, sc, "source", "", "warm")
				}
				s, e := OpenStore(dir)
				mustOK(t, e)
				before := ma634PackDigests(t, dir, s)
				mustOK(t, s.Close())
				var at, from time.Time
				var pre, whole time.Duration
				var moved int
				testHook = func(point string) {
					switch point {
					case hookMoveStart:
						from = time.Now()
					case hookMoveAfterDirSync:
						at = time.Now()
					case hookMoveBeforeDelete:
						if !at.IsZero() {
							pre += time.Since(at)
							moved++
							at = time.Time{}
						}
					case hookMoveAfterDelete:
						if !from.IsZero() {
							whole += time.Since(from)
							from = time.Time{}
						}
					}
				}
				start := time.Now()
				result, e := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: target})
				elapsed := time.Since(start)
				testHook = nil
				mustOK(t, e)
				if result.PacksMoved != moved || moved == 0 || result.PacksRewritten != 0 || result.PacksDeleted != 0 {
					t.Fatalf("did not isolate actual whole moves: measured=%d report=%+v", moved, result)
				}
				s, e = OpenStore(dir)
				mustOK(t, e)
				after := ma634PackDigests(t, dir, s)
				if !slices.Equal(before, after) {
					t.Fatal("whole move changed a pack payload")
				}
				lr306VerifyContent(t, s, old, newest)
				mustOK(t, s.Close())
				t.Logf("MA634 family=%s target=%d moves=%d writtenB=%d wallNS=%d copyToUnlinkNS=%d targetProofUpperNS=%d exact=true", row.family, target, moved, result.BytesWritten, elapsed.Nanoseconds(), whole.Nanoseconds(), pre.Nanoseconds())
			}
		})
	}
}
