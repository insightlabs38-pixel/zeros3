package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func s405Bytes(t *testing.T, dir string) (int64, int64) {
	t.Helper()
	var l, p int64
	if e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		l += f.Size()
		p += f.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return l, p
}
func s405Check(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	o, e := s.lookupObject("b", key)
	if e != nil {
		t.Fatal(e)
	}
	m, e := s.servedManifest(o.manifestUUID, o.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	r := s.openBodyReaderFor(m, byteRange{0, int64(len(want)) - 1}, false)
	defer r.close()
	h := sha256.New()
	n := 0
	for {
		b, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		h.Write(b)
		n += len(b)
	}
	sum := sha256.Sum256(want)
	if n != len(want) || !bytes.Equal(h.Sum(nil), sum[:]) {
		t.Fatal("body mismatch", key, n)
	}
}
func s405Deep(t *testing.T, s *Store) {
	t.Helper()
	r, e := s.Verify(true)
	if e != nil || !r.OK() {
		t.Fatal(e, r.Issues)
	}
}

func TestBacklogSurvivorOld430(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for _, family := range []string{"Go", "ELF"} {
		var data [][]byte
		for _, id := range ids {
			path := filepath.Join(root, "wholetrace47", "corpus", id+".go.txt")
			if family == "ELF" {
				path = filepath.Join(root, "exe71", id, "zeros3")
			}
			b, e := os.ReadFile(path)
			if e != nil {
				if family == "ELF" && id == ids[2] {
					continue
				}
				t.Fatal(e)
			}
			if family == "ELF" {
				b = b[:min(len(b), 8<<20)]
			}
			data = append(data, b)
			t.Logf("family=%s input=%s bytes=%d sha=%x", family, id, len(b), sha256.Sum256(b))
		}
		for _, weight := range []float64{0, 1, 4} {
			t.Run(fmt.Sprintf("%s/weight%.0f", family, weight), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				if e = s.ensureFeature(agFeature); e != nil {
					t.Fatal(e)
				}
				keys := make([]string, len(data))
				for i, b := range data {
					key := fmt.Sprintf("releases/%02d", i)
					keys[i] = key
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true, SurvivorKeep: 2, SurvivorWeight: weight}
				st := time.Now()
				r, e := s.AuthorityOptimize(t.Context(), pol)
				if e != nil || r.Failed != 0 {
					t.Fatal(e, r.Failed)
				}
				t.Logf("plan weight=%.0f wall=%s bytes=%d survivors=%d survivor_bytes=%d pins=%d deltas=%d written=%d", weight, time.Since(st), r.Planned.Bytes, r.Planned.Survivors, r.Planned.SurvivorBytes, r.Planned.SurvivorPinned, r.Planned.Deltas, r.Written)
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
					t.Fatal(e)
				}
				for i, k := range keys {
					s405Check(t, s, k, data[i])
				}
				s405Deep(t, s)
				beforeL, beforeP := s405Bytes(t, dir)
				zero := 0
				for _, k := range keys[:len(keys)-2] {
					if e = s.DeleteObject("b", k); e != nil {
						t.Fatal(e)
					}
					p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: k, KeepLast: &zero})
					if e != nil {
						t.Fatal(e)
					}
					if len(p.Versions) > 0 {
						if e = s.ApplyHistoryPrune(&p); e != nil {
							t.Fatal(e)
						}
					}
				}
				st = time.Now()
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
					t.Fatal(e)
				}
				for i := len(keys) - 2; i < len(keys); i++ {
					s405Check(t, s, keys[i], data[i])
				}
				s405Deep(t, s)
				afterL, afterP := s405Bytes(t, dir)
				t.Logf("retention weight=%.0f before_logical=%d before_allocated=%d after_logical=%d after_allocated=%d maintenance=%s", weight, beforeL, beforeP, afterL, afterP, time.Since(st))
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				for i := len(keys) - 2; i < len(keys); i++ {
					s405Check(t, s, keys[i], data[i])
				}
				s405Deep(t, s)
			})
		}
	}
}
