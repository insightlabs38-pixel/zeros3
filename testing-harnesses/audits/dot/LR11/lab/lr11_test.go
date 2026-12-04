package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const lr11Rec = 256 << 10

type lr11Fixture struct {
	store *Store
	body  *remoteBody
	st    *packState
	sums  [][32]byte
	locs  []packLoc
	data  [][]byte
	raw   []byte
	token [32]byte
}

func lr11Setup(t *testing.T, name string) *lr11Fixture {
	t.Helper()
	f, e := os.Open(filepath.Join("input", name+".tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	raw, e := io.ReadAll(io.LimitReader(z, 24*lr11Rec))
	if e != nil {
		t.Fatal(e)
	}
	if len(raw) < 20*lr11Rec {
		t.Fatal("physical fixture too small", name, len(raw))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	fxt := &lr11Fixture{store: s, token: sha256.Sum256(raw)}
	t.Cleanup(func() { s.Close() })
	recSize := lr11Rec
	switch name {
	case "kube-1":
		recSize = 224 << 10
	case "python-1":
		recSize = 192 << 10
	}
	ds := make(map[[32]byte][]byte)
	var batch []compactCandidate
	for off := 0; off+recSize <= len(raw); off += recSize {
		p := raw[off : off+recSize]
		h := sha256.Sum256(p)
		if _, ok := ds[h]; ok {
			continue
		}
		ds[h] = p
		batch = append(batch, compactCandidate{sum: h, size: int64(len(p))})
		fxt.sums = append(fxt.sums, h)
		fxt.data = append(fxt.data, p)
	}
	p, entries, e := s.stagePack(tierHot, batch, func(sum [32]byte) ([]byte, error) { return ds[sum], nil }, func(_ compactCandidate, e error) error { return e }, nil)
	if e != nil {
		t.Fatal(e)
	}
	stat, _, e := statPackFile(p)
	if e != nil {
		t.Fatal(e)
	}
	original, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer original.Close()
	index, e := buildRemoteReadIndex(original, stat.size, stat.id, 0)
	if e != nil || len(index) == 0 {
		t.Fatal("native proof index", name, e)
	}
	identity, e := readPackIndexIdentity(original, stat.size)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(index)
	fxt.raw, e = os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	actual := sha256.Sum256(fxt.raw)
	side := remoteSidecar{Version: remoteSidecarVersion, ID: stat.id, Key: "packs/" + stat.id + packFileSuffix, Size: stat.size, IndexOffset: int64(identity.offset), ObjectSize: stat.size, ObjectSHA256: hex.EncodeToString(actual[:]), ReadIndexBytes: int64(len(index)), ReadIndexSHA256: hex.EncodeToString(sum[:])}
	fxt.body = &remoteBody{root: s.root, side: side}
	tmp := t.TempDir()
	stub, e := writeRemoteStub(tmp, original, side, index)
	if e != nil {
		t.Fatal(e)
	}
	stat.path = filepath.Join(tmp, stat.id+packFileSuffix)
	if e := os.Rename(stub, stat.path); e != nil {
		t.Fatal(e)
	}
	registerRemoteBody(stat.path, fxt.body)
	t.Cleanup(func() { unregisterRemoteBody(stat.path) })
	fxt.st, e = (&packState{}).withPack(stat, entries)
	if e != nil {
		t.Fatal(e)
	}
	for _, h := range fxt.sums {
		loc, ok := fxt.st.lookup(h)
		if !ok {
			t.Fatal("index lookup")
		}
		fxt.locs = append(fxt.locs, loc)
	}
	if fxt.body.readIndex(stat.path) == nil {
		t.Fatal("unverifiable local proof")
	}
	return fxt
}

type lr11Round func(*http.Request) (*http.Response, error)

func (f lr11Round) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func (f *lr11Fixture) remote(mode uint8, shaped bool) *remoteStore {
	r := newRemoteStore(remoteConfig{Endpoint: "http://127.0.0.1", Bucket: "local-pack", StoreID: "scratch", Region: "local"})
	r.creds = Credentials{AccessKeyID: "LR11LOCAL", SecretAccessKey: "owned-test-only"}
	r.lr11Mode = mode
	r.http = &http.Client{Transport: lr11Round(func(req *http.Request) (*http.Response, error) {
		a, b, ok := strings.Cut(strings.TrimPrefix(req.Header.Get("Range"), "bytes="), "-")
		lo, e := strconv.Atoi(a)
		hi, ee := strconv.Atoi(b)
		if !ok || e != nil || ee != nil || lo > hi || lo < 0 || hi >= len(f.raw) || !strings.HasPrefix(req.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			return nil, fmt.Errorf("fixture received noncanonical signed range")
		}
		if shaped {
			d := 900*time.Microsecond + time.Duration(hi-lo+1)*time.Second/(96<<20)
			select {
			case <-time.After(d):
			case <-req.Context().Done():
				return nil, req.Context().Err()
			}
		}
		h := make(http.Header)
		h.Set("Content-Range", "bytes "+a+"-"+b+"/"+strconv.Itoa(len(f.raw)))
		return &http.Response{StatusCode: http.StatusPartialContent, Header: h, ContentLength: int64(hi - lo + 1), Body: io.NopCloser(bytes.NewReader(f.raw[lo : hi+1])), Request: req}, nil
	})}
	remoteStores.Store(f.store.root, r)
	return r
}

type lr11Read struct {
	rec int
	off int64
	hot bool
}
type lr11Burst struct {
	reads    []lr11Read
	prefetch bool
}

func lr11Trace(f *lr11Fixture, which string) []lr11Burst {
	var out []lr11Burst
	seed := int(f.token[0]) % 8
	var seq []lr11Read
	for i := range 192 {
		rec := 2 + (seed+i/12)%(len(f.locs)-2)
		seq = append(seq, lr11Read{rec: rec, off: int64(i%12)*remotePageBytes + 113})
	}
	switch which {
	case "sequential":
		for i := 0; i < len(seq); i += 8 {
			out = append(out, lr11Burst{seq[i : i+8], true})
		}
	case "mixed", "demand-scan":
		hot := make([]lr11Read, 0, 12)
		for i := range 12 {
			hot = append(hot, lr11Read{rec: i / 6, off: int64(55 + i%6*int(remotePageBytes)), hot: true})
		}
		out = append(out, lr11Burst{hot, false}, lr11Burst{hot, false})
		for i := 0; i < len(seq); i += 8 {
			out = append(out, lr11Burst{seq[i : i+8], which == "mixed"})
			if i%48 == 40 {
				out = append(out, lr11Burst{hot, false})
			}
		}
	case "burst":
		for i := range 16 {
			at := lr11Read{rec: (i + seed) % len(f.locs), off: int64(i%8)*remotePageBytes + 511, hot: true}
			out = append(out, lr11Burst{[]lr11Read{at, at, at, at}, true})
		}
	}
	return out
}
func lr11Await(t *testing.T, r *remoteStore) {
	t.Helper()
	until := time.Now().Add(time.Second * 5)
	for r.ahead.Load() != 0 {
		if time.Now().After(until) {
			t.Fatal("prefetch reservation did not finish")
		}
		runtime.Gosched()
	}
}
func lr11P95(v []time.Duration) int64 {
	if len(v) == 0 {
		return 0
	}
	slices.Sort(v)
	return v[(len(v)*95+99)/100-1].Nanoseconds()
}
func lr11Case(t *testing.T, f *lr11Fixture, name string, seq []lr11Burst, mode uint8, shaped bool, rep int) {
	t.Helper()
	r := f.remote(mode, shaped)
	defer r.close()
	var times, hotTimes []time.Duration
	n := 0
	for _, wave := range seq {
		if wave.prefetch {
			var ranges [][2]int64
			for _, rd := range wave.reads {
				a, b, ok := f.st.remoteSpanRange(f.locs[rd.rec], f.body, rd.off, rd.off+4096)
				if !ok {
					t.Fatal("fixture selected an unwitnessed range")
				}
				ranges = append(ranges, [2]int64{a, b})
			}
			r.prefetch(f.body.side.Key, f.body.side.ObjectSize, ranges)
		}
		check := func(rd lr11Read, i int, d []time.Duration, ok []bool) {
			start := time.Now()
			p, at, e := f.st.readRemoteSpan(f.sums[rd.rec], f.locs[rd.rec], f.body, rd.off, 4096, nil)
			d[i] = time.Since(start)
			o := rd.off - at
			ok[i] = e == nil && o >= 0 && o+4096 <= int64(len(p)) && bytes.Equal(p[o:o+4096], f.data[rd.rec][rd.off:rd.off+4096])
		}
		d := make([]time.Duration, len(wave.reads))
		ok := make([]bool, len(d))
		if name == "burst" {
			var wg sync.WaitGroup
			for i, rd := range wave.reads {
				wg.Go(func() { check(rd, i, d, ok) })
			}
			wg.Wait()
		} else {
			// Isolate admission from how far the actual HTTP transport can overlap.
			// Burst case above deliberately observes delayed hits instead.
			lr11Await(t, r)
			for i, rd := range wave.reads {
				check(rd, i, d, ok)
			}
		}
		lr11Await(t, r)
		for i, v := range d {
			if !ok[i] {
				t.Fatal("native per-block authenticated range mismatch", name, mode, n+i)
			}
			if wave.reads[i].hot {
				hotTimes = append(hotTimes, v)
			}
			times = append(times, v)
		}
		n += len(d)
	}
	snap := r.snapshot()
	if snap.CacheBytes > remoteCacheBytes || r.lr11Bytes < 0 || r.lr11Bytes > snap.CacheBytes || snap.Failures != 0 {
		t.Fatal("cache budget or transport proof", mode, snap)
	}
	fmt.Printf("LR11,%s,%x,%t,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", name, f.token, shaped, rep, mode, n, remoteCacheBytes, snap.Gets, snap.GetBytes, snap.Evictions, snap.Waits, r.lr11Promotions, r.lr11ProbationEvictions, lr11P95(times), lr11P95(hotTimes))
}
func TestLR11Study(t *testing.T) {
	old, adapt := remoteCacheBytes, remoteAdaptive
	remoteCacheBytes, remoteAdaptive = 1<<20, false
	defer func() { remoteCacheBytes, remoteAdaptive = old, adapt }()
	names := []string{"go-1", "kube-1", "python-1"}
	lanes := []string{"mixed", "sequential", "demand-scan", "burst"}
	if os.Getenv("LR11_SCREEN") == "1" {
		names = []string{"dev-2"}
	}
	for _, name := range names {
		f := lr11Setup(t, name)
		for _, lane := range lanes {
			trace := lr11Trace(f, lane)
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 4; j++ {
					mode := uint8((j + rep) % 4)
					lr11Case(t, f, lane, trace, mode, false, rep)
				}
			}
			if os.Getenv("LR11_SCREEN") != "1" && (lane == "mixed" || lane == "sequential") {
				remoteCacheBytes = 512 << 10
				for rep := 0; rep < 2; rep++ {
					for j := 0; j < 4; j++ {
						mode := uint8((j + rep) % 4)
						lr11Case(t, f, lane, trace, mode, false, rep)
					}
				}
				remoteCacheBytes = 1 << 20
			}
			if os.Getenv("LR11_SCREEN") == "1" || (lane != "mixed" && lane != "sequential" && lane != "burst") {
				continue
			}
			for rep := 0; rep < 2; rep++ {
				for j := 0; j < 4; j++ {
					mode := uint8((j + rep) % 4)
					lr11Case(t, f, lane, trace, mode, true, rep)
				}
			}
		}
	}
}
func TestLR11Pending(t *testing.T) {
	old := remoteCacheBytes
	remoteCacheBytes = 8 * remotePageBytes
	defer func() { remoteCacheBytes = old }()
	for _, m := range []uint8{0, 1, 2, 3} {
		r := newRemoteStore(remoteConfig{})
		r.lr11Mode = m
		pg, owned := r.lr11Acquire("owned", 0, 0, false)
		if len(owned) != 1 {
			t.Fatal("first prefetch should own")
		}
		another, other := r.lr11Acquire("owned", 0, 0, true)
		if len(other) != 0 || pg[0] != another[0] {
			t.Fatal("duplicated waiting read")
		}
		if m == 1 && pg[0].lr11Probation {
			t.Fatal("first demand should promote speculative")
		}
		if (m == 2 || m == 3) && !pg[0].lr11Probation {
			t.Fatal("second touch rule inconsistent")
		}
		if m == 2 || m == 3 {
			r.lr11Acquire("owned", 0, 0, true)
			if pg[0].lr11Probation {
				t.Fatal("second demand should promote pending page")
			}
		}
		pg[0].data = make([]byte, remotePageBytes)
		r.settle(pg, nil)
		<-another[0].ready
		r.invalidate("owned", 0, 8)
		if r.used != 0 || r.lr11Bytes != 0 || len(r.pages) != 0 {
			t.Fatal("state did not invalidate", m)
		}
	}
}
