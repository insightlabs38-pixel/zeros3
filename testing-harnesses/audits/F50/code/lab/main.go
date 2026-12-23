package main

// F50 research lab client (stdlib only, research harness; not part of the engine).
//
// Drives one or more loopback ZeroS3 owner processes ("partitions") through a stateless
// router that maps a bucket (or a key) to its owner. Every acknowledged PUT is recorded in an
// exact oracle (bucket/key -> SHA-256 of the bytes written); verify GETs every oracle entry.
//
// Optional reference log (-replog): after the owner acknowledges a PUT, the client acts as the
// leader of a fixed-membership metadata log and appends a reference record (bucket, key, size,
// SHA-256, ETag) to its own file plus every follower; the operation counts as acknowledged only
// when the leader's fsync and a majority (followers+1)/2 of followers have acknowledged. With
// -replog-payload the record carries the whole body instead (a full-payload log). This measures
// the steady-state cost floor of a replicated log with a fixed leader: there is no election,
// no term, no membership change, so it is not consensus and claims no failover.
//
// Cut mode (-cut-at N): after N acknowledged operations the router takes a write barrier (waits
// for in-flight operations, blocks new ones), asks every partition for snapshots of its buckets
// (one snapshot per bucket, or one group request with -cut-group), records the oracle at the cut,
// releases the barrier and reports the pause. Snapshots are checked later (mode checkcut).

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	endpointsF = flag.String("endpoints", "http://127.0.0.1:9101", "comma-separated owner endpoints (partition i = entry i)")
	routeF     = flag.String("route", "bucket", "bucket | key: what the router hashes to pick a partition")
	specF      = flag.String("spec", "", "workload spec (JSON)")
	concF      = flag.Int("conc", 16, "concurrent client operations")
	modeF      = flag.String("mode", "load", "load | verify | replica | checkcut")
	oracleF    = flag.String("oracle", "", "oracle file (written by load, read by verify)")
	labelF     = flag.String("label", "", "run label")
	replogF    = flag.String("replog", "", "leader log file,follower addr,follower addr...: reference-log arm")
	replogPay  = flag.Bool("replog-payload", false, "reference log carries the whole body (full-payload log arm)")
	listenF    = flag.String("listen", "127.0.0.1:9201", "replica mode: listen address")
	replFileF  = flag.String("file", "", "replica mode: log file")
	cutAtF     = flag.Int("cut-at", 0, "take a cross-partition cut after this many acknowledged operations (0: none)")
	cutGroupF  = flag.Bool("cut-group", false, "cut: one group snapshot request per partition (candidate endpoint)")
	cutOutF    = flag.String("cut-out", "", "cut: write the cut record here")
	seedF      = flag.Int64("seed", 1, "synthetic workload seed")
	timelineF  = flag.String("timeline", "", "write one line per operation: ms since start, partition, 1 acknowledged / 0 failed")
	retryF     = flag.Duration("retry-for", 0, "retry a failed PUT for up to this long (fault runs: the owner may be restarting)")
	mapF       = flag.String("map", "", "explicit partition map bucket=index,... (bucket routing; unlisted buckets hash)")
	pmap       = map[string]int{}
	cli        = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 512, MaxConnsPerHost: 512, DisableCompression: true}, Timeout: 300 * time.Second}
	sg         = signer{"AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01", "us-east-1"}
	endpoints  []string
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "f50lab:", err)
		os.Exit(1)
	}
}

func part(bucket, key string) int {
	if p, ok := pmap[bucket]; ok && *routeF == "bucket" {
		return p
	}
	h := fnv.New64a()
	h.Write([]byte(bucket))
	if *routeF == "key" {
		h.Write([]byte{0})
		h.Write([]byte(key))
	}
	return int(h.Sum64() % uint64(len(endpoints)))
}

func do(ep, method, path string, body []byte, hdr map[string]string) (int, []byte, time.Duration, error) {
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequest(method, ep+path, bytes.NewReader(body))
		if err != nil {
			return 0, nil, 0, err
		}
		req.ContentLength = int64(len(body))
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		sg.sign(req, body)
		t0 := time.Now()
		resp, err := cli.Do(req)
		if err != nil {
			return 0, nil, time.Since(t0), err
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		d := time.Since(t0)
		if err != nil {
			return 0, nil, d, err
		}
		if resp.StatusCode == 503 && attempt < 50 {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		return resp.StatusCode, b, d, nil
	}
}

// ---- workload -----------------------------------------------------------------

type specItem struct {
	Kind     string  `json:"kind"`     // hist | small | large | volume-like: see below
	Bucket   string  `json:"bucket"`   // hist: target bucket
	Dir      string  `json:"dir"`      // hist: directory of version subdirectories 00, 01, ...
	Versions int     `json:"versions"` // hist: how many versions (0: all)
	Buckets  int     `json:"buckets"`  // small/large: number of buckets b00..
	Prefix   string  `json:"prefix"`   // small/large: bucket name prefix
	N        int     `json:"n"`        // small/large: objects
	Size     int     `json:"size"`     // small/large: bytes per object
	Zipf     float64 `json:"zipf"`     // small/large: bucket skew exponent (0: uniform)
	Seed     int64   `json:"seed"`     // small/large: workload seed (0: -seed)
	Phase    int     `json:"phase"`    // hist: first phase (a later offset ingests this bucket after the others)
}

type op struct {
	bucket, key string
	file        string // authentic body, or "" for synthetic
	size        int
	seed        int64
	phase       int
}

func (o *op) body() []byte {
	if o.file != "" {
		b, err := os.ReadFile(o.file)
		must(err)
		return b
	}
	b := make([]byte, o.size)
	rand.New(rand.NewSource(o.seed)).Read(b)
	return b
}

// buildOps returns phases: within a phase no key repeats, so ops of a phase may run concurrently;
// phases run in order (version v of every hist bucket is phase v; synthetic items are one phase).
func buildOps(items []specItem) ([][]*op, []string) {
	var phases [][]*op
	add := func(p int, o *op) {
		for len(phases) <= p {
			phases = append(phases, nil)
		}
		o.phase = p
		phases[p] = append(phases[p], o)
	}
	bset := map[string]bool{}
	for _, it := range items {
		switch it.Kind {
		case "hist":
			vs, err := os.ReadDir(it.Dir)
			must(err)
			var vdirs []string
			for _, v := range vs {
				if v.IsDir() {
					vdirs = append(vdirs, v.Name())
				}
			}
			sort.Strings(vdirs)
			if it.Versions > 0 && it.Versions < len(vdirs) {
				vdirs = vdirs[:it.Versions]
			}
			bset[it.Bucket] = true
			for vi, v := range vdirs {
				fs, err := os.ReadDir(filepath.Join(it.Dir, v))
				must(err)
				for _, f := range fs {
					if f.Type().IsRegular() {
						add(it.Phase+vi, &op{bucket: it.Bucket, key: f.Name(), file: filepath.Join(it.Dir, v, f.Name())})
					}
				}
			}
		case "small", "large":
			seed := *seedF
			if it.Seed != 0 {
				seed = it.Seed
			}
			r := rand.New(rand.NewSource(seed))
			var z *rand.Zipf
			if it.Zipf > 1 {
				z = rand.NewZipf(r, it.Zipf, 1, uint64(it.Buckets-1))
			}
			for b := 0; b < it.Buckets; b++ {
				bset[fmt.Sprintf("%s%02d", it.Prefix, b)] = true
			}
			for i := 0; i < it.N; i++ {
				b := r.Intn(it.Buckets)
				if z != nil {
					b = int(z.Uint64())
				}
				add(0, &op{bucket: fmt.Sprintf("%s%02d", it.Prefix, b), key: fmt.Sprintf("o%07d", i), size: it.Size, seed: seed*1000003 + int64(i)})
			}
		default:
			must(fmt.Errorf("unknown kind %q", it.Kind))
		}
	}
	var bs []string
	for b := range bset {
		bs = append(bs, b)
	}
	sort.Strings(bs)
	return phases, bs
}

// ---- reference log (leader side) ------------------------------------------------

type repLog struct {
	mu      sync.Mutex
	f       *os.File
	pending []chan error
	buf     []byte
	peers   []*peer
	bytes   atomic.Int64
	syncs   atomic.Int64
}

type peer struct {
	mu   sync.Mutex
	conn net.Conn
	w    *bufio.Writer
	r    *bufio.Reader
	wait []chan error
}

func openRepLog(spec string) *repLog {
	parts := strings.Split(spec, ",")
	f, err := os.OpenFile(parts[0], os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0600)
	must(err)
	l := &repLog{f: f}
	for _, a := range parts[1:] {
		c, err := net.Dial("tcp", a)
		must(err)
		p := &peer{conn: c, w: bufio.NewWriterSize(c, 1<<20), r: bufio.NewReader(c)}
		l.peers = append(l.peers, p)
		go p.readAcks()
	}
	go l.flusher()
	return l
}

func (p *peer) readAcks() {
	for {
		var b [8]byte
		if _, err := io.ReadFull(p.r, b[:]); err != nil {
			return
		}
		n := binary.BigEndian.Uint64(b[:]) // records made durable by this ack
		p.mu.Lock()
		for i := uint64(0); i < n && len(p.wait) > 0; i++ {
			p.wait[0] <- nil
			p.wait = p.wait[1:]
		}
		p.mu.Unlock()
	}
}

func (p *peer) send(rec []byte) chan error {
	ch := make(chan error, 1)
	p.mu.Lock()
	var h [4]byte
	binary.BigEndian.PutUint32(h[:], uint32(len(rec)))
	p.w.Write(h[:])
	p.w.Write(rec)
	p.w.Flush()
	p.wait = append(p.wait, ch)
	p.mu.Unlock()
	return ch
}

// local group commit: one write+fsync per batch of pending records
func (l *repLog) flusher() {
	for {
		l.mu.Lock()
		if len(l.pending) == 0 {
			l.mu.Unlock()
			time.Sleep(50 * time.Microsecond)
			continue
		}
		buf, pend := l.buf, l.pending
		l.buf, l.pending = nil, nil
		l.mu.Unlock()
		_, err := l.f.Write(buf)
		if err == nil {
			err = l.f.Sync()
		}
		l.syncs.Add(1)
		for _, c := range pend {
			c <- err
		}
	}
}

func (l *repLog) append(rec []byte) error {
	local := make(chan error, 1)
	l.mu.Lock()
	var h [4]byte
	binary.BigEndian.PutUint32(h[:], uint32(len(rec)))
	l.buf = append(append(l.buf, h[:]...), rec...)
	l.pending = append(l.pending, local)
	l.mu.Unlock()
	l.bytes.Add(int64(len(rec) + 4))
	var acks []chan error
	for _, p := range l.peers {
		acks = append(acks, p.send(rec))
	}
	if err := <-local; err != nil {
		return err
	}
	need := (len(l.peers) + 1) / 2 // with the leader: a majority of len(peers)+1
	got := make(chan error, len(acks))
	for _, a := range acks {
		go func(a chan error) { got <- <-a }(a)
	}
	for i := 0; i < need; i++ {
		if err := <-got; err != nil {
			return err
		}
	}
	return nil
}

// ---- replica (follower) mode ----------------------------------------------------

func runReplica() {
	f, err := os.OpenFile(*replFileF, os.O_CREATE|os.O_WRONLY|os.O_APPEND|os.O_TRUNC, 0600)
	must(err)
	ln, err := net.Listen("tcp", *listenF)
	must(err)
	for {
		c, err := ln.Accept()
		must(err)
		go func(c net.Conn) {
			r := bufio.NewReaderSize(c, 1<<20)
			recs := make(chan []byte, 65536)
			go func() { // group commit: write+fsync whatever arrived, then ack the count
				for first := range recs {
					buf := append([]byte(nil), first...)
					n := uint64(1)
				more:
					for {
						select {
						case b := <-recs:
							buf = append(buf, b...)
							n++
						default:
							break more
						}
					}
					if _, err := f.Write(buf); err != nil {
						must(err)
					}
					must(f.Sync())
					var a [8]byte
					binary.BigEndian.PutUint64(a[:], n)
					c.Write(a[:])
				}
			}()
			for {
				var h [4]byte
				if _, err := io.ReadFull(r, h[:]); err != nil {
					close(recs)
					return
				}
				rec := make([]byte, 4+binary.BigEndian.Uint32(h[:]))
				copy(rec, h[:])
				if _, err := io.ReadFull(r, rec[4:]); err != nil {
					close(recs)
					return
				}
				recs <- rec
			}
		}(c)
	}
}

// ---- load -------------------------------------------------------------------------

type result struct {
	Label        string             `json:"label"`
	Partitions   int                `json:"partitions"`
	Route        string             `json:"route"`
	Conc         int                `json:"conc"`
	Ops          int64              `json:"ops"`
	Bytes        int64              `json:"bytes"`
	WallS        float64            `json:"wall_s"`
	OpsPerS      float64            `json:"ops_per_s"`
	MBPerS       float64            `json:"mb_per_s"`
	LatMs        map[string]float64 `json:"lat_ms"`
	PerPartOps   []int64            `json:"per_partition_ops"`
	PerPartErr   []int64            `json:"per_partition_errors"`
	Errors       int64              `json:"errors"`
	RepLogBytes  int64              `json:"replog_bytes,omitempty"`
	RepLogSyncs  int64              `json:"replog_leader_syncs,omitempty"`
	CutPauseMs   float64            `json:"cut_pause_ms,omitempty"`
	CutSnapshots int                `json:"cut_snapshots,omitempty"`
}

type cutRecord struct {
	Taken     string                       `json:"taken"`
	PauseMs   float64                      `json:"pause_ms"`
	Group     bool                         `json:"group"`
	Snapshots map[string]map[string]string `json:"snapshots"` // endpoint -> bucket -> snapshot id
	Seqs      map[string]uint64            `json:"journal_seq,omitempty"`
	Oracle    map[string]string            `json:"oracle"` // bucket/key -> sha256 at the cut
	Buckets   []string                     `json:"buckets"`
}

func quant(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	i := int(math.Ceil(q*float64(len(xs)))) - 1
	if i < 0 {
		i = 0
	}
	return xs[i]
}

func ensureBuckets(bs []string) {
	for _, b := range bs {
		ep := endpoints[part(b, "")]
		if *routeF == "key" { // every partition may hold keys of every bucket
			for _, e := range endpoints {
				st, body, _, err := do(e, "PUT", "/"+b, nil, nil)
				if err != nil || (st != 200 && st != 409) {
					must(fmt.Errorf("create bucket %s on %s: %d %v %s", b, e, st, err, body))
				}
			}
			continue
		}
		st, body, _, err := do(ep, "PUT", "/"+b, nil, nil)
		if err != nil || (st != 200 && st != 409) {
			must(fmt.Errorf("create bucket %s: %d %v %s", b, st, err, body))
		}
	}
}

func snapshotCreate(ep string, buckets []string, group bool) (map[string]string, uint64) {
	out := map[string]string{}
	if group {
		type scope struct {
			Bucket string `json:"bucket"`
			Prefix string `json:"prefix"`
		}
		var req struct {
			Scopes []scope `json:"scopes"`
		}
		for _, b := range buckets {
			req.Scopes = append(req.Scopes, scope{Bucket: b})
		}
		body, _ := json.Marshal(req)
		st, rb, _, err := do(ep, "POST", "/_zeros3/v1/snapshot/create-group", body, map[string]string{"Content-Type": "application/json"})
		if err != nil || st != 200 {
			must(fmt.Errorf("group snapshot on %s: %d %v %s", ep, st, err, rb))
		}
		var resp struct {
			JournalSeq uint64 `json:"journal_seq"`
			Snapshots  []struct {
				ID     string `json:"snapshot_id"`
				Bucket string `json:"source_bucket"`
			} `json:"snapshots"`
		}
		must(json.Unmarshal(rb, &resp))
		for _, s := range resp.Snapshots {
			out[s.Bucket] = s.ID
		}
		return out, resp.JournalSeq
	}
	for _, b := range buckets {
		body, _ := json.Marshal(map[string]string{"bucket": b, "prefix": ""})
		st, rb, _, err := do(ep, "POST", "/_zeros3/v1/snapshot/create", body, map[string]string{"Content-Type": "application/json"})
		if err != nil || st != 200 {
			must(fmt.Errorf("snapshot %s on %s: %d %v %s", b, ep, st, err, rb))
		}
		var s struct {
			ID string `json:"snapshot_id"`
		}
		must(json.Unmarshal(rb, &s))
		out[b] = s.ID
	}
	return out, 0
}

func runLoad() {
	b, err := os.ReadFile(*specF)
	must(err)
	var items []specItem
	must(json.Unmarshal(b, &items))
	phases, buckets := buildOps(items)
	ensureBuckets(buckets)
	var rl *repLog
	if *replogF != "" {
		rl = openRepLog(*replogF)
	}
	oracle := map[string]string{}
	var omu sync.Mutex
	var lats []float64
	var lmu sync.Mutex
	perPart := make([]int64, len(endpoints))
	perPartErr := make([]int64, len(endpoints))
	var tmu sync.Mutex
	var tw *bufio.Writer
	tstart := time.Now()
	if *timelineF != "" {
		tf, err := os.Create(*timelineF)
		must(err)
		defer tf.Close()
		tw = bufio.NewWriter(tf)
		defer tw.Flush()
	}
	tlog := func(p int, ok bool, at time.Time) {
		if tw == nil {
			return
		}
		v := 0
		if ok {
			v = 1
		}
		tmu.Lock()
		fmt.Fprintf(tw, "%d,%d,%d\n", at.Sub(tstart).Milliseconds(), p, v)
		tmu.Unlock()
	}
	var nOps, nBytes, nErr atomic.Int64
	var barrier sync.RWMutex // ops hold R from issue to ack; the cut holds W
	var cutOnce sync.Once
	var cut *cutRecord
	takeCut := func() {
		t0 := time.Now()
		barrier.Lock()
		rec := &cutRecord{Taken: time.Now().UTC().Format(time.RFC3339Nano), Group: *cutGroupF, Snapshots: map[string]map[string]string{}, Seqs: map[string]uint64{}, Buckets: buckets}
		byEP := map[string][]string{}
		for _, bk := range buckets {
			if *routeF == "key" {
				for _, e := range endpoints {
					byEP[e] = append(byEP[e], bk)
				}
			} else {
				e := endpoints[part(bk, "")]
				byEP[e] = append(byEP[e], bk)
			}
		}
		var wg sync.WaitGroup
		var cm sync.Mutex
		for e, bs := range byEP {
			wg.Add(1)
			go func(e string, bs []string) {
				defer wg.Done()
				ids, seq := snapshotCreate(e, bs, *cutGroupF)
				cm.Lock()
				rec.Snapshots[e], rec.Seqs[e] = ids, seq
				cm.Unlock()
			}(e, bs)
		}
		wg.Wait()
		omu.Lock()
		rec.Oracle = map[string]string{}
		for k, v := range oracle {
			rec.Oracle[k] = v
		}
		omu.Unlock()
		barrier.Unlock()
		rec.PauseMs = float64(time.Since(t0).Microseconds()) / 1000
		cut = rec
	}
	t0 := time.Now()
	for _, ph := range phases {
		work := make(chan *op)
		var wg sync.WaitGroup
		for w := 0; w < *concF; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for o := range work {
					body := o.body()
					sum := sha256.Sum256(body)
					p := part(o.bucket, o.key)
					barrier.RLock()
					ts := time.Now()
					st, rb, _, err := do(endpoints[p], "PUT", objPath(o.bucket, o.key), body, nil)
					for deadline := ts.Add(*retryF); (err != nil || st != 200) && time.Now().Before(deadline); {
						tlog(p, false, ts)
						time.Sleep(20 * time.Millisecond)
						st, rb, _, err = do(endpoints[p], "PUT", objPath(o.bucket, o.key), body, nil)
					}
					if err != nil || st != 200 {
						barrier.RUnlock()
						nErr.Add(1)
						atomic.AddInt64(&perPartErr[p], 1)
						tlog(p, false, ts)
						if nErr.Load() <= 20 {
							fmt.Fprintf(os.Stderr, "PUT %s/%s: %d %v %.200s\n", o.bucket, o.key, st, err, rb)
						}
						continue
					}
					if rl != nil {
						var rec []byte
						if *replogPay {
							rec = append([]byte(o.bucket+"/"+o.key+"\x00"), body...)
						} else {
							m := md5.Sum(body)
							rec = []byte(fmt.Sprintf(`{"b":%q,"k":%q,"n":%d,"sha256":"%x","etag":"%x"}`, o.bucket, o.key, len(body), sum, m))
						}
						if err := rl.append(rec); err != nil {
							barrier.RUnlock()
							nErr.Add(1)
							continue
						}
					}
					d := time.Since(ts)
					tlog(p, true, time.Now())
					omu.Lock()
					oracle[o.bucket+"/"+o.key] = hex.EncodeToString(sum[:])
					omu.Unlock()
					barrier.RUnlock()
					lmu.Lock()
					lats = append(lats, float64(d.Microseconds())/1000)
					lmu.Unlock()
					atomic.AddInt64(&perPart[p], 1)
					n := nOps.Add(1)
					nBytes.Add(int64(len(body)))
					if *cutAtF > 0 && n == int64(*cutAtF) {
						go cutOnce.Do(takeCut)
					}
				}
			}()
		}
		for _, o := range ph {
			work <- o
		}
		close(work)
		wg.Wait()
	}
	wall := time.Since(t0).Seconds()
	if *cutAtF > 0 {
		cutOnce.Do(func() {}) // a cut started late still completes before we report
		for cut == nil && int(nOps.Load()) >= *cutAtF {
			time.Sleep(10 * time.Millisecond)
		}
	}
	sort.Float64s(lats)
	res := result{Label: *labelF, Partitions: len(endpoints), Route: *routeF, Conc: *concF, Ops: nOps.Load(), Bytes: nBytes.Load(),
		WallS: wall, OpsPerS: float64(nOps.Load()) / wall, MBPerS: float64(nBytes.Load()) / 1e6 / wall,
		LatMs: map[string]float64{"p50": quant(lats, 0.5), "p95": quant(lats, 0.95), "p99": quant(lats, 0.99), "max": quant(lats, 1)},
		PerPartOps: perPart, PerPartErr: perPartErr, Errors: nErr.Load()}
	if rl != nil {
		res.RepLogBytes, res.RepLogSyncs = rl.bytes.Load(), rl.syncs.Load()
	}
	if cut != nil {
		res.CutPauseMs = cut.PauseMs
		for _, m := range cut.Snapshots {
			res.CutSnapshots += len(m)
		}
		if *cutOutF != "" {
			cb, _ := json.Marshal(cut)
			must(os.WriteFile(*cutOutF, cb, 0600))
		}
	}
	if *oracleF != "" {
		ob, _ := json.Marshal(oracle)
		must(os.WriteFile(*oracleF, ob, 0600))
	}
	json.NewEncoder(os.Stdout).Encode(res)
}

func runVerify() {
	b, err := os.ReadFile(*oracleF)
	must(err)
	var oracle map[string]string
	must(json.Unmarshal(b, &oracle))
	var bad, n atomic.Int64
	work := make(chan string)
	var wg sync.WaitGroup
	for w := 0; w < *concF; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range work {
				i := strings.IndexByte(k, '/')
				bk, key := k[:i], k[i+1:]
				st, body, _, err := do(endpoints[part(bk, key)], "GET", objPath(bk, key), nil, nil)
				sum := sha256.Sum256(body)
				if err != nil || st != 200 || hex.EncodeToString(sum[:]) != oracle[k] {
					bad.Add(1)
					fmt.Fprintf(os.Stderr, "MISMATCH %s: %d %v\n", k, st, err)
				}
				n.Add(1)
			}
		}()
	}
	for k := range oracle {
		work <- k
	}
	close(work)
	wg.Wait()
	json.NewEncoder(os.Stdout).Encode(map[string]any{"label": *labelF, "checked": n.Load(), "mismatches": bad.Load()})
	if bad.Load() > 0 {
		os.Exit(1)
	}
}

// checkcut: every snapshot of the cut holds exactly the cut oracle's keys of its bucket (and of
// its partition when routing by key), read through the snapshot object endpoint.
func runCheckCut() {
	b, err := os.ReadFile(*oracleF)
	must(err)
	var cut cutRecord
	must(json.Unmarshal(b, &cut))
	bad, n := 0, 0
	for ep, m := range cut.Snapshots {
		for bk, id := range m {
			st, rb, _, err := do(ep, "GET", "/_zeros3/v1/snapshot/show?id="+id+"&entries=1", nil, nil)
			if err != nil || st != 200 {
				must(fmt.Errorf("show %s: %d %v %s", id, st, err, rb))
			}
			var resp struct {
				Entries []struct {
					Key string `json:"key"`
				} `json:"entries"`
			}
			must(json.Unmarshal(rb, &resp))
			got := map[string]bool{}
			for _, e := range resp.Entries {
				got[e.Key] = true
				st, body, _, err := do(ep, "GET", "/_zeros3/v1/snapshot/object?id="+id+"&key="+urlq(e.Key), nil, nil)
				var d struct {
					ObjectSHA256 string `json:"object_sha256"`
				}
				json.Unmarshal(body, &d)
				if err != nil || st != 200 || (d.ObjectSHA256 != "" && d.ObjectSHA256 != cut.Oracle[bk+"/"+e.Key]) || cut.Oracle[bk+"/"+e.Key] == "" {
					bad++
					fmt.Fprintf(os.Stderr, "CUT MISMATCH %s %s/%s: %d %v %.300s\n", ep, bk, e.Key, st, err, body)
				}
				n++
			}
			for k := range cut.Oracle {
				if strings.HasPrefix(k, bk+"/") {
					key := k[len(bk)+1:]
					if (*routeF != "key" || endpoints[part(bk, key)] == ep) && !got[key] {
						bad++
						fmt.Fprintf(os.Stderr, "CUT MISSING %s %s\n", ep, k)
					}
				}
			}
		}
	}
	json.NewEncoder(os.Stdout).Encode(map[string]any{"label": *labelF, "checked": n, "bad": bad, "pause_ms": cut.PauseMs})
	if bad > 0 {
		os.Exit(1)
	}
}

func urlq(s string) string { return uriEncode(s, true) }

func main() {
	flag.Parse()
	endpoints = strings.Split(*endpointsF, ",")
	if *mapF != "" {
		for _, kv := range strings.Split(*mapF, ",") {
			var b string
			var i int
			j := strings.LastIndexByte(kv, '=')
			b = kv[:j]
			fmt.Sscan(kv[j+1:], &i)
			pmap[b] = i % len(endpoints)
		}
	}
	switch *modeF {
	case "load":
		runLoad()
	case "verify":
		runVerify()
	case "replica":
		runReplica()
	case "checkcut":
		runCheckCut()
	default:
		must(fmt.Errorf("unknown mode %s", *modeF))
	}
}
