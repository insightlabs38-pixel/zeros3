package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"syscall"
	"testing"
	"time"
)

type kcase1565 struct {
	name, family           string
	raw, logical           []byte
	man                    manifestV1
	rawK, logicalK         kinSketch
	rawA, logicalA, tokenA []uint64
}
type kmem1565 map[[32]byte][]byte

func (m kmem1565) Size(id [32]byte) (int64, error) {
	b, ok := m[id]
	if !ok {
		return 0, os.ErrNotExist
	}
	return int64(len(b)), nil
}
func (m kmem1565) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	b, ok := m[id]
	if !ok {
		return 0, os.ErrNotExist
	}
	return bytes.NewReader(b).ReadAt(p, off)
}
func gz1565(t *testing.T, p []byte, level int) []byte {
	var z bytes.Buffer
	g, e := gzip.NewWriterLevel(&z, level)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = g.Write(p); e != nil {
		t.Fatal(e)
	}
	if e = g.Close(); e != nil {
		t.Fatal(e)
	}
	return z.Bytes()
}
func score1565(a, b kinSketch) int64 {
	var score int64
	j := newKinJoin([]kinSketch{a})
	j.cover(b, func(_ int32, n int64) { score = n })
	return score
}
func sketchVotes1565(a, b []uint64) int64 {
	n := int64(0)
	for _, v := range a {
		if slices.Contains(b, v) {
			n++
		}
	}
	return n
}
func collision1565(t *testing.T) []kcase1565 {
	var rows []kcase1565
	add := func(name, family string, p []byte) {
		z := gz1565(t, p, 6)
		if len(z) < kinMin {
			t.Fatal("too small", name, len(z))
		}
		rows = append(rows, kcase1565{name: name, family: family, raw: z, logical: p})
	}
	for _, v := range []int{179, 183, 187, 191, 195} {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
		if e != nil {
			t.Fatal(e)
		}
		for _, j := range []int{1, 2} {
			at := (len(b) - (256 << 10)) * j / 3
			add(fmt.Sprintf("source-%d-%d", v, j), fmt.Sprintf("source-region-%d", j), b[at:at+(256<<10)])
		}
	}
	root := runtime.GOROOT()
	for _, name := range []string{"go", "gofmt", "compile"} {
		p := filepath.Join(root, "bin", name)
		if name == "compile" {
			p = filepath.Join(root, "pkg", "tool", "linux_amd64", name)
		}
		f, e := elf.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		b, e := f.Section(".text").Data()
		f.Close()
		if e != nil || len(b) < 256<<10 {
			t.Fatal("real text", e)
		}
		for _, j := range []int{1, 2} {
			at := (len(b) - (256 << 10)) * j / 3
			add(fmt.Sprintf("%s-%d", name, j), name, b[at:at+(256<<10)])
		}
	}
	r := rand.New(rand.NewPCG(1558, 195))
	r.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	return rows
}
func genuine1565(t *testing.T) []kcase1565 {

	var rows []kcase1565
	inventory := []struct{ name, family string }{
		{"fonts/X11/encodings/large/big5.eten-0.enc.gz", "big5"},
		{"fonts/X11/encodings/large/big5hkscs-0.enc.gz", "big5"},
		{"fonts/X11/encodings/large/cns11643-2.enc.gz", "font-cns"},
		{"fonts/X11/encodings/large/gb18030.2000-0.enc.gz", "font-gb"},
		{"fonts/X11/encodings/large/gb2312.1980-0.enc.gz", "font-gb"},
		{"fonts/X11/encodings/large/gbk-0.enc.gz", "font-gb"},
		{"fonts/X11/encodings/large/jisx0208.1990-0.enc.gz", "font-jis"},
		{"fonts/X11/encodings/large/ksc5601.1987-0.enc.gz", "font-ksc"},
		{"javascript/jquery/jquery.min.map.gz", "jquery"},
		{"javascript/leaflet/leaflet.esm.min.js.gz", "leaflet"},
		{"javascript/leaflet/leaflet.min.js.gz", "leaflet"},
		{"matplotlib/mpl-data/sample_data/s1045.ima.gz", "dicom"},
		{"python3-plotly/datasets/gapminder.csv.gz", "csv"},
	}
	for _, r := range inventory {
		z, e := os.ReadFile(filepath.Join("/usr/share", r.name))
		if e != nil {
			t.Fatal(e)
		}
		if len(z) < kinMin || len(z) > 1<<20 {
			t.Fatal("fixture geometry", r.name, len(z))
		}
		g, e := gzip.NewReader(bytes.NewReader(z))
		if e != nil {
			t.Fatal(e)
		}
		p, e := io.ReadAll(io.LimitReader(g, 16<<20+1))
		g.Close()
		if e != nil || len(p) > 16<<20 {
			t.Fatal("exact fixture", r.name, e)
		}
		rows = append(rows, kcase1565{name: r.name, family: r.family, raw: z, logical: p})
	}
	// Actual installed gzip assets, deterministic anonymized arrival order. Family labels are reporting-only.
	r := rand.New(rand.NewPCG(1549, 195))
	r.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	return rows
}
func physical1565(t *testing.T, root string) (logical, alloc, caches int64) {
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		st, e := d.Info()
		if e != nil {
			return e
		}
		a := st.Size()
		if v, ok := st.Sys().(*syscall.Stat_t); ok {
			a = v.Blocks * 512
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		if rel == "plan-cache" || len(rel) > 11 && rel[:11] == "plan-cache/" {
			caches += a
			return nil
		}
		logical += st.Size()
		alloc += a
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}
func nativePanel1565(t *testing.T, cohort string, rows []kcase1565) {
	p := rsDefaultParams()
	lookup := map[[32]byte]kcase1565{}
	start := time.Now()
	for i := range rows {
		r := &rows[i]
		h := sha256.Sum256(r.raw)
		z, e := gzip.NewReader(bytes.NewReader(r.raw))
		if e != nil {
			t.Fatal(e)
		}
		plain, e := io.ReadAll(io.LimitReader(z, int64(len(r.logical))+1))
		z.Close()
		if e != nil || !bytes.Equal(plain, r.logical) {
			t.Fatal("exact gzip logical fixture", r.name, e)
		}
		f, l := p.features(plain)
		r.logicalK = newKinSketch(h, f, l)
		r.rawA = authFeatures(r.raw, 16)
		lookup[h] = *r
	}
	t.Logf("native1565 cohort=%s reference_fingerprint_ns=%d", cohort, time.Since(start).Nanoseconds())
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i, r := range rows {
		if _, e = s.PutObject("b", fmt.Sprintf("anon/%03d.gz", i), r.raw, "", nil); e != nil {
			t.Fatal(e)
		}
	}
	s.sealSegments()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	for _, arm := range []string{"stock-2", "logical-density-2", "density-only-2", "hybrid-gated-2", "hybrid-dense-2"} {
		dir := filepath.Join(t.TempDir(), "copy")
		if e = os.CopyFS(dir, os.DirFS(root)); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		pol := defaultServeOptimizePolicy()
		pol.Profile = "archive"
		pol.CompiledTransforms = true
		pol.noPlanCache = true
		pol.Candidates = 2
		if arm == "stock-4" {
			pol.Candidates = 4
		}
		hooks, positive := 0, 0
		if arm != "stock-2" {
			pol.compiledBases = func(g *rgGraph, v int32, prior []int32) []int32 {
				hooks++
				a, ok := lookup[g.nodes[v].sha]
				if !ok {
					return prior[:min(pol.Candidates, len(prior))]
				}
				densityRank := func() []int32 {
					type item struct {
						v        int32
						distance float64
					}
					var rs []item
					ra := float64(len(a.raw)) / float64(max(1, binary.LittleEndian.Uint32(a.raw[len(a.raw)-4:])))
					for _, u := range prior {
						if b, ok := lookup[g.nodes[u].sha]; ok {
							rb := float64(len(b.raw)) / float64(max(1, binary.LittleEndian.Uint32(b.raw[len(b.raw)-4:])))
							rs = append(rs, item{u, math.Abs(math.Log(ra / rb))})
						}
					}
					slices.SortStableFunc(rs, func(a, b item) int {
						if a.distance < b.distance {
							return -1
						}
						if a.distance > b.distance {
							return 1
						}
						return 0
					})
					var out []int32
					for _, r := range rs {
						out = append(out, r.v)
					}
					return out
				}
				dense := densityRank()
				if arm == "density-only-2" {
					return dense[:min(pol.Candidates, len(dense))]
				}
				hybrid := arm == "hybrid-gated-2" || arm == "hybrid-dense-2"
				type item struct {
					v       int32
					cov     int64
					density float64
				}
				var cand []item
				best := int64(0)
				latest := map[uint64]int32{}
				for _, u := range prior {
					if b, ok := lookup[g.nodes[u].sha]; ok {
						cov := score1565(a.logicalK, b.logicalK)
						best = max(best, cov)
						cand = append(cand, item{u, cov, math.Abs(math.Log(float64(len(a.raw)) * float64(len(b.logical)) / (float64(len(a.logical)) * float64(len(b.raw)))))})
						for _, x := range b.rawA {
							latest[x] = u
						}
					}
				}
				var selected []int32
				add := func(u int32) {
					if len(selected) < pol.Candidates && !slices.Contains(selected, u) {
						selected = append(selected, u)
					}
				}
				if best > 0 {
					positive++
					slices.SortStableFunc(cand, func(a, b item) int {
						aa, bb := a.cov >= max(1, best/2), b.cov >= max(1, best/2)
						if aa != bb {
							if aa {
								return -1
							}
							return 1
						}
						if a.density < b.density {
							return -1
						}
						if a.density > b.density {
							return 1
						}
						if a.cov > b.cov {
							return -1
						}
						if a.cov < b.cov {
							return 1
						}
						return 0
					})
					for _, x := range cand {
						if x.cov >= max(1, best/2) {
							add(x.v)
							if hybrid && len(selected) > 0 {
								break
							}
						}
					}
					if hybrid {
						for _, u := range dense {
							add(u)
							if len(selected) >= pol.Candidates {
								break
							}
						}
					}
				}
				if best == 0 && arm == "hybrid-dense-2" {
					for _, u := range dense {
						add(u)
						if len(selected) >= pol.Candidates {
							break
						}
					}
				}
				if len(prior) > 0 {
					add(prior[len(prior)-1])
					add(prior[0])
				}
				votes := map[int32]int{}
				for _, x := range a.rawA {
					if u, ok := latest[x]; ok {
						votes[u]++
					}
				}
				if len(prior) <= 6 {
					for _, u := range prior {
						votes[u] += 0
					}
				}
				rank := make([]int32, 0, len(votes))
				for u := range votes {
					rank = append(rank, u)
				}
				sort.SliceStable(rank, func(i, j int) bool {
					if votes[rank[i]] != votes[rank[j]] {
						return votes[rank[i]] > votes[rank[j]]
					}
					return rank[i] > rank[j]
				})
				for _, u := range rank {
					if len(prior) <= 6 || votes[u] > 0 {
						add(u)
					}
				}
				return selected
			}
		}
		st := time.Now()
		r, e := s.AuthorityOptimize(context.Background(), pol)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("native1565 cohort=%s arm=%s hooks=%d positives=%d options=%d encodes=%d planned=%d current=%d applied=%d failed=%d waiting=%d elapsed_ns=%d", cohort, arm, hooks, positive, r.Options, r.Encodes, r.Planned.Bytes, r.Current.Bytes, r.Applied, r.Failed, r.Waiting, time.Since(st).Nanoseconds())
		if r.Failed != 0 {
			t.Fatal("native optimizer failure", r.Failed)
		}
		for _, x := range r.Changes {
			t.Logf("native1565 change cohort=%s arm=%s value=%+v", cohort, arm, x)
		}
		for i, r := range rows {
			_, b, e := s.GetObject("b", fmt.Sprintf("anon/%03d.gz", i))
			if e != nil || !bytes.Equal(b, r.raw) {
				t.Fatal("exact native original", i, e)
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		if _, e = gcCollect(dir, true); e != nil {
			t.Fatal(e)
		}
		if _, e = compactStore(dir, defaultCompactOptions()); e != nil {
			t.Fatal(e)
		}
		if _, e = repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}); e != nil {
			t.Fatal(e)
		}
		if _, e = gcCollect(dir, true); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		for i, r := range rows {
			_, b, e := s.GetObject("b", fmt.Sprintf("anon/%03d.gz", i))
			if e != nil || !bytes.Equal(b, r.raw) {
				t.Fatal("exact settled native original", i, e)
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("deep", e, v.Issues)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		lo, al, ca := physical1565(t, dir)
		t.Logf("native1565 settled cohort=%s arm=%s logical=%d allocated=%d plan_cache_alloc=%d", cohort, arm, lo, al, ca)
	}
}
func TestBacklogKinDensityGraph1565(t *testing.T) {
	nativePanel1565(t, "collision", collision1565(t))
	nativePanel1565(t, "genuine", genuine1565(t))
}
