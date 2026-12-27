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

type b2Range2498 [2]int64

func b2Merge2498(r []b2Range2498) []b2Range2498 {
	var x []b2Range2498
	for _, v := range r {
		if len(x) > 0 && v[0] <= x[len(x)-1][1] {
			x[len(x)-1][1] = max(x[len(x)-1][1], v[1])
		} else {
			x = append(x, v)
		}
	}
	return x
}
func b2Disk2498(t *testing.T, root string) (files, physical, logical int64) {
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
func TestBacklogNativeB2Range2498(t *testing.T) {
	type query struct {
		Kind   string
		Data   int64
		Ranges []b2Range2498
	}
	type row struct {
		Name, Path, SHA string
		Cuts            []int
		Queries         []query
	}
	var rows []row
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2498/queries.json")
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
			for _, cut := range []bool{false, true} {
				t.Run(fmt.Sprint("cuts-", cut), func(t *testing.T) {
					root := t.TempDir()
					s, e := OpenStore(root)
					must(e)
					must(s.CreateBucket("weather"))
					if !cut {
						_, e = s.PutObject("weather", "actual", b, "application/octet-stream", nil)
						must(e)
					} else {
						n := int64(len(b))
						req := ComposeRequest{Version: 2, Bucket: "weather", Key: "actual", CutAtRanges: true, Size: &n, SHA256: hex.EncodeToString(sum[:])}
						last := 0
						for _, end := range r.Cuts {
							if end <= last || end > len(b) {
								t.Fatal("physical cuts")
							}
							req.Ranges = append(req.Ranges, ComposeRange{Data: b[last:end]})
							last = end
						}
						if last != len(b) {
							t.Fatal("coverage")
						}
						_, e = s.Compose(context.Background(), req)
						must(e)
					}
					must(s.Close())
					files, physical, logical := b2Disk2498(t, root)
					s, e = OpenStoreShared(root)
					must(e)
					defer s.Close()
					_, whole, e := s.GetObject("weather", "actual")
					must(e)
					if !bytes.Equal(whole, b) {
						t.Fatal("exact whole")
					}
					_, m, e := s.headServed("weather", "actual")
					must(e)
					if m.base != 0 {
						t.Fatal("unexpected paged manifest")
					}
					t.Logf("frame=%s cut=%t rows=%d files=%d allocated=%d fileBytes=%d", r.Name, cut, m.chunkCount(), files, physical, logical)
					for qi, q := range r.Queries {
						for _, merge := range []bool{false, true} {
							rs := q.Ranges
							if merge {
								rs = b2Merge2498(rs)
							}
							var wire, all, uniqueOrd, uniqueDigest int64
							ord := map[int]bool{}
							dig := map[[32]byte]bool{}
							start := time.Now()
							for _, sp := range rs {
								if sp[0] < 0 || sp[1] <= sp[0] || sp[1] > int64(len(b)) {
									t.Fatal("query range")
								}
								v, e := s.readServedRange(m, sp[0], sp[1])
								must(e)
								if !bytes.Equal(v, b[sp[0]:sp[1]]) {
									t.Fatal("exact native verified query", qi, sp)
								}
								wire += sp[1] - sp[0]
								for j := range m.chunkCount() {
									a, n := m.start(j), m.length(j)
									if a >= sp[1] || a+n <= sp[0] {
										continue
									}
									all += n
									if !ord[j] {
										ord[j] = true
										uniqueOrd += n
									}
									h := m.sum(j)
									if !dig[h] {
										dig[h] = true
										uniqueDigest += n
									}
								}
							}
							t.Logf("query=%d kind=%s merge=%t requested=%d ranges=%d overlap-all=%d overlap-ordinal=%d overlap-digest=%d elapsed=%s", qi, q.Kind, merge, wire, len(rs), all, uniqueOrd, uniqueDigest, time.Since(start))
						}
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
