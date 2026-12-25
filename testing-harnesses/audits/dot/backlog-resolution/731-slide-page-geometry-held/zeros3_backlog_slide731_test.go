package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type slide731Page struct {
	pack int32
	page int64
}
type slide731Row struct {
	start, n int64
	pack     int32
	lo, hi   int64
	ok       bool
}

func slide731Geometry(rows []slide731Row, start, end, budget int64, physical bool) (logical, used int64, requests, missing int) {
	pages := map[slide731Page]bool{}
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
			pages[slide731Page{r.pack, p}] = true
		}
	}
	v := make([]slide731Page, 0, len(pages))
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

type slide731Repeat struct {
	b  []byte
	at int
}

func (r *slide731Repeat) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		k := copy(p[n:], r.b[r.at:])
		n += k
		r.at = (r.at + k) % len(r.b)
	}
	return n, nil
}
func TestBacklogNativeSlide731(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_731_ROOT")
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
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
			for _, x := range []struct {
				name string
				data []byte
				n    int64
			}{{"bin", data, int64(len(data))}, {"source", source, int64(len(source))}, {"repeated", source, 40 << 20}} {
				digest := sha256.New()
				release := s.beginOp()
				ing, e := s.ingestStream(io.TeeReader(io.LimitReader(&slide731Repeat{b: x.data}, x.n), digest), true, ingestOptions{size: x.n, overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("fixtures", x.name, ing, "application/octet-stream", nil, putCondition{})
				}
				release()
				if e != nil {
					t.Fatal(e)
				}
				_, sm, e := s.headServed("fixtures", x.name)
				if e != nil {
					t.Fatal(e)
				}
				flat, e := s.listWhole(sm)
				if e != nil {
					t.Fatal(e)
				}
				st := s.packSnap()
				var rows []slide731Row
				var packed int64
				for i := range flat.chunkCount() {
					n := flat.length(i)
					r := slide731Row{start: flat.start(i), n: n}
					loc, ok := packPrimary(s, st, nil, flat.sum(i), n)
					if ok {
						r.pack = loc.pack
						r.lo = int64(loc.off) - st.packs[loc.pack].recHdr()
						r.hi = int64(loc.off) + int64(loc.stored)
						r.ok = true
						packed += n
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
				if e != nil || n != x.n || !bytes.Equal(h.Sum(nil), digest.Sum(nil)) {
					t.Fatal("exact body", n, e)
				}
				for _, width := range []int64{4096, 1 << 20, x.n} {
					for _, start := range []int64{0, x.n / 3, x.n / 2} {
						if start >= x.n {
							continue
						}
						end := min(x.n, start+width)
						for _, budget := range []int64{1 << 20, 4 << 20} {
							for _, phys := range []bool{false, true} {
								logical, used, runs, missing := slide731Geometry(rows, start, end, budget, phys)
								if logical <= 0 || logical > end-start {
									t.Fatal("logical coverage", logical, end-start)
								}
								t.Logf("family=%s body=%s size=%d packed=%d start=%d width=%d budget=%d physical=%v covered=%d page_bytes=%d page_runs=%d unpacked_rows=%d", fam, x.name, x.n, packed, start, end-start, budget, phys, logical, used, runs, missing)
							}
						}
					}
				}
				t.Logf("verified family=%s body=%s sha=%s", fam, x.name, fmt.Sprintf("%x", h.Sum(nil)))
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
		})
	}
}
