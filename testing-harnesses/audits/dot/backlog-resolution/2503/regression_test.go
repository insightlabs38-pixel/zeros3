package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type b2Row2503 struct {
	lo, hi int64
	sha    [32]byte
}

func b2Rows2503(t *testing.T, s *Store, m *servedManifest) []b2Row2503 {
	t.Helper()
	var r []b2Row2503
	for at := int64(0); at < m.man.TotalLength; {
		to := min(m.man.TotalLength, at+listWindow)
		v, e := s.listView(m, at, to)
		if e != nil {
			t.Fatal(e)
		}
		for i := v.locate(at); i < v.chunkCount() && at < to; i++ {
			lo, n := v.start(i), v.length(i)
			if lo != at || n <= 0 {
				t.Fatal("native manifest geometry", at, lo, n)
			}
			r = append(r, b2Row2503{lo, lo + n, v.sum(i)})
			at = lo + n
		}
		if at < to {
			t.Fatal("manifest coverage")
		}
	}
	return r
}
func b2Disk2503(t *testing.T, root string) (files, physical, logical int64) {
	t.Helper()
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			v, e := d.Info()
			if e != nil {
				return e
			}
			files++
			logical += v.Size()
			physical += v.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}
func TestBacklogNativeB2BlockRanges2503(t *testing.T) {
	type rangeQ struct {
		Kind           string
		Ranges         [][2]int64
		BlockRequested int64 `json:"block_requested"`
	}
	type frame struct {
		Name, Path, SHA    string
		Components, Blocks []int
		Queries            []rangeQ
	}
	var rows []frame
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2503/queries.json")
	must(e)
	must(json.Unmarshal(raw, &rows))
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(r.Path)
			must(e)
			sum := sha256.Sum256(b)
			if fmt.Sprintf("%x", sum) != r.SHA {
				t.Fatal("producer pin")
			}
			for _, floor := range []int{-2, -1, 0, 4096, 16384} {
				t.Run(fmt.Sprint("floor-", floor), func(t *testing.T) {
					root := t.TempDir()
					s, e := OpenStore(root)
					must(e)
					must(s.CreateBucket("actual"))
					if floor == -2 {
						_, e = s.PutObject("actual", "frame", b, "", nil)
						must(e)
					} else {
						n := int64(len(b))
						req := ComposeRequest{Version: 2, Bucket: "actual", Key: "frame", CutAtRanges: true, Size: &n, SHA256: hex.EncodeToString(sum[:])}
						cuts := r.Blocks
						if floor == -1 {
							cuts = r.Components
						}
						last := 0
						for i, end := range cuts {
							if i < len(cuts)-1 && end-last < floor {
								continue
							}
							if end <= last || end > len(b) {
								t.Fatal("exact physical cut", end, last)
							}
							req.Ranges = append(req.Ranges, ComposeRange{Data: b[last:end]})
							last = end
						}
						if last != len(b) {
							t.Fatal("full coverage")
						}
						_, e = s.Compose(context.Background(), req)
						must(e)
					}
					must(s.Close())
					files, physical, logical := b2Disk2503(t, root)
					s, e = OpenStoreShared(root)
					must(e)
					defer s.Close()
					_, m, e := s.headServed("actual", "frame")
					must(e)
					refs := b2Rows2503(t, s, m)
					t.Logf("frame=%s floor=%d nativeRows=%d paged=%v files=%d allocated=%d fileBytes=%d", r.Name, floor, len(refs), m.list != nil, files, physical, logical)
					for i, q := range r.Queries {
						var req, ordinal, digest, all int64
						seen := map[int]bool{}
						shas := map[[32]byte]bool{}
						start := time.Now()
						for _, v := range q.Ranges {
							if v[0] < 0 || v[1] <= v[0] || v[1] > int64(len(b)) {
								t.Fatal("range")
							}
							got, e := s.readServedRange(m, v[0], v[1])
							must(e)
							if !bytes.Equal(got, b[v[0]:v[1]]) {
								t.Fatal("actual exact native block range", i, v)
							}
							req += v[1] - v[0]
							for j, x := range refs {
								if x.lo >= v[1] || x.hi <= v[0] {
									continue
								}
								n := x.hi - x.lo
								all += n
								if !seen[j] {
									seen[j] = true
									ordinal += n
								}
								if !shas[x.sha] {
									shas[x.sha] = true
									digest += n
								}
							}
						}
						t.Logf("query=%d kind=%s ranges=%d externalBlock=%d rawRequest=%d overlapAll=%d overlapOrdinal=%d overlapDigest=%d wall=%s", i, q.Kind, len(q.Ranges), q.BlockRequested, req, all, ordinal, digest, time.Since(start))
					}
					v, e := s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatal(v.Issues)
					}
				})
			}
		})
	}
}
