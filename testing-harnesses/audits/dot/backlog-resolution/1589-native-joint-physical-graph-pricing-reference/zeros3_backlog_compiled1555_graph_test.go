package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type kcase1555 struct {
	name, family           string
	raw, logical           []byte
	man                    manifestV1
	rawK, logicalK         kinSketch
	rawA, logicalA, tokenA []uint64
}
type kmem1555 map[[32]byte][]byte

func (m kmem1555) Size(id [32]byte) (int64, error) {
	b, ok := m[id]
	if !ok {
		return 0, os.ErrNotExist
	}
	return int64(len(b)), nil
}
func (m kmem1555) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	b, ok := m[id]
	if !ok {
		return 0, os.ErrNotExist
	}
	return bytes.NewReader(b).ReadAt(p, off)
}
func gz1555(t *testing.T, p []byte, level int) []byte {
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
func score1555(a, b kinSketch) int64 {
	var score int64
	j := newKinJoin([]kinSketch{a})
	j.cover(b, func(_ int32, n int64) { score = n })
	return score
}
func sketchVotes1555(a, b []uint64) int64 {
	n := int64(0)
	for _, v := range a {
		if slices.Contains(b, v) {
			n++
		}
	}
	return n
}
func controlled1555(t *testing.T) []kcase1555 {
	var rows []kcase1555
	add := func(name, family string, p []byte) {
		for _, l := range []int{3, 9} {
			z := gz1555(t, p, l)
			if len(z) < kinMin {
				t.Fatal("short real compressed", name, len(z))
			}
			rows = append(rows, kcase1555{name: fmt.Sprintf("%s-l%d", name, l), family: family, raw: z, logical: p})
		}
	}
	for _, v := range []int{179, 183, 187, 191, 195} {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
		if e != nil || len(b) < 1<<20 {
			t.Fatal("pinned source", v, e)
		}
		at := (len(b) - (1 << 20)) * 2 / 3
		add(fmt.Sprintf("source-%d", v), "owner-source", b[at:at+(1<<20)])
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
		if e != nil || len(b) < 512<<10 {
			t.Fatal(e, len(b))
		}
		at := (len(b) - (512 << 10)) * 2 / 3
		add(name, "elf-"+name, b[at:at+(512<<10)])
	}
	// Real differing source/binary families, deterministic interleaving rather than chronology or filename clues.
	r := rand.New(rand.NewPCG(1553, 195))
	r.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	return rows
}
func genuine1555(t *testing.T) []kcase1555 {

	var rows []kcase1555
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
		rows = append(rows, kcase1555{name: r.name, family: r.family, raw: z, logical: p})
	}
	// Actual installed gzip assets, deterministic anonymized arrival order. Family labels are reporting-only.
	r := rand.New(rand.NewPCG(1553, 195))
	r.Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	return rows
}

func physical1555(t *testing.T, root string) (logical, alloc, caches int64) {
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
func nativePanel1555(t *testing.T, cohort string, rows []kcase1555) {
	p := rsDefaultParams()
	lookup := map[[32]byte]kcase1555{}
	start := time.Now()
	for i := range rows {
		r := &rows[i]
		h := sha256.Sum256(r.raw)
		plain := r.logical
		if len(r.raw) >= 3 && r.raw[0] == 0x1f && r.raw[1] == 0x8b {
			z, e := gzip.NewReader(bytes.NewReader(r.raw))
			if e != nil {
				t.Fatal(e)
			}
			plain, e = io.ReadAll(io.LimitReader(z, int64(len(r.logical))+1))
			z.Close()
			if e != nil || !bytes.Equal(plain, r.logical) {
				t.Fatal("exact gzip logical fixture", r.name, e)
			}
		}
		f, l := p.features(plain)
		r.logicalK = newKinSketch(h, f, l)
		r.rawA = authFeatures(r.raw, 16)
		lookup[h] = *r
	}
	t.Logf("native1555 cohort=%s reference_fingerprint_ns=%d", cohort, time.Since(start).Nanoseconds())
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
	for _, arm := range []string{os.Getenv("ZEROS3_1555_ARM")} {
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
		pol.JointPlacement = true
		pol.CompiledTransforms = true
		pol.noPlanCache = true
		pol.Candidates = 2
		hooks, positive := 0, 0
		st := time.Now()
		r, e := s.AuthorityOptimize(context.Background(), pol)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("native1555 cohort=%s arm=%s hooks=%d positives=%d options=%d encodes=%d planned=%d current=%d applied=%d failed=%d waiting=%d elapsed_ns=%d", cohort, arm, hooks, positive, r.Options, r.Encodes, r.Planned.Bytes, r.Current.Bytes, r.Applied, r.Failed, r.Waiting, time.Since(st).Nanoseconds())
		if r.Failed != 0 {
			t.Fatal("native optimizer failure", r.Failed)
		}
		for _, x := range r.Changes {
			t.Logf("native1555 change cohort=%s arm=%s value=%+v", cohort, arm, x)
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
		lo, al, ca := physical1555(t, dir)
		t.Logf("native1555 settled cohort=%s arm=%s logical=%d allocated=%d plan_cache_alloc=%d", cohort, arm, lo, al, ca)
	}
}
func TestBacklogNativeCompiled1555Graph(t *testing.T) {
	control := controlled1555(t)
	genuine := genuine1555(t)
	nativePanel1555(t, "controlled", control)
	nativePanel1555(t, "genuine", genuine)
	var mixed []kcase1555
	for i, x := range control[:4] {
		p := x.logical[:128<<10]
		mixed = append(mixed, kcase1555{name: fmt.Sprintf("raw-%d", i), family: x.family, raw: p, logical: p})
	}
	mixed = append(mixed, genuine[:4]...)
	nativePanel1555(t, "mixed", mixed)
}
