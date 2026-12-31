//go:build df237lab

package main

// DF237 lab: authentic interval files in a collection, against the same files read by htslib (bgzip and tabix kept as two objects,
// read by presigned ranges) and against Parquet with DuckDB. Inputs in DF237_DATA, evidence to DF237_OUT, sets in DF237_SETS as
// PRESET:FILE,... Run: go test -tags df237lab -run TestDF237Lab -timeout 2h .

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func df237Alloc(dir string) (n int64) {
	filepath.Walk(dir, func(_ string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			n += fi.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return nil
	})
	return n
}

// df237Count counts the bytes and requests a server answers, by the first part of the path.
type df237Count struct {
	mu   sync.Mutex
	n    map[string][2]int64
	next http.Handler
}

type df237W struct {
	http.ResponseWriter
	n int64
}

func (w *df237W) Write(b []byte) (int, error) {
	k, err := w.ResponseWriter.Write(b)
	w.n += int64(k)
	return k, err
}
func (w *df237W) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (c *df237Count) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	x := &df237W{ResponseWriter: w}
	c.next.ServeHTTP(x, r)
	k := r.URL.Path
	if strings.HasSuffix(k, ".tbi") {
		k = "tbi"
	} else if strings.HasSuffix(k, ".gz") {
		k = "gz"
	} else if strings.HasPrefix(k, zeros3IntervalsPath) {
		k = "native"
	} else {
		k = "object"
	}
	c.mu.Lock()
	v := c.n[k]
	c.n[k] = [2]int64{v[0] + x.n, v[1] + 1}
	c.mu.Unlock()
}

func (c *df237Count) take() map[string][2]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	m := c.n
	c.n = map[string][2]int64{}
	return m
}

type df237Lab struct {
	t      *testing.T
	dir    string
	s      *Store
	ts     *httptest.Server
	cfg    syncClientConfig
	count  *df237Count
	out    *os.File
	set    string
	creds  Credentials
	region string
}

func (l *df237Lab) open() {
	l.s = OpenStoreT(l.t, l.dir)
	srv, signer := newTestServerAndSignerFor(l.t, l.s)
	l.count = &df237Count{n: map[string][2]int64{}, next: srv}
	l.ts = httptest.NewServer(l.count)
	l.creds = Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}
	l.region = signer.region
	l.cfg = syncClientConfig{Endpoint: l.ts.URL, Bucket: "b", Key: "k", Creds: l.creds, Region: signer.region}
}

func (l *df237Lab) close() {
	l.ts.Close()
	mustOK(l.t, l.s.Close())
}

func (l *df237Lab) emit(kind string, v map[string]any) {
	v["set"], v["kind"] = l.set, kind
	b, _ := json.Marshal(v)
	l.out.Write(append(b, '\n'))
	l.t.Logf("%s", b)
}

func (l *df237Lab) presign(key string) string {
	u, err := GeneratePresignedURL(l.creds, l.region, PresignRequest{Method: "GET", Endpoint: l.ts.URL, Bucket: "lab", Key: key, Expires: time.Hour}, time.Now())
	mustOK(l.t, err)
	return u
}

type df237Ans struct {
	Region  string  `json:"region"`
	Lines   int     `json:"lines"`
	SHA256  string  `json:"sha256"`
	Seconds float64 `json:"seconds"`
	Groups  int     `json:"groups"`
	GBytes  int64   `json:"group_bytes"`
}

func df237Py(t *testing.T, args ...string) []df237Ans {
	t.Helper()
	cmd := exec.Command("python3", append([]string{"-I", "-c", "import sys; sys.path.append('/root/.local/lib/python3.13/site-packages'); exec(open(sys.argv[1]).read())"}, args...)...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	mustOK(t, err)
	var l []df237Ans
	for line := range bytes.SplitSeq(bytes.TrimSpace(out), []byte("\n")) {
		var a df237Ans
		if json.Unmarshal(line, &a) == nil && a.Region != "" {
			l = append(l, a)
		}
	}
	return l
}

func ng0(t *testing.T, b []byte) string {
	f := filepath.Join(t.TempDir(), "export")
	mustOK(t, os.WriteFile(f, b, 0o644))
	return f
}

func df237Quant(x []float64, q float64) float64 {
	if len(x) == 0 {
		return 0
	}
	y := slices.Sorted(slices.Values(x))
	return y[min(len(y)-1, int(q*float64(len(y))))]
}

func TestDF237Lab(t *testing.T) {
	data, outDir := os.Getenv("DF237_DATA"), os.Getenv("DF237_OUT")
	if data == "" || outDir == "" {
		t.Skip("DF237_DATA and DF237_OUT")
	}
	out, err := os.OpenFile(filepath.Join(outDir, "lab.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	mustOK(t, err)
	defer out.Close()
	code, _ := filepath.Abs("testing-harnesses/deep-frontier/DF237/code")
	ctx := context.Background()
	for _, set := range strings.Split(os.Getenv("DF237_SETS"), ",") {
		preset, file, _ := strings.Cut(set, ":")
		src := filepath.Join(data, file)
		raw, err := os.ReadFile(src)
		mustOK(t, err)
		sum := sha256.Sum256(raw)
		l := &df237Lab{t: t, dir: t.TempDir(), out: out, set: file}
		l.open()
		mustOK(t, l.s.CreateBucket("lab"))
		a0 := df237Alloc(l.dir)
		t0 := time.Now()
		_, err = l.s.PutObject("lab", "in", raw, "", nil)
		mustOK(t, err)
		put := time.Since(t0)
		l.close()
		l.open()
		a1 := df237Alloc(l.dir)
		lay := IntervalsLayout{Preset: preset}
		tree := newUUIDv7()
		t0 = time.Now()
		res, err := l.s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &lay, Source: &ComposeSource{Bucket: "lab", Key: "in"}})
		mustOK(t, err)
		imp := time.Since(t0)
		l.close()
		l.open()
		a2 := df237Alloc(l.dir)
		pyRoot := func(file string) string {
			cmd := exec.Command("python3", "-I", filepath.Join(code, "verify.py"), preset, file)
			cmd.Stderr = os.Stderr
			b, err := cmd.Output()
			mustOK(t, err)
			return strings.Fields(string(b))[0]
		}
		if got := pyRoot(src); got != res.Root {
			t.Fatalf("verify.py: root %s, the collection's %s", got, res.Root)
		}
		l.emit("ingest", map[string]any{"bytes": len(raw), "sha256": hex.EncodeToString(sum[:]), "records": res.Records, "contigs": res.Contigs, "pages": res.Pages,
			"head_bytes": res.HeadBytes, "put_s": put.Seconds(), "import_s": imp.Seconds(), "alloc_object": a1 - a0, "alloc_collection": a2 - a1})

		// Cold first read after a restart: the head is read and parsed by the first query.
		sh, err := l.s.IntervalsShow(tree, 0, true)
		mustOK(t, err)
		pages := sh.PageList
		ivHeads.Lock()
		ivHeads.m, ivHeads.order = nil, nil
		ivHeads.Unlock()

		// Regions: contigs by their records, three widths, and two names that are not there.
		r := rand.New(rand.NewPCG(237, uint64(len(raw))))
		var total int64
		for _, c := range sh.Contigs {
			total += c.Records
		}
		pick := func() IntervalsContig {
			x := r.Int64N(total)
			for _, c := range sh.Contigs {
				if x -= c.Records; x < 0 {
					return c
				}
			}
			return sh.Contigs[0]
		}
		spans := map[string]int64{"1kb": 1000, "100kb": 100000, "10Mb": 10000000}
		var regions []string
		width := map[string]string{}
		for _, w := range []string{"1kb", "100kb", "10Mb"} {
			for range 100 {
				c := pick()
				hi := c.Length
				if hi == 0 { // no declared length: the end of the last page
					hi = pages[c.Page+c.Pages-1].MaxEnd
				}
				b := r.Int64N(max(hi, 1))
				x := fmt.Sprintf("%s:%d-%d", c.Name, b+1, b+spans[w])
				regions = append(regions, x)
				width[x] = w
			}
		}
		regions = append(regions, "chrNone:1-1000", "none")
		rf := filepath.Join(t.TempDir(), "regions.txt")
		mustOK(t, os.WriteFile(rf, []byte(strings.Join(regions, "\n")+"\n"), 0o644))

		// Native: one signed GET per region.
		native := map[string]df237Ans{}
		lat := map[string][]float64{}
		var nb int64
		for i, x := range regions {
			t0 := time.Now()
			resp, body, err := l.cfg.signAndDo(ctx, "GET", zeros3IntervalsPath+"?"+url.Values{"tree": {tree}, "region": {x}}.Encode(), nil, nil)
			mustOK(t, err)
			dt := time.Since(t0).Seconds()
			if resp.StatusCode != 200 {
				t.Fatalf("%s: %d %s", x, resp.StatusCode, body)
			}
			h := sha256.Sum256(body)
			native[x] = df237Ans{Region: x, Lines: bytes.Count(body, []byte("\n")), SHA256: hex.EncodeToString(h[:]), Seconds: dt}
			if i == 0 {
				l.emit("first", map[string]any{"system": "native", "seconds": dt})
			}
			lat[width[x]] = append(lat[width[x]], dt)
			nb += int64(len(body))
		}
		c := l.count.take()
		var pagesRead, bytesRead, lines int64
		for _, x := range regions {
			var q IntervalsQueried
			resp, body, err := l.cfg.signAndDo(ctx, "GET", zeros3IntervalsPath+"?"+url.Values{"tree": {tree}, "region": {x}, "count": {"1"}}.Encode(), nil, nil)
			mustOK(t, err)
			if resp.StatusCode != 200 || json.Unmarshal(body, &q) != nil {
				t.Fatal(string(body))
			}
			pagesRead, bytesRead, lines = pagesRead+int64(q.PagesRead), bytesRead+q.BytesRead, lines+q.Records
		}
		l.count.take()
		for _, w := range []string{"1kb", "100kb", "10Mb"} {
			l.emit("native", map[string]any{"width": w, "queries": len(lat[w]), "p50_ms": 1000 * df237Quant(lat[w], .5), "p99_ms": 1000 * df237Quant(lat[w], .99)})
		}
		l.emit("native_total", map[string]any{"queries": len(regions), "requests": c["native"][1], "bytes_sent": c["native"][0], "answer_bytes": nb, "lines": lines,
			"pages_read": pagesRead, "page_bytes_read": bytesRead})

		// The export, and a whole GET of the object.
		t0 = time.Now()
		resp, body, err := l.cfg.signAndDo(ctx, "GET", zeros3IntervalsPath+"/export?"+url.Values{"tree": {tree}}.Encode(), nil, nil)
		mustOK(t, err)
		ex := time.Since(t0)
		if resp.StatusCode != 200 || !bytes.Equal(body, raw) {
			t.Fatalf("the export is not the file: %d", resp.StatusCode)
		}
		t0 = time.Now()
		o, err := http.Get(l.presign("in"))
		mustOK(t, err)
		ob, _ := io.ReadAll(o.Body)
		o.Body.Close()
		og := time.Since(t0)
		if !bytes.Equal(ob, raw) {
			t.Fatal("the object")
		}
		l.count.take()
		l.emit("whole", map[string]any{"export_s": ex.Seconds(), "object_get_s": og.Seconds(), "bytes": len(raw)})

		// tabix: bgzip and index made by htslib, kept as two objects.
		gz := filepath.Join(t.TempDir(), "in.gz")
		cmd := exec.Command("python3", "-I", "-c", "import sys; sys.path.append('/root/.local/lib/python3.13/site-packages'); import pysam, shutil; shutil.copy(sys.argv[1], sys.argv[2][:-3]); pysam.tabix_index(sys.argv[2][:-3], preset=sys.argv[3], force=True)", src, gz, preset)
		cmd.Stderr = os.Stderr
		mustOK(t, cmd.Run())
		gzb, err := os.ReadFile(gz)
		mustOK(t, err)
		tbib, err := os.ReadFile(gz + ".tbi")
		mustOK(t, err)
		a3 := df237Alloc(l.dir)
		_, err = l.s.PutObject("lab", "in.gz", gzb, "", nil)
		mustOK(t, err)
		_, err = l.s.PutObject("lab", "in.gz.tbi", tbib, "", nil)
		mustOK(t, err)
		l.close()
		l.open()
		a4 := df237Alloc(l.dir)
		l.emit("tabix_files", map[string]any{"gz": len(gzb), "tbi": len(tbib), "alloc": a4 - a3})
		for _, mode := range []string{"cold", "warm"} {
			l.count.take()
			ans := df237Py(t, filepath.Join(code, "tabix_remote.py"), mode, l.presign("in.gz"), l.presign("in.gz.tbi"), rf)
			c := l.count.take()
			if len(ans) != len(regions) {
				t.Fatalf("tabix %s: %d answers", mode, len(ans))
			}
			lat := map[string][]float64{}
			bad := 0
			for _, a := range ans {
				if n := native[a.Region]; n.SHA256 != a.SHA256 || n.Lines != a.Lines {
					bad++
					if bad < 4 {
						t.Errorf("%s: tabix %d lines, native %d", a.Region, a.Lines, n.Lines)
					}
				}
				lat[width[a.Region]] = append(lat[width[a.Region]], a.Seconds)
				if a.Region == regions[0] && mode == "cold" {
					l.emit("first", map[string]any{"system": "tabix", "seconds": a.Seconds})
				}
			}
			for _, w := range []string{"1kb", "100kb", "10Mb"} {
				l.emit("tabix", map[string]any{"mode": mode, "width": w, "p50_ms": 1000 * df237Quant(lat[w], .5), "p99_ms": 1000 * df237Quant(lat[w], .99)})
			}
			l.emit("tabix_total", map[string]any{"mode": mode, "queries": len(ans), "differ": bad, "requests": c["gz"][1] + c["tbi"][1], "gz_bytes": c["gz"][0], "tbi_bytes": c["tbi"][0]})
		}

		// Parquet with DuckDB, a local file: row groups that statistics keep.
		for _, rows := range []int{8192, 131072} {
			pqf := filepath.Join(t.TempDir(), "in.parquet")
			ans := df237Py(t, filepath.Join(code, "parquet_model.py"), preset, src, rf, pqf, fmt.Sprint(rows))
			fi, _ := os.Stat(pqf)
			bad, groups, gbytes := 0, 0, int64(0)
			lat := map[string][]float64{}
			for _, a := range ans {
				if n := native[a.Region]; n.SHA256 != a.SHA256 {
					bad++
				}
				groups, gbytes = groups+a.Groups, gbytes+a.GBytes
				lat[width[a.Region]] = append(lat[width[a.Region]], a.Seconds)
			}
			l.emit("parquet", map[string]any{"rows_per_group": rows, "file_bytes": fi.Size(), "differ": bad, "groups_kept": groups, "group_bytes_kept": gbytes,
				"p50_1kb_ms": 1000 * df237Quant(lat["1kb"], .5), "p50_10Mb_ms": 1000 * df237Quant(lat["10Mb"], .5)})
		}

		// A release: 0.5% of records gone, 0.5% moved by a few bases, 0.2% new. The collection gets a change; the incumbents a new
		// object, and a new bgzip file and index.
		var recs [][]byte
		var head bytes.Buffer
		sc := bufio.NewScanner(bytes.NewReader(raw))
		sc.Buffer(nil, 1<<26)
		for sc.Scan() {
			x := sc.Bytes()
			if lay.comment(ivLine(x)) {
				if len(recs) == 0 {
					head.Write(x)
					head.WriteByte('\n')
				}
				continue
			}
			recs = append(recs, slices.Clone(x))
		}
		var rm []string
		var add bytes.Buffer
		for _, x := range recs {
			switch k := r.IntN(1000); {
			case k < 5:
				rm = append(rm, string(x))
			case k < 10:
				rm = append(rm, string(x))
				f := strings.Split(string(x), "\t")
				shift := func(i int) {
					var n int64
					fmt.Sscan(f[i], &n)
					f[i] = fmt.Sprint(n + 3)
				}
				switch preset {
				case "gff":
					shift(3)
					shift(4)
				case "bed":
					shift(1)
					shift(2)
				default:
					shift(1)
				}
				add.WriteString(strings.Join(f, "\t") + "\n")
			case k < 12:
				add.Write(recs[r.IntN(len(recs))])
				add.WriteByte('\n')
			}
		}
		slices.Sort(rm)
		rmU := slices.Compact(slices.Clone(rm))
		if len(rmU) != len(rm) {
			rm = rmU // a line that is there twice is removed once per line given; the lab removes each line once
		}
		a5 := df237Alloc(l.dir)
		t0 = time.Now()
		ch, err := l.s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Add: [][]byte{add.Bytes()}, Remove: rm})
		mustOK(t, err)
		cht := time.Since(t0)
		l.close()
		l.open()
		a6 := df237Alloc(l.dir)
		v, err := l.s.IntervalsVerify(ctx, tree, 0)
		mustOK(t, err)
		if !v.OK {
			t.Fatal(v.Problems)
		}
		var nb2 bytes.Buffer
		_, err = l.s.IntervalsExport(ctx, tree, 0, "", &nb2, nil)
		mustOK(t, err)
		next := nb2.Bytes()
		_, err = l.s.PutObject("lab", "next", next, "", nil)
		mustOK(t, err)
		fr, err := l.s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: newUUIDv7(), Create: true, Layout: &lay, Source: &ComposeSource{Bucket: "lab", Key: "next"}})
		mustOK(t, err)
		if got := pyRoot(ng0(t, next)); got != ch.Root {
			t.Fatalf("verify.py of the export: root %s, the change's %s", got, ch.Root)
		}
		if fr.Root != ch.Root {
			t.Fatalf("the change's root %s, a fresh import's %s", ch.Root, fr.Root)
		}
		l.emit("change", map[string]any{"removed": ch.Removed, "added": ch.Added, "change_s": cht.Seconds(), "pages": ch.Pages, "pages_read": ch.PagesRead, "pages_written": ch.PagesWritten,
			"item_bytes": ch.ItemBytes, "head_bytes": ch.HeadBytes, "alloc": a6 - a5, "export_bytes": len(next)})
		// The incumbents: the new file as an object (beside the old one), its bgzip and index.
		d0 := df237Alloc(l.dir)
		_, err = l.s.PutObject("lab", "in", next, "", nil) // a new version of the object; the old one stays in history
		mustOK(t, err)
		l.close()
		l.open()
		d1 := df237Alloc(l.dir)
		ng := filepath.Join(t.TempDir(), "next")
		mustOK(t, os.WriteFile(ng, next, 0o644))
		cmd = exec.Command("python3", "-I", "-c", "import sys; sys.path.append('/root/.local/lib/python3.13/site-packages'); import pysam; pysam.tabix_index(sys.argv[1], preset=sys.argv[2], force=True)", ng, preset)
		mustOK(t, cmd.Run())
		ngz, _ := os.ReadFile(ng + ".gz")
		ntbi, _ := os.ReadFile(ng + ".gz.tbi")
		_, err = l.s.PutObject("lab", "in.gz", ngz, "", nil)
		mustOK(t, err)
		_, err = l.s.PutObject("lab", "in.gz.tbi", ntbi, "", nil)
		mustOK(t, err)
		l.close()
		l.open()
		d2 := df237Alloc(l.dir)
		l.emit("change_incumbents", map[string]any{"object_alloc": d1 - d0, "bgzip_tabix_alloc": d2 - d1, "gz": len(ngz), "tbi": len(ntbi)})
		// Diff of the two generations: pages read.
		df, err := l.s.IntervalsDiff(ctx, IntervalsRef{Tree: tree, Generation: 1}, IntervalsRef{Tree: tree, Generation: 2}, 10)
		mustOK(t, err)
		l.emit("diff", map[string]any{"added": df.Added, "removed": df.Removed, "pages_read": df.PagesRead})
		// Retention: the first generation goes.
		must2(l.s.FileTreeRetain(tree, 1))
		mustOK(t, l.s.FileTreeDelete(fr.Tree))
		l.close()
		r0 := df237Alloc(l.dir)
		_, err = gcCollect(l.dir, true)
		mustOK(t, err)
		r1 := df237Alloc(l.dir)
		l.emit("retention", map[string]any{"before": r0, "after": r1})
		l.open()
		l.close()
		_ = sort.Strings
	}
}
