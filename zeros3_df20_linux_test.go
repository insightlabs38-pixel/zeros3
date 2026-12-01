//go:build linux

package main

// DF20: write-path attribution and lifecycle write amplification.
//
// TestDF20Ingest measures foreground ingest through the signed HTTP server
// for one workload shape and client count. TestDF20Lifecycle replays
// version histories that arrive over epochs and applies one background
// policy (none, online compression, whole-store or scoped optimization,
// settle-delayed or deferred optimization) and accounts every byte the
// process writes, per phase, against the logical bytes acknowledged.
// Both are research harnesses: they skip unless their environment is set.
// See testing-harnesses/deep-frontier/DF20.

import (
	"archive/tar"
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type df20Fixture struct {
	object, family, set string
	size                int64
	sha                 string
}

// df20Fixtures reads the pinned fixture table; families keep table order,
// which is release order.
func df20Fixtures(t *testing.T) []df20Fixture {
	t.Helper()
	f, err := os.Open("testing-harnesses/deep-frontier/DF20/fixtures.tsv")
	mustOK(t, err)
	defer f.Close()
	var out []df20Fixture
	sc := bufio.NewScanner(f)
	for first := true; sc.Scan(); first = false {
		c := strings.Split(sc.Text(), "\t")
		if first {
			continue
		}
		n, err := strconv.ParseInt(c[6], 10, 64)
		mustOK(t, err)
		out = append(out, df20Fixture{object: c[0], family: c[1], set: c[2], size: n, sha: c[7]})
	}
	mustOK(t, sc.Err())
	return out
}

type df20Family struct {
	name     string
	versions [][]byte
}

// df20Load reads every fixture of set (or of the families named in only)
// from root and checks its pinned size and SHA-256.
func df20Load(t *testing.T, root, set string, only []string) []df20Family {
	t.Helper()
	var fams []df20Family
	for _, fx := range df20Fixtures(t) {
		if set != "" && fx.set != set || len(only) > 0 && !slices.Contains(only, fx.family) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, fx.object))
		mustOK(t, err)
		if s := sha256.Sum256(raw); int64(len(raw)) != fx.size || hex.EncodeToString(s[:]) != fx.sha {
			t.Fatalf("%s does not match its pinned digest", fx.object)
		}
		if len(fams) == 0 || fams[len(fams)-1].name != fx.family {
			fams = append(fams, df20Family{name: fx.family})
		}
		fams[len(fams)-1].versions = append(fams[len(fams)-1].versions, raw)
	}
	if len(fams) == 0 {
		t.Fatalf("no fixtures for set %q families %v", set, only)
	}
	return fams
}

// df20IO is /proc/self/io: wchar counts bytes passed to write calls,
// write_bytes bytes the process caused to be sent to storage (page-cache
// dirtying), cancelled bytes dirtied and then truncated or unlinked before
// writeback.
type df20IO struct {
	RChar     int64 `json:"rchar"`
	WChar     int64 `json:"wchar"`
	ReadB     int64 `json:"read_bytes"`
	WriteB    int64 `json:"write_bytes"`
	Cancelled int64 `json:"cancelled_write_bytes"`
	Syncs     int64 `json:"syscw"`
}

func df20ReadIO(t *testing.T) df20IO {
	t.Helper()
	raw, err := os.ReadFile("/proc/self/io")
	mustOK(t, err)
	var v df20IO
	for line := range strings.SplitSeq(string(raw), "\n") {
		name, val, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		n, _ := strconv.ParseInt(val, 10, 64)
		switch name {
		case "rchar":
			v.RChar = n
		case "wchar":
			v.WChar = n
		case "read_bytes":
			v.ReadB = n
		case "write_bytes":
			v.WriteB = n
		case "cancelled_write_bytes":
			v.Cancelled = n
		case "syscw":
			v.Syncs = n
		}
	}
	return v
}

func (a df20IO) sub(b df20IO) df20IO {
	return df20IO{a.RChar - b.RChar, a.WChar - b.WChar, a.ReadB - b.ReadB, a.WriteB - b.WriteB, a.Cancelled - b.Cancelled, a.Syncs - b.Syncs}
}

// df20HWM is the process's peak resident set (VmHWM) in bytes.
func df20HWM() int64 {
	raw, _ := os.ReadFile("/proc/self/status")
	for line := range strings.SplitSeq(string(raw), "\n") {
		if v, ok := strings.CutPrefix(line, "VmHWM:"); ok {
			n, _ := strconv.ParseInt(strings.TrimSuffix(strings.TrimSpace(v), " kB"), 10, 64)
			return n << 10
		}
	}
	return 0
}

func df20Emit(t *testing.T, kind string, row map[string]any) {
	t.Helper()
	row["kind"] = kind
	b, err := json.Marshal(row)
	mustOK(t, err)
	fmt.Println(kind, string(b))
	if out := os.Getenv("ZEROS3_DF20_OUT"); out != "" {
		f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		mustOK(t, err)
		_, err = f.Write(append(b, '\n'))
		mustOK(t, cmp.Or(err, f.Close()))
	}
}

// df20Client issues signed requests without calling t.Fatal off the test
// goroutine: errors come back to the caller.
type df20Client struct {
	t      *testing.T
	base   string
	signer testSigner
	http   *http.Client
}

func newDF20Client(t *testing.T, s *Store, conns int) (*df20Client, func()) {
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = conns + 2
	c := &df20Client{t: t, base: ts.URL, signer: signer, http: &http.Client{Transport: tr, Timeout: 10 * time.Minute}}
	return c, func() { tr.CloseIdleConnections(); ts.Close() }
}

func (c *df20Client) do(method, path string, body []byte) ([]byte, http.Header, error) {
	req, err := http.NewRequest(method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	signTestRequest(c.t, req, c.signer, req.URL.Path, req.URL.RawQuery, body, time.Now(), nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err == nil && resp.StatusCode/100 != 2 {
		err = fmt.Errorf("%s %s: status %d: %.200s", method, path, resp.StatusCode, data)
	}
	return data, resp.Header, err
}

// put stores body under key and checks the returned ETag (MD5 for a single
// part, the S3 multipart form otherwise).
func (c *df20Client) put(key string, body []byte, partSize int) error {
	if partSize <= 0 || len(body) <= partSize {
		_, h, err := c.do("PUT", "/b/"+key, body)
		if err == nil {
			if sum := md5.Sum(body); strings.Trim(h.Get("ETag"), `"`) != hex.EncodeToString(sum[:]) {
				err = fmt.Errorf("PUT %s: ETag %s", key, h.Get("ETag"))
			}
		}
		return err
	}
	data, _, err := c.do("POST", "/b/"+key+"?uploads", nil)
	if err != nil {
		return err
	}
	var init initiateMultipartUploadResult
	if err := xml.Unmarshal(data, &init); err != nil {
		return err
	}
	var parts []completedPartXML
	var whole [][]byte
	for off, n := 0, 1; off < len(body); off, n = off+partSize, n+1 {
		part := body[off:min(off+partSize, len(body))]
		_, h, err := c.do("PUT", fmt.Sprintf("/b/%s?partNumber=%d&uploadId=%s", key, n, init.UploadId), part)
		if err != nil {
			return err
		}
		parts = append(parts, completedPartXML{PartNumber: n, ETag: h.Get("ETag")})
		whole = append(whole, part)
	}
	req, err := xml.Marshal(completeMultipartUploadXML{Part: parts})
	if err != nil {
		return err
	}
	data, _, err = c.do("POST", fmt.Sprintf("/b/%s?uploadId=%s", key, init.UploadId), req)
	if err == nil && !bytes.Contains(data, []byte(manualMultipartETag(whole))) {
		err = fmt.Errorf("complete %s: unexpected ETag in %.200s", key, data)
	}
	return err
}

type df20Object struct {
	key string
	raw []byte
}

// df20Shape builds one ingest workload from the dev histories:
//
//	small    every regular tar member of the newest tar of each tar family
//	medium   every fixture object once, under distinct keys
//	history  every version in order under one key per family (overwrites)
//	large    each family's versions concatenated into one object
//	repeat   medium, twice (the second pass is fully duplicate content)
func df20Shape(t *testing.T, fams []df20Family, shape string) []df20Object {
	t.Helper()
	var out []df20Object
	switch shape {
	case "small":
		for _, f := range fams {
			if !strings.HasSuffix(f.name, "-tar") {
				continue
			}
			tr := tar.NewReader(bytes.NewReader(f.versions[len(f.versions)-1]))
			for {
				h, err := tr.Next()
				if err == io.EOF {
					break
				}
				mustOK(t, err)
				if h.Typeflag != tar.TypeReg || h.Size == 0 {
					continue
				}
				raw, err := io.ReadAll(tr)
				mustOK(t, err)
				out = append(out, df20Object{key: "small/" + f.name + "/" + h.Name, raw: raw})
			}
		}
	case "medium", "repeat":
		for _, f := range fams {
			for i, v := range f.versions {
				out = append(out, df20Object{key: fmt.Sprintf("medium/%s/%d", f.name, i), raw: v})
			}
		}
		if shape == "repeat" {
			n := len(out)
			for i := range n {
				out = append(out, df20Object{key: "again/" + out[i].key, raw: out[i].raw})
			}
		}
	case "history":
		for i := 0; ; i++ {
			more := false
			for _, f := range fams {
				if i < len(f.versions) {
					out = append(out, df20Object{key: "history/" + f.name, raw: f.versions[i]})
					more = true
				}
			}
			if !more {
				break
			}
		}
	case "large":
		for _, f := range fams {
			out = append(out, df20Object{key: "large/" + f.name, raw: bytes.Join(f.versions, nil)})
		}
	default:
		t.Fatalf("unknown shape %q", shape)
	}
	return out
}

// TestDF20Ingest drives ZEROS3_DF20_CLIENTS signed clients over one shape of
// the dev histories in ZEROS3_DF20_ROOT (ZEROS3_DF20_PART_MIB > 0 uploads
// objects above that size as multipart). History keeps per-key order: a key's
// versions go to the same client. ZEROS3_DF20_PROFILE=<file> writes a CPU
// profile of the measured interval.
func TestDF20Ingest(t *testing.T) {
	root := os.Getenv("ZEROS3_DF20_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_DF20_ROOT")
	}
	shape := cmp.Or(os.Getenv("ZEROS3_DF20_SHAPE"), "medium")
	clients := df19EnvInt("ZEROS3_DF20_CLIENTS", 1)
	partMiB := df19EnvInt("ZEROS3_DF20_PART_MIB", 0)
	fams := df20Load(t, root, cmp.Or(os.Getenv("ZEROS3_DF20_SET"), "dev"), nil)
	objs := df20Shape(t, fams, shape)
	var logical int64
	for _, o := range objs {
		logical += int64(len(o.raw))
	}
	dir := cmp.Or(os.Getenv("ZEROS3_DF20_STORE"), t.TempDir())
	s, err := openStoreWith(dir, true, true, false)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	c, stop := newDF20Client(t, s, clients)
	defer stop()

	// Assignment: a history key always lands on one client, in order.
	work := make([][]df20Object, clients)
	owner := map[string]int{}
	for i, o := range objs {
		w, ok := owner[o.key]
		if !ok {
			w = i % clients
			owner[o.key] = w
		}
		work[w] = append(work[w], o)
	}
	if p := os.Getenv("ZEROS3_DF20_PROFILE"); p != "" {
		f, err := os.Create(p)
		mustOK(t, err)
		mustOK(t, pprof.StartCPUProfile(f))
		defer func() { pprof.StopCPUProfile(); f.Close() }()
	}
	runtime.GC()
	var ms0, ms1 runtime.MemStats
	runtime.ReadMemStats(&ms0)
	io0, cpu0, t0 := df20ReadIO(t), fb13CPU(), time.Now()
	lat := make([][]int64, clients)
	errs := make([]error, clients)
	var wg sync.WaitGroup
	for w := range clients {
		wg.Go(func() {
			for _, o := range work[w] {
				start := time.Now()
				if err := c.put(o.key, o.raw, partMiB<<20); err != nil {
					errs[w] = err
					return
				}
				lat[w] = append(lat[w], time.Since(start).Nanoseconds())
			}
		})
	}
	wg.Wait()
	wall, cpu, iod := time.Since(t0), fb13CPU()-cpu0, df20ReadIO(t).sub(io0)
	runtime.ReadMemStats(&ms1)
	if p := os.Getenv("ZEROS3_DF20_PROFILE"); p != "" {
		pprof.StopCPUProfile()
	}
	for _, err := range errs {
		mustOK(t, err)
	}
	all := slices.Concat(lat...)
	// Every acknowledged key reads back exactly (newest version for history).
	newest := map[string][]byte{}
	for _, o := range objs {
		newest[o.key] = o.raw
	}
	for k, want := range newest {
		got, _, err := c.do("GET", "/b/"+k, nil)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("%s reads back differently", k)
		}
	}
	alloc, packs, _ := fb13Allocation(t, dir)
	pct := gf0Percentiles(slices.Clone(all))
	df20Emit(t, "DF20_INGEST", map[string]any{"shape": shape, "clients": clients, "part_mib": partMiB, "objects": len(objs),
		"logical": logical, "wall_ns": wall.Nanoseconds(), "cpu_ns": cpu.Nanoseconds(), "mb_per_s": float64(logical) / wall.Seconds() / 1e6,
		"cpu_ns_per_mib": float64(cpu.Nanoseconds()) / (float64(logical) / (1 << 20)), "p50_p95_p99_ns": pct, "io": iod,
		"alloc": alloc, "packs": packs, "heap_alloc_bytes": ms1.TotalAlloc - ms0.TotalAlloc, "gc_cycles": ms1.NumGC - ms0.NumGC,
		"vm_hwm": df20HWM(), "gomaxprocs": runtime.GOMAXPROCS(0)})
}

// df20Schedule staggers the families: family f receives its i-th version in
// epoch f*stagger+i, so in most epochs only some families change.
func df20Schedule(fams []df20Family, stagger int) [][][2]int {
	var epochs [][][2]int
	for f, fam := range fams {
		for i := range fam.versions {
			e := f*stagger + i
			for len(epochs) <= e {
				epochs = append(epochs, nil)
			}
			epochs[e] = append(epochs[e], [2]int{f, i})
		}
	}
	return epochs
}

// df20Maint is one online maintenance pass that removes dead data and
// compresses raw packs without a source budget: the background compression
// a store gets from `serve -maintenance all -maintenance-recompress-raw`.
func df20Maint() MaintOptions {
	o := defaultMaintOptions()
	o.MaxSourcePacks, o.RecompressRaw, o.MaxRewriteBytes, o.Wait = 0, true, 1<<40, time.Minute
	return o
}

// TestDF20Lifecycle replays the histories of ZEROS3_DF20_SET in
// ZEROS3_DF20_ROOT over staggered epochs (ZEROS3_DF20_STAGGER, default 4)
// under background policy ZEROS3_DF20_POLICY:
//
//	raw       nothing in the background
//	compress  one online maintenance pass (gc, repack, raw compression) per epoch
//	eager     whole-store optimization and archive placement every epoch
//	scoped    optimization of each changed family only, then placement, every epoch
//	settle    compress every epoch; optimize a family once it has been quiet
//	          for ZEROS3_DF20_SETTLE epochs (default 2) since its last version
//	deferred  compress every epoch; optimize everything once, after the last epoch
//	lazy      nothing per epoch; optimize then place once, after the last epoch
//
// Every policy ends with a prune to ZEROS3_DF20_KEEP versions per key
// (default 2) and a final maintenance pass, then verifies the store deeply
// and reads every retained version back. A placement step (the archive
// placement of DF3-DF19: gc, repack -compression auto, compact) follows each
// optimization; ZEROS3_DF20_PLACE=incremental uses the incremental
// placement instead.
func TestDF20Lifecycle(t *testing.T) {
	root := os.Getenv("ZEROS3_DF20_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_DF20_ROOT")
	}
	set := cmp.Or(os.Getenv("ZEROS3_DF20_SET"), "dev")
	policy := cmp.Or(os.Getenv("ZEROS3_DF20_POLICY"), "raw")
	place := cmp.Or(os.Getenv("ZEROS3_DF20_PLACE"), "full")
	stagger := df19EnvInt("ZEROS3_DF20_STAGGER", 4)
	settle := df19EnvInt("ZEROS3_DF20_SETTLE", 2)
	keep := df19EnvInt("ZEROS3_DF20_KEEP", 2)
	var only []string
	if v := os.Getenv("ZEROS3_DF20_FAMILIES"); v != "" {
		only = strings.Split(v, ",")
	}
	fams := df20Load(t, root, set, only)
	epochs := df20Schedule(fams, stagger)
	dir := cmp.Or(os.Getenv("ZEROS3_DF20_STORE"), t.TempDir())
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	s.writeBinaryManifests = true
	mustOK(t, s.ensureFeature(agFeature))
	c, stop := newDF20Client(t, s, 1)
	defer stop()
	pol := df15DeltaPolicy()
	pol.AuthPolicy.Apply = true

	var logical int64
	total := df20IO{}
	var totalCPU, fgCPU, fgWall time.Duration
	phase := func(epoch int, name string, fn func() any) {
		t.Helper()
		io0, cpu0, t0 := df20ReadIO(t), fb13CPU(), time.Now()
		rep := fn()
		wall, cpu, d := time.Since(t0), fb13CPU()-cpu0, df20ReadIO(t).sub(io0)
		total = df20IO{total.RChar + d.RChar, total.WChar + d.WChar, total.ReadB + d.ReadB, total.WriteB + d.WriteB, total.Cancelled + d.Cancelled, total.Syncs + d.Syncs}
		totalCPU += cpu
		if name == "put" {
			fgCPU += cpu
			fgWall += wall
		}
		alloc, packs, _ := fb13Allocation(t, dir)
		df20Emit(t, "DF20_PHASE", map[string]any{"set": set, "policy": policy, "place": place, "epoch": epoch, "phase": name,
			"wall_ns": wall.Nanoseconds(), "cpu_ns": cpu.Nanoseconds(), "io": d, "alloc": alloc, "packs": packs,
			"logical_in": logical, "vm_hwm": df20HWM(), "report": rep})
	}
	maint := func(epoch int) {
		phase(epoch, "maint", func() any {
			rep, err := s.maintainOnline(t.Context(), df20Maint())
			mustOK(t, err)
			return map[string]any{"bytes_written": rep.BytesWritten, "packs_written": rep.PacksWritten, "records_copied": rep.RecordsCopied,
				"raw_candidate": rep.RawCandidateBytes, "raw_declined": rep.RawDeclined, "rewrite_source": rep.RewriteSourceBytes, "dead_source": rep.DeadSourceBytes}
		})
	}
	optimize := func(epoch int, scope []int) {
		for _, f := range scope {
			p := pol
			name := "optimize"
			if f >= 0 {
				p.AuthPolicy.Prefix = "h/" + fams[f].name
				name = "optimize:" + fams[f].name
			}
			phase(epoch, name, func() any {
				ctx, cancel := context.WithTimeout(t.Context(), 90*time.Minute)
				defer cancel()
				rep, err := s.AuthorityOptimize(ctx, p)
				mustOK(t, err)
				if rep.Failed != 0 {
					t.Fatalf("optimizer publication failed: %+v", rep.Changes)
				}
				return map[string]any{"nodes": rep.Nodes, "changes": len(rep.Changes), "applied": rep.Applied, "candidate_s": rep.CandidateSeconds,
					"search_s": rep.SearchSeconds, "apply_s": rep.ApplySeconds, "heap_mib": rep.HeapMiB}
			})
		}
		phase(epoch, "place", func() any {
			fin, err := df20Place(t.Context(), s, place, pol)
			mustOK(t, err)
			return fin
		})
	}
	lastChange := make([]int, len(fams))
	optimizedAt := make([]int, len(fams))
	for f := range fams {
		lastChange[f], optimizedAt[f] = -1, -1
	}
	for e, arrivals := range epochs {
		phase(e, "put", func() any {
			for _, a := range arrivals {
				raw := fams[a[0]].versions[a[1]]
				mustOK(t, c.put(fmt.Sprintf("h/%s/v", fams[a[0]].name), raw, 0))
				logical += int64(len(raw))
				lastChange[a[0]] = e
			}
			return map[string]any{"arrivals": len(arrivals)}
		})
		var dirty []int
		for _, a := range arrivals {
			dirty = append(dirty, a[0])
		}
		switch policy {
		case "raw", "lazy":
		case "compress", "deferred":
			maint(e)
		case "eager":
			optimize(e, []int{-1})
		case "scoped":
			optimize(e, dirty)
		case "settle":
			maint(e)
			var ready []int
			for f := range fams {
				if lastChange[f] >= 0 && e-lastChange[f] >= settle && optimizedAt[f] < lastChange[f] {
					ready = append(ready, f)
					optimizedAt[f] = e
				}
			}
			if len(ready) > 0 {
				optimize(e, ready)
			}
		default:
			t.Fatalf("unknown policy %q", policy)
		}
	}
	end := len(epochs)
	switch policy {
	case "deferred", "lazy":
		optimize(end, []int{-1})
	case "settle":
		var rest []int
		for f := range fams {
			if optimizedAt[f] < lastChange[f] {
				rest = append(rest, f)
			}
		}
		if len(rest) > 0 {
			optimize(end, rest)
		}
	}
	phase(end, "prune", func() any {
		s.maintPruneHistory(keep)
		return nil
	})
	maint(end)
	beforeVerify := total
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
	// Every retained version reads back exactly.
	retained := 0
	for _, f := range fams {
		key := "h/" + f.name + "/v"
		vs, err := df20Versions(s, key)
		mustOK(t, err)
		for _, v := range vs {
			got := df20ReadVersion(t, s, v)
			ok := false
			for _, want := range f.versions {
				if bytes.Equal(got, want) {
					ok = true
					break
				}
			}
			if !ok {
				t.Fatalf("%s version %v reads back no acknowledged content", key, v)
			}
			retained++
		}
	}
	alloc, packs, _ := fb13Allocation(t, dir)
	forms := map[string]int{}
	for _, f := range fams {
		for _, v := range f.versions {
			rec, err := s.authLoad(sha256.Sum256(v))
			mustOK(t, err)
			name := "cdc"
			if rec != nil {
				name = authFormName(rec.Form)
			}
			forms[name]++
		}
	}
	df20Emit(t, "DF20_LIFECYCLE", map[string]any{"set": set, "policy": policy, "place": place, "stagger": stagger, "settle": settle, "keep": keep,
		"epochs": len(epochs), "logical_in": logical, "io": beforeVerify, "cpu_ns": totalCPU.Nanoseconds(), "fg_cpu_ns": fgCPU.Nanoseconds(),
		"fg_wall_ns": fgWall.Nanoseconds(), "write_amp": float64(beforeVerify.WriteB-beforeVerify.Cancelled) / float64(logical),
		"wchar_amp": float64(beforeVerify.WChar) / float64(logical), "alloc": alloc, "packs": packs, "retained_versions": retained,
		"forms": forms, "vm_hwm": df20HWM()})
}

// df20Versions lists the retained history of key (archived versions plus the
// current object) as manifest identities.
func df20Versions(s *Store, key string) ([]historyVersionEntry, error) {
	rows, err := s.historyRows("b", "", key)
	if err != nil {
		return nil, err
	}
	var out []historyVersionEntry
	for _, r := range rows[key] {
		out = append(out, *r)
	}
	cur, err := s.lookupObject("b", key)
	if err == nil && cur != nil {
		out = append(out, historyVersionEntry{manifestUUID: cur.manifestUUID, manifestSHA256: cur.manifestSHA256, size: cur.size})
	}
	return out, nil
}

func df20ReadVersion(t *testing.T, s *Store, v historyVersionEntry) []byte {
	t.Helper()
	man, err := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
	mustOK(t, err)
	return repReadAll(t, s, man, byteRange{0, man.TotalLength - 1})
}

// df20Place runs the placement that follows an optimization pass: "full" is
// the archive placement DF3-DF19 use (gc, repack of every partly dead or raw
// pack with recompression, compaction, gc); "incremental" is the same with
// repackOptions.MinBenefit (ZEROS3_DF20_MIN_BENEFIT percent, default 25).
func df20Place(ctx context.Context, s *Store, mode string, pol OptimizePolicy) (any, error) {
	switch mode {
	case "full":
		return s.finishAuthorityArchivePlacement(ctx, pol.ReserveFreeBytes, pol.PackSmall, pol.MigrationWeight)
	case "incremental":
		return s.placeAuthorityArchive(ctx, pol.ReserveFreeBytes, pol.PackSmall, pol.MigrationWeight, df20MinBenefit())
	}
	return nil, fmt.Errorf("unknown placement %q", mode)
}

func df20MinBenefit() float64 {
	return float64(df19EnvInt("ZEROS3_DF20_MIN_BENEFIT", 25)) / 100
}
