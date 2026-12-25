package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type slide733Page struct {
	pack int32
	page int64
}
type slide733Row struct {
	start, n int64
	pack     int32
	lo, hi   int64
	ok       bool
}

func slide733Geometry(rows []slide733Row, start, end, budget int64, physical bool) (logical, used int64, requests, missing int) {
	pages := map[slide733Page]bool{}
	var charged int64
	for _, r := range rows {
		if r.start+r.n <= start {
			continue
		}
		if r.start >= end {
			break
		}
		if !physical && charged >= budget || physical && (int64(len(pages))*remotePageBytes >= budget || charged >= 16<<20) {
			break
		}
		charged += r.n
		logical += min(r.start+r.n, end) - max(r.start, start)
		if !r.ok {
			missing++
			continue
		}
		for p := r.lo / remotePageBytes; p <= (r.hi-1)/remotePageBytes; p++ {
			pages[slide733Page{r.pack, p}] = true
		}
	}
	v := make([]slide733Page, 0, len(pages))
	for k := range pages {
		v = append(v, k)
	}
	sort.Slice(v, func(i, j int) bool {
		if v[i].pack != v[j].pack {
			return v[i].pack < v[j].pack
		}
		return v[i].page < v[j].page
	})
	for i, p := range v {
		if i == 0 || v[i-1].pack != p.pack || v[i-1].page+1 != p.page {
			requests++
		}
	}
	return logical, int64(len(v)) * remotePageBytes, requests, missing
}

type slide733Repeat struct {
	b  []byte
	at int
}

func (r *slide733Repeat) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		k := copy(p[n:], r.b[r.at:])
		n += k
		r.at = (r.at + k) % len(r.b)
	}
	return n, nil
}
func TestBacklogNativeSlideCompressed733(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_733_ROOT")
	for _, fam := range []string{"A", "B"} {
		for _, tierName := range []string{"warm", "cold"} {
			t.Run(fam+"/"+tierName, func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("fixtures"); e != nil {
					t.Fatal(e)
				}
				data, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, "bin", "zeros3"))
				if e != nil {
					t.Fatal(e)
				}
				source, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, "src", "new.go"))
				if e != nil {
					t.Fatal(e)
				}
				cases := []struct {
					name string
					data []byte
					n    int64
				}{{"bin", data, int64(len(data))}, {"source", source, int64(len(source))}, {"repeated", source, 40 << 20}}
				sums := map[string]string{}
				for _, x := range cases {
					digest := sha256.New()
					release := s.beginOp()
					ing, e := s.ingestStream(io.TeeReader(io.LimitReader(&slide733Repeat{b: x.data}, x.n), digest), true, ingestOptions{size: x.n, overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("fixtures", x.name, ing, "application/octet-stream", nil, putCondition{})
					}
					release()
					if e != nil {
						t.Fatal(e)
					}
					sums[x.name] = fmt.Sprintf("%x", digest.Sum(nil))
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if _, e = compactStore(dir, compactOptions{Tier: tierHot, TargetBytes: 4 << 20, MinBytes: 128 << 10, Layout: layoutLocality, Compress: false}); e != nil {
					t.Fatal(e)
				}
				dest := tierWarm
				if tierName == "cold" {
					dest = tierCold
				}
				if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: dest, All: true, Apply: true}); e != nil {
					t.Fatal(e)
				}
				opt := repackOptions{Tier: tierName, TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: 14}
				rep, e := repackStore(dir, opt)
				if e != nil || !rep.LiveSetOK {
					t.Fatal(rep, e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				for _, x := range cases {
					_, sm, e := s.headServed("fixtures", x.name)
					if e != nil {
						t.Fatal(e)
					}
					flat, e := s.listWhole(sm)
					if e != nil {
						t.Fatal(e)
					}
					st := s.packSnap()
					var rows []slide733Row
					var packed, stored, compressed int64
					for i := range flat.chunkCount() {
						n := flat.length(i)
						r := slide733Row{start: flat.start(i), n: n}
						loc, ok := packPrimary(s, st, nil, flat.sum(i), n)
						if ok {
							r.pack = loc.pack
							r.lo = int64(loc.off) - st.packs[loc.pack].recHdr()
							r.hi = int64(loc.off) + int64(loc.stored)
							r.ok = true
							packed += n
							stored += int64(loc.stored)
							if int64(loc.stored) < n {
								compressed += n
							}
						}
						rows = append(rows, r)
					}
					if packed == 0 {
						t.Fatal("no actual packed address geometry")
					}
					in := s.composeManifest(sm.man.ManifestUUID, sm.sha, x.n)
					rd := in.open(0, x.n)
					h := sha256.New()
					n, e := io.Copy(h, rd)
					rd.Close()
					if e != nil || n != x.n || fmt.Sprintf("%x", h.Sum(nil)) != sums[x.name] {
						t.Fatal("exact body", n, e)
					}
					t.Logf("physical family=%s tier=%s body=%s logical=%d packed=%d stored=%d compressed_logical=%d", fam, tierName, x.name, x.n, packed, stored, compressed)
					for _, width := range []int64{4096, 1 << 20, x.n} {
						for _, start := range []int64{0, x.n / 3, x.n / 2} {
							if start >= x.n {
								continue
							}
							end := min(x.n, start+width)
							for _, budget := range []int64{1 << 20, 4 << 20} {
								for _, phys := range []bool{false, true} {
									logical, used, runs, missing := slide733Geometry(rows, start, end, budget, phys)
									if logical <= 0 || logical > end-start {
										t.Fatal("logical coverage", logical, end-start)
									}
									t.Logf("family=%s tier=%s body=%s size=%d packed=%d start=%d width=%d budget=%d physical=%v covered=%d page_bytes=%d page_runs=%d unpacked_rows=%d", fam, tierName, x.name, x.n, packed, start, end-start, budget, phys, logical, used, runs, missing)
								}
							}
						}
					}
					t.Logf("verified family=%s tier=%s body=%s sha=%s", fam, tierName, x.name, sums[x.name])
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal(v, e)
				}
			})
		}
	}
}
