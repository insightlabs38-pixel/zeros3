//go:build f37lab

// F37 repair execution lab: damages a disposable copy of a built store,
// repairs it from a peer that runs as a separate `zeros3 serve` process
// behind an in-process latency/byte-counting proxy, and times the
// incumbent repairFromPeer against scoped prototypes. Every arm ends with an
// untimed correctness gate: a full deep Verify and a read of every current
// object against the build oracle.
//
//	F37_REP='{"src":"/data/st-syn","work":"/data/rep","bin":"/tmp/zeros3-pin","damage":"packs:4","seed":1,
//	          "arms":["incumbent","scoped","scoped-demand"],"rtt_ms":1,"reader":true,"out":"/data/rep.jsonl"}' \
//	  go test -tags f37lab -run TestF37Repair -v -timeout 0
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type f37RepCfg struct {
	Src     string   `json:"src"` // build output dir (store/, oracle.json, inv/)
	Work    string   `json:"work"`
	Bin     string   `json:"bin"`
	Damage  string   `json:"damage"` // packs:N | packfrac:F | corrupt:N
	Seed    uint64   `json:"seed"`
	Arms    []string `json:"arms"`
	RTTms   float64  `json:"rtt_ms"`
	Workers int      `json:"workers"`
	Reader  bool     `json:"reader"` // TTFR + foreground latency readers (off for CPU runs)
	Out     string   `json:"out"`
	Label   string   `json:"label"`
	Repeat  int      `json:"repeat"`
}

const f37AK, f37SK = "AKIAF37LABPEERACCESS", "F37LabPeerSecretKeyForRepairTests0123456"

// ---- peer process and proxy ------------------------------------------------------

type f37Proxy struct {
	rtt            time.Duration
	reqs, rspBytes atomic.Int64
	srv            *http.Server
	url            string
}

type f37CountBody struct {
	io.ReadCloser
	n *atomic.Int64
}

func (b f37CountBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.n.Add(int64(n))
	return n, err
}

type f37RT struct{ p *f37Proxy }

func (t f37RT) RoundTrip(r *http.Request) (*http.Response, error) {
	t.p.reqs.Add(1)
	if t.p.rtt > 0 {
		time.Sleep(t.p.rtt)
	}
	rsp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		rsp.Body = f37CountBody{rsp.Body, &t.p.rspBytes}
	}
	return rsp, err
}

func f37FreePort(t testing.TB) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	f37Must(t, err)
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// f37StartPeer serves dir with the pinned binary in its own process and puts
// a proxy in front of it (one injected round trip per request).
func f37StartPeer(t testing.TB, bin, dir string, rtt time.Duration) (*f37Proxy, func()) {
	port := f37FreePort(t)
	cmd := exec.Command(bin, "serve", "-store", dir, "-addr", fmt.Sprintf("127.0.0.1:%d", port),
		"-access-key", f37AK, "-secret-key", f37SK)
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	f37Must(t, cmd.Start())
	target := fmt.Sprintf("http://127.0.0.1:%d", port)
	for i := 0; i < 600; i++ {
		c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			c.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	p := &f37Proxy{rtt: rtt}
	u, _ := url.Parse(target)
	rp := httputil.NewSingleHostReverseProxy(u)
	rp.Transport = f37RT{p}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	f37Must(t, err)
	p.srv = &http.Server{Handler: rp}
	go p.srv.Serve(l)
	p.url = "http://" + l.Addr().String()
	return p, func() {
		p.srv.Close()
		cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() { cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			cmd.Process.Kill()
			<-done
		}
	}
}

// ---- damage ------------------------------------------------------------------------

type f37Damage struct {
	LostPacks    []string // pack file paths removed
	CorruptRecs  int
	CorruptPacks []string
}

func f37Copy(t testing.TB, src, dst string) {
	os.RemoveAll(dst)
	out, err := exec.Command("cp", "-a", src, dst).CombinedOutput()
	if err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
}

func f37ApplyDamage(t testing.TB, root, spec string, seed uint64) f37Damage {
	var d f37Damage
	files, err := listPackInventory(root, mustFormat(t, root))
	f37Must(t, err)
	sort.Slice(files, func(a, b int) bool { return files[a].path < files[b].path })
	r := rand.New(rand.NewPCG(seed, 7))
	kind, arg, _ := strings.Cut(spec, ":")
	switch kind {
	case "packs", "packfrac":
		n, _ := strconv.Atoi(arg)
		if kind == "packfrac" {
			f, _ := strconv.ParseFloat(arg, 64)
			n = max(1, int(f*float64(len(files))))
		}
		for _, i := range r.Perm(len(files))[:min(n, len(files))] {
			f37Must(t, os.Remove(files[i].path))
			d.LostPacks = append(d.LostPacks, files[i].path)
		}
	case "corrupt":
		n, _ := strconv.Atoi(arg)
		seen := map[string]bool{}
		for i := 0; i < n; i++ {
			f := files[r.IntN(len(files))]
			_, ents, err := loadPackFile(f.path)
			f37Must(t, err)
			e := ents[r.IntN(len(ents))]
			fh, err := os.OpenFile(f.path, os.O_RDWR, 0)
			f37Must(t, err)
			off := int64(e.off) + int64(r.IntN(max(1, int(e.stored))))
			b := []byte{0}
			fh.ReadAt(b, off)
			b[0] ^= 0x40
			fh.WriteAt(b, off)
			fh.Close()
			d.CorruptRecs++
			if !seen[f.path] {
				seen[f.path] = true
				d.CorruptPacks = append(d.CorruptPacks, f.path)
			}
		}
	default:
		t.Fatalf("unknown damage %q", spec)
	}
	return d
}

func mustFormat(t testing.TB, root string) int {
	b, err := os.ReadFile(filepath.Join(root, "FORMAT.json"))
	f37Must(t, err)
	var f struct {
		V int `json:"store_format_version"`
	}
	json.Unmarshal(b, &f)
	if f.V == 0 {
		s, err := OpenStoreShared(root)
		f37Must(t, err)
		defer s.Close()
		return s.formatSnapshot().StoreFormatVersion
	}
	return f.V
}

// ---- prototype: scoped repair -----------------------------------------------------

type f37Phase struct {
	DetectMs, FetchMs, VerifyMs float64
	Bad, Repaired, Rounds       int
	Fetched                     int64
	BulkErrs                    int
	BulkErr                     string
}

// f37ScopedRepair is the F37 prototype. Detection is a presence/length
// reachability pass (no payload hashing) plus a deep check of only the packs
// a scrub named (hint); fetch is the incumbent's bulk transfer; publication
// stages and fsyncs chunks as they arrive and publishes them in batches;
// verification deep-reads only the closures of affected roots and repeats
// the presence pass. priority orders digests needed by current objects (in
// key order) before the rest, so the first affected objects become readable
// early (demand-first).
func f37ScopedRepair(t testing.TB, s *Store, peer syncClientConfig, hint []string, workers int, priority bool) (f37Phase, error) {
	var ph f37Phase
	ctx := context.Background()
	s.purgeReadCaches()
	defer s.purgeReadCaches()
	disc, err := discoverZeroS3Sync(peer)
	if err != nil {
		return ph, err
	}
	caps, bulk := bulkCapsOf(disc)
	allBad := map[string]bool{}
	for round := 0; round < 4; round++ {
		ph.Rounds++
		t0 := time.Now()
		rr, err := s.computeReachability(false)
		if err != nil {
			return ph, err
		}
		// missing or unusable manifests (needs patch 01): fetch them by
		// their recorded digest first, then rescan so their closures are known
		if len(rr.unreadManifests) > 0 {
			ph.DetectMs += time.Since(t0).Seconds() * 1000
			tm := time.Now()
			fixed, mfails := s.repairManifestsFromPeer(repairConfig{Peer: peer, Workers: workers}, rr.unreadManifests)
			ph.Bad += len(rr.unreadManifests)
			ph.Repaired += fixed
			ph.FetchMs += time.Since(tm).Seconds() * 1000
			if len(mfails) > 0 {
				return ph, fmt.Errorf("manifests unresolved: %d", len(mfails))
			}
			s.purgeReadCaches()
			t0 = time.Now()
			if rr, err = s.computeReachability(false); err != nil {
				return ph, err
			}
		}
		var bad []syncChunkDescriptor
		for sha := range rr.ReferencedChunks {
			if !rr.ValidChunks[sha] {
				bad = append(bad, syncChunkDescriptor{SHA256: sha, Length: rr.ChunkLength[sha]})
			}
		}
		if round == 0 {
			for _, p := range hint {
				recs, layout := 0, false
				_, _, _ = verifyPackFileReport(p, nil, func(kind string, i int, e packEntry, _ error) {
					if i < 0 { // pack-level finding: no record named
						layout = layout || kind == "pack-layout" || kind == "pack-read"
						return
					}
					recs++
					h := hex.EncodeToString(e.sha[:])
					if !rr.ReferencedChunks[h] {
						return // a dead record: nothing references it, nothing to repair
					}
					bad = append(bad, syncChunkDescriptor{SHA256: h, Length: int64(e.logical)})
				})
				if layout && recs == 0 {
					// the pack's own index is unusable: the prototype does not
					// handle this case; the incumbent's deep scan does
					return ph, fmt.Errorf("pack-level damage in %s: out of the prototype's scope", filepath.Base(p))
				}
			}
		}
		slices.SortFunc(bad, func(a, b syncChunkDescriptor) int { return strings.Compare(a.SHA256, b.SHA256) })
		bad = slices.CompactFunc(bad, func(a, b syncChunkDescriptor) bool { return a.SHA256 == b.SHA256 })
		ph.DetectMs += time.Since(t0).Seconds() * 1000
		if len(bad) == 0 {
			break
		}
		if priority {
			order := f37DemandOrder(s, bad)
			slices.SortStableFunc(bad, func(a, b syncChunkDescriptor) int { return order[a.SHA256] - order[b.SHA256] })
		}
		ph.Bad += len(bad)
		t1 := time.Now()
		var mu sync.Mutex
		var staged []casStaged
		var fetched atomic.Int64
		publish := func(force bool) error {
			mu.Lock()
			if !force && len(staged) < 64 {
				mu.Unlock()
				return nil
			}
			batch := staged
			staged = nil
			mu.Unlock()
			if len(batch) == 0 {
				return nil
			}
			return s.casPublish(batch, true)
		}
		accept := func(want syncChunkDescriptor, data []byte) error {
			if want.Length > 0 && int64(len(data)) != want.Length {
				return fmt.Errorf("length %d want %d", len(data), want.Length)
			}
			sum, err := decodeHexSHA256(want.SHA256)
			if err != nil {
				return err
			}
			if sha256.Sum256(data) != sum {
				return fmt.Errorf("digest mismatch")
			}
			tmp, err := s.casStage(data)
			if err != nil {
				return err
			}
			if err := fsyncPath(tmp); err != nil {
				os.Remove(tmp)
				return err
			}
			fetched.Add(int64(len(data)))
			mu.Lock()
			staged = append(staged, casStaged{sum: sum, tmp: tmp})
			mu.Unlock()
			if priority {
				return publish(true) // demand-first: make each chunk visible at once
			}
			return publish(false)
		}
		var items []transferWork
		var failMu sync.Mutex
		var fails []string
		one := func(ctx context.Context, d syncChunkDescriptor) {
			data, err := fetchRepairChunk(ctx, peer, d.SHA256)
			if err == nil {
				err = accept(d, data)
			}
			if err != nil {
				failMu.Lock()
				fails = append(fails, d.SHA256+": "+err.Error())
				failMu.Unlock()
			}
		}
		if bulk {
			for _, batch := range planBulkBatches(bad, bulkPolicyFor(caps)) {
				items = append(items, transferWork{SHA256: batch[0].SHA256, Length: bulkDescriptorBytes(batch), Do: func(ctx context.Context) error {
					done := make([]bool, len(batch))
					berr := fetchBulkChunks(ctx, peer, batch, func(i int, data []byte) error {
						if err := accept(batch[i], data); err == nil {
							done[i] = true
						}
						return nil
					}, nil)
					if berr != nil {
						failMu.Lock()
						ph.BulkErrs++
						if ph.BulkErr == "" {
							ph.BulkErr = berr.Error()
						}
						failMu.Unlock()
					}
					for i := range batch {
						if !done[i] {
							one(ctx, batch[i])
						}
					}
					return nil
				}})
			}
		} else {
			for _, d := range bad {
				items = append(items, transferWork{SHA256: d.SHA256, Length: d.Length, Do: func(ctx context.Context) error { one(ctx, d); return nil }})
			}
		}
		w := workers
		if bulk {
			w = bulkWorkers(w)
		}
		runTransferWorkers(ctx, w, items, false)
		if err := publish(true); err != nil {
			return ph, err
		}
		ph.FetchMs += time.Since(t1).Seconds() * 1000
		ph.Fetched += fetched.Load()
		ph.Repaired += len(bad) - len(fails)
		for _, d := range bad {
			allBad[d.SHA256] = true
		}
		if len(fails) > 0 {
			return ph, fmt.Errorf("unresolved: %d (%s)", len(fails), fails[0])
		}
		s.purgeReadCaches()
	}
	// scoped verification: deep-read every chunk of every root that
	// references a repaired digest, then confirm presence everywhere
	t2 := time.Now()
	n, err := f37VerifyAffected(s, allBad)
	if err != nil {
		return ph, err
	}
	_ = n
	rr, err := s.computeReachability(false)
	if err != nil {
		return ph, err
	}
	for sha := range rr.ReferencedChunks {
		if !rr.ValidChunks[sha] {
			return ph, fmt.Errorf("still missing after repair: %s", sha)
		}
	}
	ph.VerifyMs = time.Since(t2).Seconds() * 1000
	return ph, nil
}

// f37DemandOrder ranks digests by the first current object (key order) and
// position that needs them; history-only digests come after.
func f37DemandOrder(s *Store, bad []syncChunkDescriptor) map[string]int {
	want := map[string]bool{}
	for _, d := range bad {
		want[d.SHA256] = true
	}
	order := map[string]int{}
	next := 0
	cur, _ := s.snapshotNamespace()
	sort.Slice(cur, func(a, b int) bool { return cur[a].key < cur[b].key })
	for _, o := range cur {
		man, err := s.readVerifiedManifest(o.entry.manifestUUID, o.entry.manifestSHA256)
		if err != nil {
			continue
		}
		for _, c := range s.rootDependencyChunks(man) {
			if want[c.SHA256] {
				if _, ok := order[c.SHA256]; !ok {
					order[c.SHA256] = next
					next++
				}
			}
		}
	}
	for _, d := range bad {
		if _, ok := order[d.SHA256]; !ok {
			order[d.SHA256] = 1 << 30
		}
	}
	return order
}

func f37VerifyAffected(s *Store, bad map[string]bool) (int, error) {
	if len(bad) == 0 {
		return 0, nil
	}
	checked := map[string]bool{}
	check := func(uuid string, sha [32]byte) error {
		man, err := s.readVerifiedManifest(uuid, sha)
		if err != nil {
			return err
		}
		deps := s.rootDependencyChunks(man)
		hit := false
		for _, c := range deps {
			if bad[c.SHA256] {
				hit = true
				break
			}
		}
		if !hit {
			return nil
		}
		for _, c := range deps {
			if checked[c.SHA256] {
				continue
			}
			checked[c.SHA256] = true
			sum, err := decodeHexSHA256(c.SHA256)
			if err != nil {
				return err
			}
			if _, err := s.casRead(sum); err != nil {
				return fmt.Errorf("affected chunk %s: %w", c.SHA256, err)
			}
		}
		return nil
	}
	cur, err := s.snapshotNamespace()
	if err != nil {
		return 0, err
	}
	for _, o := range cur {
		if err := check(o.entry.manifestUUID, o.entry.manifestSHA256); err != nil {
			return 0, err
		}
	}
	hist, err := s.snapshotHistory()
	if err != nil {
		return 0, err
	}
	for _, o := range hist {
		if err := check(o.entry.manifestUUID, o.entry.manifestSHA256); err != nil {
			return 0, err
		}
	}
	return len(checked), nil
}

// ---- readers -----------------------------------------------------------------------

type f37Readers struct {
	stop     chan struct{}
	wg       sync.WaitGroup
	ttfr     atomic.Int64 // ns from start, 0 = not yet
	mu       sync.Mutex
	lat      []float64 // foreground read latency, ms
	readErrs atomic.Int64
}

// f37StartReaders polls the affected key until it reads back correctly
// (time to first read) and reads unaffected keys in a loop (foreground
// latency while repair runs).
func f37StartReaders(s *Store, affected string, want [32]byte, fg []string, start time.Time) *f37Readers {
	r := &f37Readers{stop: make(chan struct{})}
	if affected != "" {
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			for {
				select {
				case <-r.stop:
					return
				default:
				}
				if b, err := df31Read(s, affected); err == nil && sha256.Sum256(b) == want {
					r.ttfr.Store(int64(time.Since(start)))
					return
				}
				time.Sleep(2 * time.Millisecond)
			}
		}()
	}
	if len(fg) > 0 {
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			i := 0
			for {
				select {
				case <-r.stop:
					return
				default:
				}
				t0 := time.Now()
				if _, err := df31Read(s, fg[i%len(fg)]); err != nil {
					r.readErrs.Add(1)
				}
				r.mu.Lock()
				r.lat = append(r.lat, time.Since(t0).Seconds()*1000)
				r.mu.Unlock()
				i++
				time.Sleep(5 * time.Millisecond)
			}
		}()
	}
	return r
}

func (r *f37Readers) close() { close(r.stop); r.wg.Wait() }

func f37Pct(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	return s[min(len(s)-1, int(q*float64(len(s))))]
}

func f37CPU() (user, sys float64) {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Nano()) / 1e9, float64(ru.Stime.Nano()) / 1e9
}

// ---- the experiment -----------------------------------------------------------------

func TestF37Repair(t *testing.T) {
	var c f37RepCfg
	f37Must(t, json.Unmarshal([]byte(os.Getenv("F37_REP")), &c))
	c.Workers = max(c.Workers, 8)
	c.Repeat = max(c.Repeat, 1)
	src := filepath.Join(c.Src, "store")
	ob, err := os.ReadFile(filepath.Join(c.Src, "oracle.json"))
	f37Must(t, err)
	var oracle map[string]string
	f37Must(t, json.Unmarshal(ob, &oracle))
	keys := slices.Sorted(func(yield func(string) bool) {
		for k := range oracle {
			if !yield(k) {
				return
			}
		}
	})
	f37Must(t, os.MkdirAll(c.Work, 0o755))
	peerDir := filepath.Join(c.Work, "peer")
	f37Copy(t, src, peerDir)
	proxy, stop := f37StartPeer(t, c.Bin, peerDir, time.Duration(c.RTTms*float64(time.Millisecond)))
	defer stop()
	peer := syncClientConfig{Endpoint: proxy.url, Creds: Credentials{AccessKeyID: f37AK, SecretAccessKey: f37SK}, Region: defaultRegion}
	out, err := os.OpenFile(c.Out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	f37Must(t, err)
	defer out.Close()
	for rep := 0; rep < c.Repeat; rep++ {
		// arms interleaved in a rotated order each repeat (paired: same damage)
		arms := slices.Clone(c.Arms)
		rot := rep % len(arms)
		arms = append(arms[rot:], arms[:rot]...)
		for _, arm := range arms {
			vdir := filepath.Join(c.Work, "victim")
			f37Copy(t, src, vdir)
			exec.Command("sync").Run()
			dmg := f37ApplyDamage(t, vdir, c.Damage, c.Seed+uint64(rep))
			row := map[string]any{"exp": "repair", "label": c.Label, "store": filepath.Base(c.Src), "damage": c.Damage, "seed": c.Seed + uint64(rep),
				"rep": rep, "arm": arm, "rtt_ms": c.RTTms, "workers": c.Workers, "reader": c.Reader,
				"lost_packs": len(dmg.LostPacks), "corrupt_recs": dmg.CorruptRecs}
			var st *Store
			st, err = OpenStoreShared(vdir)
			f37Must(t, err)
			// affected key for TTFR: the first current key that does not read back
			var affected string
			var want [32]byte
			var fg []string
			if c.Reader {
				for _, k := range keys {
					b, err := df31Read(st, k)
					w, _ := decodeHexSHA256(oracle[k])
					if err != nil || sha256.Sum256(b) != w {
						if affected == "" {
							affected, want = k, w
						}
					} else if len(fg) < 64 {
						fg = append(fg, k)
					}
				}
				st.purgeReadCaches()
				row["ttfr_key"] = affected
			}
			proxy.reqs.Store(0)
			proxy.rspBytes.Store(0)
			u0, s0 := f37CPU()
			start := time.Now()
			var rd *f37Readers
			if c.Reader {
				rd = f37StartReaders(st, affected, want, fg, start)
			}
			var repErr error
			switch arm {
			case "incumbent", "incumbent-aa": // the A/A pair: same arm twice
				stats, err := st.repairFromPeer(repairConfig{Peer: peer, Workers: c.Workers})
				repErr = err
				row["bad"] = stats.BadChunks
				row["bad_manifests"] = stats.BadManifests
				row["repaired"] = stats.Repaired
				row["unresolved"] = stats.Unresolved
				row["fetched_payload"] = stats.PayloadFetched
				row["post_ok"] = stats.PostRepairOK
			case "scoped", "scoped-demand", "scoped-full":
				ph, err := f37ScopedRepair(t, st, peer, dmg.CorruptPacks, c.Workers, arm == "scoped-demand")
				repErr = err
				if arm == "scoped-full" && err == nil {
					// matched guarantee: the incumbent's full deep verify,
					// inside the timed section
					tv := time.Now()
					st.purgeReadCaches()
					vr, verr := st.Verify(true)
					row["verify_full_ms"] = time.Since(tv).Seconds() * 1000
					if verr != nil || !vr.OK() {
						repErr = fmt.Errorf("full verify after scoped repair failed: %v", verr)
					}
				}
				row["bad"] = ph.Bad
				row["repaired"] = ph.Repaired
				row["fetched_payload"] = ph.Fetched
				row["bulk_errs"], row["bulk_err"] = ph.BulkErrs, ph.BulkErr
				row["detect_ms"], row["fetch_ms"], row["verify_ms"], row["rounds"] = ph.DetectMs, ph.FetchMs, ph.VerifyMs, ph.Rounds
			case "probe":
				// attribution of the incumbent's fixed costs on the damaged store
				t0 := time.Now()
				f, _, err := st.repairFindingsWithAuthority(true)
				repErr = err
				row["findings_ms"] = time.Since(t0).Seconds() * 1000
				row["bad"] = len(f)
				t1 := time.Now()
				_, err = st.computeReachability(false)
				row["presence_scan_ms"] = time.Since(t1).Seconds() * 1000
				t2 := time.Now()
				_, _ = st.Verify(true)
				row["deep_verify_ms"] = time.Since(t2).Seconds() * 1000
			default:
				t.Fatalf("unknown arm %s", arm)
			}
			wall := time.Since(start)
			u1, s1 := f37CPU()
			if rd != nil {
				// keep the TTFR reader running briefly if repair finished first
				deadline := time.Now().Add(2 * time.Second)
				for rd.ttfr.Load() == 0 && affected != "" && time.Now().Before(deadline) {
					time.Sleep(5 * time.Millisecond)
				}
				rd.close()
				if v := rd.ttfr.Load(); v > 0 {
					row["ttfr_ms"] = float64(v) / 1e6
				}
				row["fg_reads"] = len(rd.lat)
				row["fg_p50_ms"] = f37Pct(rd.lat, 0.5)
				row["fg_p99_ms"] = f37Pct(rd.lat, 0.99)
				row["fg_errors"] = rd.readErrs.Load()
			}
			row["wall_ms"] = wall.Seconds() * 1000
			row["cpu_user_s"], row["cpu_sys_s"] = u1-u0, s1-s0
			row["peer_requests"] = proxy.reqs.Load()
			row["peer_bytes"] = proxy.rspBytes.Load()
			if repErr != nil {
				row["error"] = repErr.Error()
			}
			// correctness gate (untimed)
			if arm != "probe" {
				st.purgeReadCaches()
				vr, err := st.Verify(true)
				ok := err == nil && vr.OK()
				bad := 0
				for _, k := range keys {
					b, err := df31Read(st, k)
					w, _ := decodeHexSHA256(oracle[k])
					if err != nil || sha256.Sum256(b) != w {
						bad++
					}
				}
				row["gate_verify_ok"] = ok
				row["gate_bad_objects"] = bad
				if !ok || bad > 0 {
					t.Errorf("%s: gate failed: verify %v bad objects %d err %v", arm, ok, bad, repErr)
				}
			}
			st.Close()
			b, _ := json.Marshal(row)
			out.Write(append(b, '\n'))
			t.Logf("%s", b)
		}
	}
	_ = bytes.MinRead
}
