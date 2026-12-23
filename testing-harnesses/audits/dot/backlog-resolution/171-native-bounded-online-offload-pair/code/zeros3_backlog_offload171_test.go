package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type offload171Proxy struct {
	failKey            atomic.Value
	url                string
	client             *http.Client
	rate, delay        atomic.Int64
	up, down           scan156Bucket
	putBytes, getBytes atomic.Int64
}

func (x *offload171Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body bytes.Buffer
	buf := make([]byte, 256<<10)
	for {
		n, e := io.ReadFull(r.Body, buf)
		if n > 0 {
			x.up.wait(n, x.rate.Load())
			body.Write(buf[:n])
			x.putBytes.Add(int64(n))
		}
		if e != nil {
			break
		}
	}
	time.Sleep(time.Duration(x.delay.Load()))
	if failKey, _ := x.failKey.Load().(string); failKey != "" && r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, failKey) {
		http.Error(w, "controlled local fixture failure", http.StatusBadRequest)
		return
	}
	q, e := http.NewRequestWithContext(r.Context(), r.Method, x.url+r.URL.RequestURI(), bytes.NewReader(body.Bytes()))
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	q.Header = r.Header.Clone()
	q.Host = r.Host
	resp, e := x.client.Do(q)
	if e != nil {
		http.Error(w, e.Error(), 502)
		return
	}
	defer resp.Body.Close()
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	for {
		n, e := io.ReadFull(resp.Body, buf)
		if n > 0 {
			x.down.wait(n, x.rate.Load())
			if r.Method == http.MethodGet {
				x.getBytes.Add(int64(n))
			}
			if _, err := w.Write(buf[:n]); err != nil {
				return
			}
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
		if e != nil {
			return
		}
	}
}

type offload171Fixture struct {
	s, backend  *Store
	proxy       *offload171Proxy
	origin, srv *httptest.Server
	dir         string
	packs       []packInfo
	hashes      map[string][32]byte
	bodies      map[string][]byte
}

func offload171Open(t *testing.T, n int) *offload171Fixture {
	t.Helper()
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	seen := map[[32]byte]bool{}
	var rows [][]byte
	for off := 0; off+64<<10 <= len(b) && len(rows) < n*32; off += 64 << 10 {
		q := b[off : off+64<<10]
		h := sha256.Sum256(q)
		if !seen[h] {
			seen[h] = true
			rows = append(rows, q)
		}
	}
	if len(rows) != n*32 {
		t.Fatal("fixture rows")
	}
	creds := Credentials{AccessKeyID: "LOCALOFFLOAD171TEST", SecretAccessKey: "OwnedLoopbackOnly171Fixture"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	backend, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if e = backend.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	origin := httptest.NewServer(NewServer(backend, creds, "us-east-1"))
	px := &offload171Proxy{url: origin.URL, client: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 32}}}
	srv := httptest.NewServer(px)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if e = RemoteInit(dir, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "offload171", Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	f := &offload171Fixture{s: s, backend: backend, proxy: px, origin: origin, srv: srv, dir: dir, hashes: map[string][32]byte{}, bodies: map[string][]byte{}}
	t.Cleanup(func() { f.s.Close(); srv.Close(); origin.Close(); backend.Close() })
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	now := time.Now().Add(-time.Hour)
	for i := 0; i < n; i++ {
		p, e := s.newPackBuilder(tierCold, nil, 32)
		if e != nil {
			t.Fatal(e)
		}
		var refs []chunkRef
		var body bytes.Buffer
		for _, q := range rows[i*32 : (i+1)*32] {
			h := sha256.Sum256(q)
			p.Add(h, q)
			refs = append(refs, chunkRef{SHA256: fmt.Sprintf("%x", h), Length: int64(len(q))})
			body.Write(q)
		}
		path, entries, e := p.Finish()
		if e != nil {
			t.Fatal(e)
		}
		if _, _, e = verifyPackFile(path); e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierCold, path, entries)
		if e != nil {
			t.Fatal(e)
		}
		// Ordered ordinary test fixture mtimes, to make the group/error sequence reproducible.
		if e = os.Chtimes(info.path, now.Add(time.Duration(i)*time.Second), now.Add(time.Duration(i)*time.Second)); e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(info.path)
		if e != nil {
			t.Fatal(e)
		}
		f.hashes[info.path] = sha256.Sum256(raw)
		f.packs = append(f.packs, info)
		key := fmt.Sprintf("pack/%02d", i)
		q := body.Bytes()
		done := s.beginOp()
		ing := ingestResult{chunks: refs, size: int64(len(q)), objSHA256: sha256.Sum256(q), etagMD5: md5.Sum(q)}
		_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		done()
		if e != nil {
			t.Fatal(e)
		}
		f.bodies[key] = q
	}
	heat93Verify(t, s)
	return f
}
func (f *offload171Fixture) check(t *testing.T, published int, recall bool) {
	t.Helper()
	f.proxy.rate.Store(0)
	f.proxy.delay.Store(0)
	f.proxy.failKey.Store("")
	if e := f.s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(f.dir)
	if e != nil {
		t.Fatal(e)
	}
	f.s = s
	for i, m := range f.packs {
		remote := remoteBodyAt(m.path) != nil
		if remote != (i < published) {
			t.Fatalf("publication prefix wrong index=%d got=%t expected=%t", i, remote, i < published)
		}
		file, e := openPackScan(m.path)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		n, e := io.Copy(h, struct{ io.Reader }{file})
		file.Close()
		want := f.hashes[m.path]
		if e != nil || n != m.size || !bytes.Equal(h.Sum(nil), want[:]) {
			t.Fatal("native pack differs after reopen", i, e)
		}
	}
	heat93Verify(t, s)
	for key, q := range f.bodies {
		obj, e := s.lookupObject("b", key)
		if e != nil {
			t.Fatal(e)
		}
		m, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		r := s.openBodyReaderFor(m, byteRange{0, int64(len(q)) - 1}, false)
		h := sha256.New()
		n := 0
		for {
			b, e := r.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				r.close()
				t.Fatal(e)
			}
			h.Write(b)
			n += len(b)
		}
		r.close()
		want := sha256.Sum256(q)
		if n != len(q) || !bytes.Equal(h.Sum(nil), want[:]) {
			t.Fatal("native current object bytes", key)
		}
	}
	if recall && published > 0 {
		target := f.packs[0].path
		found := false
		for _, p := range s.packSnap().packs {
			if p.path == target {
				found = true
				if e = s.recallPack(p); e != nil {
					t.Fatal(e)
				}
				break
			}
		}
		if !found {
			t.Fatal("recall target")
		}
		raw, e := os.ReadFile(target)
		if e != nil || sha256.Sum256(raw) != f.hashes[target] {
			t.Fatal("recalled bytes differ", e)
		}
	}
}
func TestBacklogOffload171(t *testing.T) {
	prior, hold := remoteOffloadPipeline, remoteBundleHold
	defer func() { remoteOffloadPipeline, remoteBundleHold = prior, hold }()
	remoteBundleHold = 0
	expected := map[int64][5]int64{}
	for _, mbit := range []int64{100, 1000} {
		for rep := 0; rep < 2; rep++ {
			for k := 0; k < 2; k++ {
				pipe := (rep+k)%2 == 1
				remoteOffloadPipeline = pipe
				t.Run(fmt.Sprintf("%d/%d/%t", mbit, rep, pipe), func(t *testing.T) {
					f := offload171Open(t, 8)
					f.proxy.rate.Store(mbit * 1000000 / 8)
					f.proxy.delay.Store(int64(80 * time.Millisecond))
					at, cpu := time.Now(), heat93CPU()
					r, e := f.s.remoteOffload(RemoteOffloadOptions{Apply: true, online: true, BundleBelow: 3 << 20, BundleTarget: 5 << 20, BundleSpan: time.Hour, ignoreCohorts: true, ctx: t.Context()})
					wall, c := time.Since(at), heat93CPU()-cpu
					if e != nil {
						t.Fatal(e)
					}
					if r.Packs != 8 || r.Objects != 4 || r.Bundles != 4 || r.VerifyBytes != r.ObjectBytes || r.Remote.GetBytes < r.VerifyBytes || r.Remote.GetBytes != f.proxy.getBytes.Load() || r.Remote.PutBytes != f.proxy.putBytes.Load() {
						t.Fatalf("native report geometry %+v", r)
					}
					counts := [5]int64{r.ObjectBytes, r.VerifyBytes, r.Remote.GetBytes, r.Remote.Puts, r.Remote.Gets}
					if old, ok := expected[mbit]; ok && old != counts {
						t.Fatal("paired transfer differs", old, counts)
					}
					expected[mbit] = counts
					t.Logf("mbit=%d rep=%d pipeline=%t wall=%s CPU=%s bytes=%d verified=%d GETs=%d GETbytes=%d PUTs=%d HEADs=%d stubs=%d", mbit, rep, pipe, wall, c, r.ObjectBytes, r.VerifyBytes, r.Remote.Gets, r.Remote.GetBytes, r.Remote.Puts, r.Remote.Heads, r.StubBytes)
					f.check(t, 8, true)
				})
			}
		}
	}
}
func TestBacklogOffload171Failures(t *testing.T) {
	prior, hold := remoteOffloadPipeline, remoteBundleHold
	defer func() { remoteOffloadPipeline, remoteBundleHold = prior, hold }()
	remoteBundleHold = 0
	remoteOffloadPipeline = true
	for _, mode := range []string{"first-upload", "second-upload", "shared-opener", "canceled-after-proof"} {
		t.Run(mode, func(t *testing.T) {
			f := offload171Open(t, 4)
			opt := RemoteOffloadOptions{Apply: true, online: true, BundleBelow: 0, BundleTarget: 5 << 20, BundleSpan: time.Hour, ignoreCohorts: true, ctx: t.Context()}
			expected := 0
			switch mode {
			case "first-upload":
				f.proxy.failKey.Store(f.packs[0].id + packFileSuffix)
			case "second-upload":
				f.proxy.failKey.Store(f.packs[1].id + packFileSuffix)
				expected = 1
			case "shared-opener":
				lease, e := flockStore(f.dir, readerLeaseDir, syscall.LOCK_SH, false)
				if e != nil {
					t.Fatal(e)
				}
				r, e := f.s.remoteOffload(opt)
				lease.release()
				if e != errOffloadShared || r.Remote.Puts != 0 {
					t.Fatal("lease refusal", e, r.Remote.Puts)
				}
				f.check(t, 0, false)
				return
			case "canceled-after-proof":
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				opt.ctx = ctx
				old := testHook
				defer func() { testHook = old }()
				var once sync.Once
				testHook = func(p string) {
					if p == hookRemoteVerified {
						once.Do(cancel)
					}
				}
			}
			r, e := f.s.remoteOffload(opt)
			if e == nil {
				t.Fatal("expected controlled native failure")
			}
			if r.Remote.Puts > 2 {
				t.Fatalf("bounded stage exceeded %+v", r.Remote)
			}
			t.Logf("mode=%s error=%v PUTs=%d GETs=%d bytes=%d verified=%d stub_allocated=%d", mode, e, r.Remote.Puts, r.Remote.Gets, r.ObjectBytes, r.VerifyBytes, r.StubBytes)
			f.check(t, expected, false)
		})
	}
}

func TestBacklogOffload171Eligibility(t *testing.T) {
	small := offloadMember{info: packInfo{size: 1 << 20}}
	if !offloadPipelineEligible([]offloadMember{small, small}) {
		t.Fatal("small group refused")
	}
	if offloadPipelineEligible(nil) || offloadPipelineEligible([]offloadMember{{info: packInfo{size: 9 << 20}}}) {
		t.Fatal("unbounded upload admitted")
	}
	many := make([]offloadMember, 65)
	for i := range many {
		many[i] = offloadMember{info: packInfo{size: 4096}}
	}
	if offloadPipelineEligible(many) {
		t.Fatal("unbounded descriptor fanout")
	}
}
