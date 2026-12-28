package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeParquetProducerCDC3134(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		File, Mode     string
		WireSHA        string `json:"wire_sha"`
		Group, Version int
		Pages          []struct {
			Offset, Bytes int64
			Group, Column int
			SHA           string
		}
	}
	var rows []row
	p, e := os.ReadFile("/tmp/zs-resume/studies/3134/geometry.json")
	must(e)
	must(json.Unmarshal(p, &rows))
	total := 0
	for _, group := range []int{65536, 4096} {
		for _, mode := range []string{"fixed", "cdc"} {
			var xs []row
			for _, x := range rows {
				if x.Mode == mode && x.Group == group {
					xs = append(xs, x)
				}
			}
			if len(xs) != 2 {
				t.Fatal("actual version count")
			}
			stores := [3]*Store{}
			for i := range stores {
				s, e := OpenStore(t.TempDir())
				must(e)
				must(s.CreateBucket("family"))
				stores[i] = s
			}
			var bodies [][]byte
			var mans [3][]manifestV1
			var starts [][]int64
			for _, x := range xs {
				b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-parquet-cdc3132", x.File))
				must(e)
				sum := sha256.Sum256(b)
				if fmt.Sprintf("%x", sum) != x.WireSHA {
					t.Fatal("actual source")
				}
				bodies = append(bodies, b)
				key := fmt.Sprint(x.Version)
				var cr composeReader
				var pos int64
				var points []int64
				add := func(z int64) {
					if z > pos {
						cr.pieces = append(cr.pieces, composePiece{at: pos, n: z - pos})
						pos = z
					}
				}
				for _, q := range x.Pages {
					if q.Offset < pos || q.Bytes <= 0 || q.Offset+q.Bytes > int64(len(b)) || fmt.Sprintf("%x", sha256.Sum256(b[q.Offset:q.Offset+q.Bytes])) != q.SHA {
						t.Fatal("actual page extent")
					}
					add(q.Offset)
					if q.Column == 2 {
						points = append(points, q.Offset)
					}
					add(q.Offset + q.Bytes)
				}
				add(int64(len(b)))
				starts = append(starts, points)
				for arm, s := range stores {
					if arm == 1 {
						_, e = s.PutObject("family", key, b, "application/octet-stream", nil)
						must(e)
					} else {
						func() {
							must(s.HeadBucket("family"))
							defer s.beginOp()()
							n := int64(len(b))
							hold, e := s.admitBudget(t.Context(), "family", key, n, "", 0, false)
							must(e)
							defer hold.release()
							rel, e := s.ingestSlots.acquireFor(t.Context(), s.slotOwner("family", key))
							must(e)
							defer rel()
							adm, e := s.space.admit(s.root, 0)
							must(e)
							defer adm.release()
							cuts := func(int64) int64 { return math.MaxInt64 }
							if arm == 2 {
								cuts = cr.cut
							}
							ing, e := s.ingestStream(hold.wrap(bytes.NewReader(b), n), true, ingestOptions{size: n, expected: &xdBaseRef{SHA: sum, Size: n}, cuts: cuts, overlapFlush: true})
							must(e)
							ing.budget = hold
							if ing.objSHA256 != sum || ing.size != n {
								ing.finishIngest()
								t.Fatal("exact ingest")
							}
							_, e = s.commitIngested("family", key, ing, "application/octet-stream", nil, putCondition{})
							must(e)
						}()
					}
					_, m, e := s.HeadObject("family", key)
					must(e)
					mans[arm] = append(mans[arm], m)
				}
			}
			for arm, s := range stores {
				s.sealSegments()
				rr, e := s.reachabilityScan(false, nil)
				must(e)
				if !rr.OK() {
					t.Fatal(rr.Issues)
				}
				_, e = s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
				must(e)
				var pack, whole, logical int64
				must(filepath.WalkDir(s.root, func(p string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.Type().IsRegular() {
						i, e := d.Info()
						if e != nil {
							return e
						}
						n := i.Sys().(*syscall.Stat_t).Blocks * 512
						whole += n
						if filepath.Ext(p) == ".pack" {
							pack += n
						}
					}
					return nil
				}))
				u := map[[32]byte]int64{}
				for k := range xs {
					_, m, e := s.HeadObject("family", fmt.Sprint(k))
					must(e)
					ps, e := chunkPieces(m)
					must(e)
					for _, q := range ps {
						u[q.SHA] = q.Len
					}
				}
				for _, n := range u {
					logical += n
				}
				t.Logf("actual producer mode=%s rowgroup=%d nativearm=%d pack=%d whole=%d unique=%d chunks=%d", mode, group, arm, pack, whole, logical, len(u))
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			}
			for i, b := range bodies {
				read := func(arm int, lo, hi int64) {
					r := stores[arm].openObjectReader(mans[arm][i], byteRange{lo, hi})
					defer r.close()
					var got bytes.Buffer
					for {
						p, e := r.next()
						got.Write(p)
						if e == io.EOF {
							break
						}
						must(e)
					}
					if !bytes.Equal(got.Bytes(), b[lo:hi+1]) {
						t.Fatal("exact native read")
					}
				}
				for _, j := range []int{0, len(starts[i]) / 2, len(starts[i]) - 1, -1} {
					lo, hi := int64(0), int64(len(b)-1)
					if j >= 0 {
						lo = starts[i][j]
						hi = min(hi, lo+4095)
					}
					for arm := range stores {
						read(arm, lo, hi)
					}
					for _, arm := range []int{0, 1, 2, 2, 1, 0} {
						runtime.GC()
						w := time.Now()
						for k := 0; k < 4; k++ {
							read(arm, lo, hi)
						}
						t.Logf("actual mode=%s rowgroup=%d version=%d frame=%d arm=%d bytes=%d samples=4 wall_ns=%d", mode, group, i, j, arm, hi-lo+1, time.Since(w).Nanoseconds())
					}
					total++
				}
			}
			for _, s := range stores {
				must(s.Close())
			}
		}
	}
	if total != 32 {
		t.Fatal("actual read geometry coverage", total)
	}
}
