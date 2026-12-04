package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var ma21RangeSink byteRange
var ma21NumSink int
var ma21StatusSink RemoteStatusResult
var ma21Plans [][]byte

func TestMA21RangeDecimalParity(t *testing.T) {
	r := rand.New(rand.NewPCG(2902, 21))
	limits := []string{"", "0", "000001", "3", "9223372036854775807", "9223372036854775808", "00000000000000000001", "-0", "+15", "1200", "1,0", " 11", "é", "0x9"}
	for range 8000 {
		s := limits[r.IntN(len(limits))] + "-" + limits[r.IntN(len(limits))]
		if r.IntN(8) == 0 {
			s = fmt.Sprintf("%d-%d", r.IntN(500), r.IntN(2000))
		}
		h := "bytes=" + s
		size := int64(r.IntN(1000))
		a, b, c := parseRangeSpec(h, size)
		x, y, z := ma21BaseRange(h, size)
		if a != x || b != y || c != z {
			t.Fatal(h, size, a, b, c, x, y, z)
		}
	}
}
func BenchmarkMA21Range(b *testing.B) {
	for _, group := range []struct {
		name    string
		headers []string
	}{
		{"common", []string{"bytes=123456-234567", "bytes=0-4095", "bytes=1278-", "bytes=-4096"}},
		{"extended", []string{"bytes=9223372036854775807-", "bytes=+123-+456", "bytes=-9223372036854775808", "bytes=0-123,,456"}},
	} {
		b.Run(group.name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				ma21RangeSink, _, _ = parseRangeSpec(group.headers[i&3], 17000000)
				i++
			}
		})
	}
}

func ma21Root(tb testing.TB, n int, refs bool) *Store {
	tb.Helper()
	s := &Store{root: tb.TempDir()}
	dir := tierPackDir(s.root, tierCold)
	if err := os.MkdirAll(dir, 0700); err != nil {
		tb.Fatal(err)
	}
	packs := make([]packInfo, 0, n)
	for i := range n {
		name := fmt.Sprintf("pack-%08d", i)
		if i%7 == 0 {
			name += remoteRetiredSuffix
		}
		p := filepath.Join(dir, name)
		if e := os.WriteFile(p, nil, 0600); e != nil {
			tb.Fatal(e)
		}
		if refs && i%7 != 0 {
			// Duplicate bundle names must use the latest reported object size.
			k := fmt.Sprintf("obj-%08d", i/4)
			registerRemoteBody(p, &remoteBody{side: remoteSidecar{Key: k, ObjectSize: int64(128 + i/2)}})
			tb.Cleanup(func() { unregisterRemoteBody(p) })
			packs = append(packs, packInfo{path: p, tier: tierCold, size: 16})
		}
	}
	s.packSt.Store(&packState{packs: packs})
	return s
}
func TestMA21StatusParity(t *testing.T) {
	for _, n := range []int{0, 12, 283} {
		s := ma21Root(t, n, true)
		a, b := s.remoteStatus(), s.ma21StockStatus()
		if a != b {
			t.Fatal(a, b)
		}
	}
}
func BenchmarkMA21Status(b *testing.B) {
	for _, n := range []int{64, 2048} {
		for _, refs := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/refs=%t", n, refs), func(b *testing.B) {
				s := ma21Root(b, n, refs)
				b.ReportAllocs()
				for b.Loop() {
					ma21StatusSink = s.remoteStatus()
				}
			})
		}
	}
}

type ma21Transport func(*http.Request) (*http.Response, error)

func (f ma21Transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
func ma21Uploads(n int) *remoteStore {
	r := newRemoteStore(remoteConfig{Endpoint: "http://fixture.invalid", Bucket: "bucket", Prefix: "parent/child", StoreID: "audit", Region: "local"})
	r.creds = Credentials{AccessKeyID: "fixture", SecretAccessKey: "fixture"}
	var b strings.Builder
	b.WriteString("<ListMultipartUploadsResult>")
	for i := range n {
		fmt.Fprintf(&b, "<Upload><Key>%spacks/%064x%s</Key><UploadId>%d</UploadId><Initiated>2021-01-01T00:00:00Z</Initiated></Upload>", r.keyRoot(), i, packFileSuffix, i)
	}
	b.WriteString("</ListMultipartUploadsResult>")
	s := b.String()
	r.http.Transport = ma21Transport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.URL.Query().Get("prefix") != r.keyRoot() {
			return nil, fmt.Errorf("unexpected local request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), ContentLength: int64(len(s)), Body: io.NopCloser(strings.NewReader(s)), Request: req}, nil
	})
	return r
}
func TestMA21UploadDryRun(t *testing.T) {
	r := ma21Uploads(129)
	defer r.close()
	n, e := r.abortStaleUploads(0, false)
	if e != nil || n != 129 {
		t.Fatalf("stale %d: %v", n, e)
	}
}
func BenchmarkMA21Uploads(b *testing.B) {
	for _, n := range []int{8, 512} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			r := ma21Uploads(n)
			defer r.close()
			b.ReportAllocs()
			for b.Loop() {
				num, e := r.abortStaleUploads(0, false)
				if e != nil || num != n {
					b.Fatalf("stale %d: %v", num, e)
				}
			}
		})
	}
}
func BenchmarkMA21Door(b *testing.B) {
	for _, n := range []int{32, 512} {
		b.Run(fmt.Sprintf("%dMiB", n), func(b *testing.B) {
			c := newChunkCache(int64(n) << 20)
			var keys [512][32]byte
			for i := range keys {
				keys[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
			}
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				if c.repeat(&keys[i&511]) {
					ma21NumSink++
				}
				i++
			}
		})
	}
}
func TestMA21OversizeCacheAccounting(t *testing.T) {
	c := newChunkCache(256 << 10)
	p := bytes.Repeat([]byte{1}, 32<<10)
	k := sha256.Sum256(p)
	for range 20 {
		c.offer(&k, p, c.epoch.Load())
	}
	if a := c.stats(); a.Admits != 0 || a.Entries != 0 || a.Bytes != 0 || a.StaleDrop != 0 {
		t.Fatal(a)
	}
	c.purge()
	c.offer(&k, p, 0)
	c.offer(&k, p, 0)
	if a := c.stats(); a.StaleDrop != 1 || a.Entries != 0 {
		t.Fatal(a)
	}
}
func BenchmarkMA21Offer(b *testing.B) {
	for _, sz := range []int{2048, 32768, 131072} {
		b.Run(fmt.Sprint(sz), func(b *testing.B) {
			c := newChunkCache(256 << 10)
			p := make([]byte, sz)
			var keys [512][32]byte
			for i := range keys {
				keys[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
			}
			e := c.epoch.Load()
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				k := &keys[i&511]
				c.repeat(k)
				c.offer(k, p, e)
				i++
			}
		})
	}
}

func ma21StreamRecords(n int) []nativeStreamRecord {
	out := make([]nativeStreamRecord, n)
	for i := range out {
		out[i] = nativeStreamRecord{sum: sha256.Sum256([]byte(fmt.Sprint(i))), logical: 4096, wire: 4096, codec: packCodecRaw}
	}
	return out
}
func TestMA21FramingParity(t *testing.T) {
	for _, n := range []int{1, 16, 128, 512} {
		rec := ma21StreamRecords(n)
		h, e, l := encodeNativeStreamPlan(rec)
		x, y, z := ma21BasePlan(rec)
		if !bytes.Equal(x, h) || !bytes.Equal(y, e) || z != l {
			t.Fatal("wire mismatch", n)
		}
		got, footer, err := readNativeStreamPlan(bytes.NewReader(h), l)
		if err != nil || !bytes.Equal(footer[:], e) || len(got) != n {
			t.Fatal(n, len(got), err)
		}
		for i := range rec {
			if rec[i] != got[i] {
				t.Fatal(rec[i], got[i])
			}
		}
	}
}
func BenchmarkMA21StreamPlan(b *testing.B) {
	for _, n := range []int{1, 16, 128, 512} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rec := ma21StreamRecords(n)
			ma21Plans = make([][]byte, 2)
			b.ReportAllocs()
			for b.Loop() {
				ma21Plans[0], ma21Plans[1], _ = encodeNativeStreamPlan(rec)
			}
		})
	}
}
func TestMA21FlightLifecycle(t *testing.T) {
	f := &nativeStreamFlights{}
	rows := ma21StreamRecords(8)
	finish, ok := f.start(rows)
	if !ok {
		t.Fatal("did not accept flight")
	}
	no := [32]byte{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, keys := range [][][32]byte{{no}, {no, rows[2].sum}, {no, no, rows[2].sum, no, no}} {
		d := f.await(ctx, keys)
		if (len(keys) == 1) != (d == nil) {
			t.Fatal(keys, d)
		}
	}
	finish()
	if e := f.await(ctx, [][32]byte{rows[2].sum}); e != nil {
		t.Fatal(e)
	}
}
func BenchmarkMA21Flight(b *testing.B) {
	for _, n := range []int{1, 4, 32, 128} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			f := &nativeStreamFlights{}
			dead := [32]byte{255, 255}
			q := make([][32]byte, n)
			for i := range q {
				q[i] = dead
				q[i][31] = byte(i)
			}
			rs := ma21StreamRecords(256)
			for range 8 {
				finish, ok := f.start(rs)
				if !ok {
					b.Fatal("flight cap")
				}
				defer finish()
			}
			ctx := context.Background()
			b.ReportAllocs()
			for b.Loop() {
				if err := f.await(ctx, q); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
func ma21Pipe(tb testing.TB, authentic bool) (*Store, *servedManifest, []byte) {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	if e = s.CreateBucket("ma21-test"); e != nil {
		tb.Fatal(e)
	}
	const n = 8 << 20
	body := make([]byte, n)
	if authentic {
		f, e := os.Open(os.Getenv("MA21_INPUT"))
		if e != nil {
			tb.Fatal(e)
		}
		defer f.Close()
		r, e := gzip.NewReader(f)
		if e != nil {
			tb.Fatal(e)
		}
		defer r.Close()
		if _, e = io.ReadFull(r, body); e != nil {
			tb.Fatal(e)
		}
	} else {
		r := rand.NewChaCha8([32]byte{21, 3})
		r.Read(body)
	}
	if _, e = s.PutObject("ma21-test", "key", body, "", nil); e != nil {
		tb.Fatal(e)
	}
	_, m, e := s.headServed("ma21-test", "key")
	if e != nil {
		tb.Fatal(e)
	}
	return s, m, body
}
func ma21Consume(tb testing.TB, s *Store, m *servedManifest, want []byte, full bool) {
	tb.Helper()
	s.pipeStreams.Add(1)
	r := s.newPipeReader(m, byteRange{start: 7, end: int64(len(want)) - 8})
	defer r.close()
	got := 7
	for {
		v, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil || !bytes.Equal(v, want[got:got+len(v)]) {
			tb.Fatalf("reader at %d: %v", got, e)
		}
		got += len(v)
		if !full {
			return
		}
	}
	if got != len(want)-7 || s.pipeStreams.Load() != 0 {
		tb.Fatalf("end %d, slots %d", got, s.pipeStreams.Load())
	}
}
func TestMA21Pipe(t *testing.T) {
	s, m, body := ma21Pipe(t, false)
	for i := range 8 {
		ma21Consume(t, s, m, body, i%2 == 0)
	}
	if s.pipeStreams.Load() != 0 {
		t.Fatal("worker lifecycle")
	}
}
func BenchmarkMA21Pipe(b *testing.B) {
	for _, auth := range []bool{false, true} {
		b.Run(fmt.Sprintf("archive=%t", auth), func(b *testing.B) {
			if auth && os.Getenv("MA21_INPUT") == "" {
				b.Skip("archive path not provided")
			}
			s, m, body := ma21Pipe(b, auth)
			b.SetBytes(int64(len(body) - 14))
			b.ReportAllocs()
			for b.Loop() {
				ma21Consume(b, s, m, body, true)
			}
		})
	}
}
