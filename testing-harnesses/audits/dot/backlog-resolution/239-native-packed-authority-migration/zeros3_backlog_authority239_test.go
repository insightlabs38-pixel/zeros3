package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func auth239Exact(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	_, m, e := s.headServed("b", key)
	if e != nil {
		t.Fatal(e)
	}
	q, e := s.readServedRange(m, 0, int64(len(want)))
	if e != nil || !bytes.Equal(q, want) {
		t.Fatal("whole", key, e)
	}
	for _, off := range []int64{0, int64(len(want)) / 3, int64(len(want)) - 4096} {
		n := min(4096, int64(len(want))-off)
		q, e := s.readServedRange(m, off, off+n)
		if e != nil || !bytes.Equal(q, want[off:off+n]) {
			t.Fatal("range", key, off, e)
		}
	}
}
func TestBacklogAuthority239Migration(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_239_ROOT")
	// Actual released binary revisions with similar structure but extensive layout changes.
	for _, f := range []struct{ name, a, b string }{
		{"elf", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.1.0.elf"},
		{"source", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
	} {
		t.Run(f.name, func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(root, f.a))
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root, f.b))
			if e != nil {
				t.Fatal(e)
			}
			for rep := 0; rep < 2; rep++ {
				dir, e := os.MkdirTemp(root, "auth239-")
				if e != nil {
					t.Fatal(e)
				}
				func() {
					defer os.RemoveAll(dir)
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					if _, e = seal199Put(s, "b", "a", a, "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
					if _, e = seal199Put(s, "b", "b", b, "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
					auth239Exact(t, s, "a", a)
					auth239Exact(t, s, "b", b)
					pol := AuthPolicy{Apply: true, AllowDelta: true, Order: "oldest", MinSaving: 0.01, NoZN7: true, Workers: 2}
					filesBefore, allocBefore, e := auth239FileCost(dir)
					if e != nil {
						t.Fatal(e)
					}
					at := time.Now()
					report, e := s.AuthorityMigrate(pol)
					wall := time.Since(at)
					if e != nil {
						t.Fatal(e)
					}
					sha := sha256.Sum256(b)
					for _, p := range report.Plans {
						t.Logf("family=%s rep=%d plan=%+v", f.name, rep, p)
					}
					rec, e := s.authLoad(sha)
					if e != nil {
						t.Fatal(e)
					}
					if rec == nil || rec.Form != authFormDelta {
						t.Fatal("actual delta not admitted", report)
					}
					blob, e := s.authRecordBlob(rec)
					if e != nil {
						t.Fatal(e)
					}
					h, more, e := xdParseHeader(blob)
					if e != nil || more || h.total != int64(len(blob)) {
						t.Fatal("expected in-memory XD migration", e)
					}
					if h.sha != sha {
						t.Fatal("object identity")
					}
					packed := 0
					for _, piece := range rec.Pieces {
						if _, ok := s.packLookup(piece.SHA); ok {
							packed++
						}
					}
					filesAfter, allocAfter, e := auth239FileCost(dir)
					if e != nil {
						t.Fatal(e)
					}
					if os.Getenv("ZEROS3_BACKLOG_239_EXPECT_PACKED") == "1" && len(blob) >= 512<<10 && packed != len(rec.Pieces) {
						t.Fatal("large migration pieces not in pack")
					}
					t.Logf("family=%s file_delta=%d allocated_file_delta=%d", f.name, filesAfter-filesBefore, allocAfter-allocBefore)
					if _, _, e = s.authProve(rec, 0); e != nil {
						t.Fatal("native exact proof", e)
					}
					auth239Exact(t, s, "a", a)
					auth239Exact(t, s, "b", b)
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
					t.Logf("family=%s rep=%d body=%s envelope=%x size=%d pieces=%d packed=%d migration=%s", f.name, rep, hex.EncodeToString(sha[:]), sha256.Sum256(blob), len(blob), len(rec.Pieces), packed, wall)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					if _, e = gcCollect(dir, true); e != nil {
						t.Fatal("exclusive collect", e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					auth239Exact(t, s, "a", a)
					auth239Exact(t, s, "b", b)
					v, e = s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("after collect", e, v.Issues)
					}
					if _, e = s.AuthorityRevertAll(); e != nil {
						t.Fatal("restore ordinary bodies", e)
					}
					auth239Exact(t, s, "a", a)
					auth239Exact(t, s, "b", b)
					v, e = s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("after revert", e, v.Issues)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}()
			}
		})
	}
}

func auth239FileCost(root string) (files int, allocated int64, e error) {
	e = filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			files++
			allocated += allocatedBytes(path)
		}
		return nil
	})
	return
}
