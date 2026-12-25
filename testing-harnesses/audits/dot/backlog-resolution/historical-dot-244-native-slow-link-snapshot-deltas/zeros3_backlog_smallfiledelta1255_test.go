package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type measure1255 struct {
	in, out, requests, deltaReq atomic.Int64
	inpace, outpace             pace1255
}

// App-level local body rate scheduler, not a kernel network emulator.
type pace1255 struct {
	mu   sync.Mutex
	rate int64
	next time.Time
}

func (p *pace1255) set(mbit int) {
	p.mu.Lock()
	p.rate = int64(mbit) * 1000000 / 8
	p.next = time.Time{}
	p.mu.Unlock()
}
func (p *pace1255) wait(n int) {
	if n <= 0 {
		return
	}
	p.mu.Lock()
	if p.rate <= 0 {
		p.mu.Unlock()
		return
	}
	now := time.Now()
	if p.next.Before(now) {
		p.next = now
	}
	p.next = p.next.Add(time.Duration(int64(time.Second) * int64(n) / p.rate))
	d := time.Until(p.next)
	p.mu.Unlock()
	if d > 0 {
		time.Sleep(d)
	}
}

type readCount1255 struct {
	io.ReadCloser
	n *atomic.Int64
	p *pace1255
}

func (c readCount1255) Read(p []byte) (int, error) {
	n, e := c.ReadCloser.Read(p)
	c.n.Add(int64(n))
	c.p.wait(n)
	return n, e
}

type writeCount1255 struct {
	http.ResponseWriter
	n *atomic.Int64
	p *pace1255
}

func (c writeCount1255) Write(p []byte) (int, error) {
	c.p.wait(len(p))
	n, e := c.ResponseWriter.Write(p)
	c.n.Add(int64(n))
	return n, e
}
func (c writeCount1255) Unwrap() http.ResponseWriter { return c.ResponseWriter }
func (c writeCount1255) Flush()                      { _ = http.NewResponseController(c.ResponseWriter).Flush() }
func (c *measure1255) reset() {
	c.in.Store(0)
	c.out.Store(0)
	c.requests.Store(0)
	c.deltaReq.Store(0)
}
func TestBacklogSmallFileWire1255(t *testing.T) {
	for _, rate := range []int{0, 10, 100} {
		for rep := 0; rep < 2; rep++ {
			t.Run(fmt.Sprintf("%d-%d", rate, rep), func(t *testing.T) { run1255(t, rate, rep, 32) })
		}
	}
	t.Run("wide-16384-auto", func(t *testing.T) { run1255(t, 10, 0, 16384) })
	t.Run("wide-16384-explicit", func(t *testing.T) { run1255(t, 10, 1, 16384) })
}
func run1255(t *testing.T, rate, rep, filler int) {
	corpus := os.Getenv("ZS_GO_SMALL_PAIRS")
	f, e := os.Open(filepath.Join(corpus, "SHA256SUMS"))
	if e != nil {
		t.Fatal(e)
	}
	checks := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		v := strings.Fields(sc.Text())
		if len(v) != 2 {
			t.Fatal("corpus row")
		}
		checks[v[1]] = v[0]
	}
	if e := sc.Err(); e != nil || len(checks) != 32 {
		t.Fatal("corpus pins", e)
	}
	f.Close()
	files := []string{"runtime/chan.go", "runtime/malloc.go", "runtime/mgcpacer.go", "net/http/transport.go", "encoding/json/encode.go", "archive/tar/reader.go", "compress/flate/deflate.go", "crypto/tls/handshake_client.go", "internal/poll/fd_unix.go", "cmd/go/internal/modload/load.go", "bytes/bytes.go", "slices/slices.go"}
	keyMap := map[string]string{}
	if filler > 32 {
		names := append(append([]string(nil), files...), "unrelated/one", "unrelated/two", "new-file", "unchanged/real")
		for i, name := range names {
			keyMap[name] = fmt.Sprintf("native/%08d/file/%s", (i*1237+119)%filler, name)
		}
	}
	keyFor := func(k string) string {
		if v := keyMap[k]; v != "" {
			return v
		}
		return k
	}
	read := func(ver, name string) []byte {
		t.Helper()
		p := ver + "/" + name
		b, e := os.ReadFile(filepath.Join(corpus, p))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != checks[p] {
			t.Fatal("corpus", p, e)
		}
		return b
	}
	mk := func() *Store {
		t.Helper()
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	src, stock, candidate := mk(), mk(), mk()
	if e := src.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	cred := Credentials{AccessKeyID: "LOCAL1255TEST", SecretAccessKey: "LocalOwnedStorageFixtureOnly"}
	serve := func(s *Store) (syncClientConfig, *measure1255) {
		m := new(measure1255)
		h := NewServer(s, cred, "us-east-1")
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m.requests.Add(1)
			if r.URL.Query().Get("form") == "small-delta-v1" || r.URL.Query().Get("import") == "small-delta-v1" {
				m.deltaReq.Add(1)
			}
			if r.Body != nil {
				r.Body = readCount1255{r.Body, &m.in, &m.inpace}
			}
			h.ServeHTTP(writeCount1255{w, &m.out, &m.outpace}, r)
		}))
		t.Cleanup(ts.Close)
		return syncClientConfig{Endpoint: ts.URL, Creds: cred, Region: "us-east-1"}, m
	}
	sCfg, sm := serve(src)
	aCfg, am := serve(stock)
	bCfg, bm := serve(candidate)
	put := func(key string, b []byte) {
		t.Helper()
		end := src.beginOp()
		defer end()
		ing, e := src.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = src.commitIngested("b", keyFor(key), ing, "application/octet-stream", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	snap := func() string {
		t.Helper()
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b"}
		if _, e := src.createSnapshot(d, src.publishSnapshotData); e != nil {
			t.Fatal(e)
		}
		return d.SnapshotID
	}
	for _, name := range files {
		put(name, read("go1.26.0", name))
	}
	if filler > 32 {
		raw, e := os.ReadFile(os.Getenv("ZEROS3_DF183_SOURCE"))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "d4dd4acb6ba990a24bae3f6d94d80089011bfc535fa5760cede31820bd77e05d" {
			t.Fatal("filler source", e)
		}
		for i := 0; i < filler; i++ {
			at := i * 271 % (len(raw) - 512)
			put(fmt.Sprintf("native/%08d/filler", i), raw[at:at+512])
		}
	} else {
		for i := 0; i < filler; i++ {
			put(fmt.Sprintf("unchanged/%02d", i), []byte(fmt.Sprintf("unchanged fixture %d", i)))
		}
	}
	put("unrelated/one", read("extra", "regexp/regexp.go"))
	put("unrelated/two", read("extra", "math/big/int.go"))
	put("unchanged/real", read("extra", "net/url/url.go"))
	base := snap()
	move := func(dst syncClientConfig, id, since string, hints []snapSmallHint) RootTransferResult {
		t.Helper()
		// Simulated older peer uses real discovery minus the new optional
		// capability; no new query may be sent. Candidate uses normal discovery.
		if len(hints) == 0 {
			advertised, e := discoverZeroS3Sync(dst)
			if e != nil {
				t.Fatal(e)
			}
			advertised.RootTransfer = slices.DeleteFunc(advertised.RootTransfer, func(x string) bool { return x == snapSmallCapability })
			dst.found = &advertised
		}
		r, e := transferRoot(rootTransferConfig{Source: sCfg, Dest: dst, Snapshot: true, ID: id, Since: since, Workers: 2, WireMbit: rate})
		if e != nil || r.ID != id || (r.Status != "imported" && r.Status != "present") {
			t.Fatalf("native transfer %+v %v", r, e)
		}
		return r
	}
	for _, c := range []syncClientConfig{aCfg, bCfg} {
		move(c, base, "", nil)
	}
	for _, name := range files {
		put(name, read("go1.27.0", name))
	}
	put("unrelated/one", read("extra", "go/parser/parser.go"))
	put("unrelated/two", read("extra", "net/http/request.go"))
	put("new-file", read("extra", "text/template/parse/parse.go"))
	target := snap()
	var hints []snapSmallHint
	for _, name := range append(append([]string(nil), files...), "unrelated/one", "unrelated/two", "new-file") {
		_, x, e := src.snapshotLookup(target, keyFor(name))
		if e != nil {
			t.Fatal(e)
		}
		hints = append(hints, snapSmallHint{name, x.ManifestUUID, x.ManifestSHA256})
	}
	if filler == 32 && rate == 0 && rep == 0 {
		proofDst := mk()
		proofCfg, _ := serve(proofDst)
		move(proofCfg, base, "", nil)
		ask := snapSmallAsk{}
		seen := map[[32]byte]bool{}
		for _, h := range hints {
			sum, e := decodeHexSHA256(h.SHA)
			if e != nil {
				t.Fatal(e)
			}
			ask.Refs = append(ask.Refs, snapSmallRef{h.UUID, h.SHA})
			_, m, e := src.readBundleManifest(bundleManifestRef{h.UUID, sum})
			if e != nil {
				t.Fatal(e)
			}
			for _, c := range m.Chunks {
				u, e := decodeHexSHA256(c.SHA256)
				if e != nil {
					t.Fatal(e)
				}
				if !seen[u] && !proofDst.knownPresent(u, int(c.Length)) {
					seen[u] = true
					ask.Missing = append(ask.Missing, syncChunkDescriptor{c.SHA256, c.Length})
				}
			}
		}
		packets, e := src.snapSmallOffer(target, base, ask)
		if e != nil || len(packets) == 0 {
			t.Fatal("ordinary source offer control", e, len(packets))
		}
		bad := append([]snapSmallPacket(nil), packets...)
		j := len(bad) - 1
		bad[j].Delta = bad[j].Delta[:len(bad[j].Delta)-1]
		if _, e = proofDst.snapSmallImport(base, bad); e == nil {
			t.Fatal("incomplete delta accepted")
		}
		for _, c := range ask.Missing {
			u, e := decodeHexSHA256(c.SHA256)
			if e != nil || proofDst.knownPresent(u, int(c.Length)) {
				t.Fatal("failed batch published missing chunk", e)
			}
		}
		received, e := proofDst.snapSmallImport(base, packets)
		if e != nil || len(received) == 0 {
			t.Fatal("valid import control", e)
		}
		move(proofCfg, target, base, nil)
		for _, name := range files {
			want := read("go1.27.0", name)
			f, e := proofDst.SnapshotOpenFile(target, keyFor(name))
			if e != nil {
				t.Fatal(e)
			}
			b := make([]byte, f.Size)
			n, e := f.ReadAt(b, 0)
			if e != nil || n != len(b) || !bytes.Equal(b, want) {
				t.Fatal("full retry body", name, e)
			}
		}
		if v, e := proofDst.Verify(true); e != nil || len(v.Issues) != 0 {
			t.Fatalf("proof dest deep %+v %v", v, e)
		}
		t.Log("incomplete optional batch refused before any missing chunks were published; valid retry exact")
	}
	type arm struct {
		name  string
		store *Store
		cfg   syncClientConfig
		m     *measure1255
		since string
		hints []snapSmallHint
	}
	candidateSince := ""
	if rep%2 == 1 {
		candidateSince = base
	}
	arms := []arm{{"stock", stock, aCfg, am, base, nil}, {"candidate", candidate, bCfg, bm, candidateSince, hints}}
	if rep%2 == 1 {
		arms[0], arms[1] = arms[1], arms[0]
	}
	for _, m := range []*measure1255{am, bm} {
		m.inpace.set(rate)
		m.outpace.set(rate)
	}
	totals := map[string]int64{}
	for _, a := range arms {
		sm.reset()
		a.m.reset()
		start := time.Now()
		r := move(a.cfg, target, a.since, a.hints)
		elapsed := time.Since(start)
		total := sm.in.Load() + sm.out.Load() + a.m.in.Load() + a.m.out.Load()
		totals[a.name] = total
		t.Logf("smallwire1255 filler=%d rate=%d rep=%d mode=%s catalog=%v source_in=%d source_out=%d dest_in=%d dest_out=%d body_total=%d requests=%d delta_source=%d delta_dest=%d native_chunks=%d native_wire=%d elapsed=%s", filler, rate, rep, a.name, r.Catalog, sm.in.Load(), sm.out.Load(), a.m.in.Load(), a.m.out.Load(), total, sm.requests.Load()+a.m.requests.Load(), sm.deltaReq.Load(), a.m.deltaReq.Load(), r.Chunks, r.Wire, elapsed)
		if a.name == "candidate" && rate == 10 && (sm.deltaReq.Load() == 0 || a.m.deltaReq.Load() == 0) {
			t.Fatal("candidate path did not execute")
		}
		if (a.name == "stock" || rate != 10) && (sm.deltaReq.Load() != 0 || a.m.deltaReq.Load() != 0) {
			t.Fatal("stock used new path")
		}
		for _, name := range append(append([]string(nil), files...), "unrelated/one", "unrelated/two", "new-file") {
			var want []byte
			switch name {
			case "unrelated/one":
				want = read("extra", "go/parser/parser.go")
			case "unrelated/two":
				want = read("extra", "net/http/request.go")
			case "new-file":
				want = read("extra", "text/template/parse/parse.go")
			default:
				want = read("go1.27.0", name)
			}
			f, e := a.store.SnapshotOpenFile(target, keyFor(name))
			if e != nil || f.Size != int64(len(want)) {
				t.Fatal("snapshot open", name, e)
			}
			got := make([]byte, f.Size)
			n, e := f.ReadAt(got, 0)
			if n != len(got) || e != nil || !bytes.Equal(got, want) {
				t.Fatal("snapshot body", a.name, name, n, e)
			}
		}
		if v, e := a.store.Verify(true); e != nil || len(v.Issues) != 0 {
			t.Fatalf("deep %s %+v %v", a.name, v, e)
		}
	}
	if v, e := src.Verify(true); e != nil || len(v.Issues) != 0 {
		t.Fatalf("source deep %+v %v", v, e)
	}
	t.Logf("matched rate=%d rep=%d stock=%d candidate=%d body bytes; complete source and all destinations native deep", rate, rep, totals["stock"], totals["candidate"])
}
