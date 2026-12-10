package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMA756SnapshotPageSharing(t *testing.T) {
	p := os.Getenv("MA756_NAMES")
	if p == "" {
		t.Skip("set MA756_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(names) != 2880 {
		t.Fatal("input")
	}
	const keys = 1440
	for _, mode := range []string{"copy", "cluster", "spread", "wide"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range keys {
				_, e = s.PutObject("b", names[2*i], p1cBody(i, 180), "application/test", nil)
				mustOK(t, e)
			}
			mustOK(t, s.Close())
			k := sha256.Sum256([]byte("MA756 snapshot metadata fixture"))
			mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
			s, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
			mustOK(t, e)
			defer s.Close()
			var want []snapshotDescriptorV1
			for epoch := range 6 {
				n := 0
				if epoch > 0 {
					switch mode {
					case "cluster", "spread":
						n = keys / 100
					case "wide":
						n = keys / 4
					}
				}
				for j := range n {
					i := (epoch*71 + j*53) % keys
					if mode == "cluster" {
						i = (epoch*211 + j) % keys
					}
					_, e = s.PutObject("b", names[2*i], p1cBody(keys*(epoch+1)+i, 180), "application/test", nil)
					mustOK(t, e)
				}
				x, e := s.captureSnapshotEntries("b", "")
				mustOK(t, e)
				if len(x) != keys {
					t.Fatal("wrong rows")
				}
				id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", 7560+epoch)
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000+int64(epoch), 0).UTC(), Entries: x}
				mustOK(t, s.publishSnapshot(d))
				want = append(want, d)
			}
			pageVisits := map[[32]byte]int64{}
			got, issues := s.scanSnapshotsWithPages(func(d [32]byte) { pageVisits[d]++ })
			if len(issues) != 0 || !reflect.DeepEqual(got, want) {
				t.Fatal("native scan evidence changed")
			}
			var total, unique, times int64
			for digest, n := range pageVisits {
				path := filepath.Join(root, snapshotPagesDir, hex.EncodeToString(digest[:]))
				f, e := os.Stat(path)
				mustOK(t, e)
				total += f.Size() * n
				unique += f.Size()
				times += n
			}
			if total <= 0 || unique <= 0 || total < unique || times < int64(len(pageVisits)) {
				t.Fatal("invalid counters")
			}
			t.Logf("MA756 case=%s snapshots=%d keys=%d visits=%d unique_pages=%d visit_B=%d unique_B=%d repeat_fraction=%.6f", mode, len(got), keys, times, len(pageVisits), total, unique, 1-float64(unique)/float64(total))
		})
	}
}
