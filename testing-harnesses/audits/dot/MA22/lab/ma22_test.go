package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

var ma22Sink []byte
var ma22Chunks []syncLocalChunk
var ma22Index *snapshotIndex
var ma22Results []transferOutcome

func ma22RootFixture(tb testing.TB, n int) (*Server, *http.Request) {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	b := "ma22-fixture"
	if e = s.CreateBucket(b); e != nil {
		tb.Fatal(e)
	}
	rand := rand.NewChaCha8([32]byte{22, 8})
	body := make([]byte, 32<<10)
	rand.Read(body)
	put := func(key string, p []byte) {
		ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
		if e != nil {
			tb.Fatal(e)
		}
		if _, e = s.commitIngested(b, key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
			tb.Fatal(e)
		}
	}
	put("focus", body)
	for i := range n {
		if i%13 == 0 {
			put(fmt.Sprintf("alias-%d", i), body)
			continue
		}
		p := make([]byte, 24<<10)
		rand.Read(p)
		put(fmt.Sprintf("unrelated-%d", i), p)
	}
	return NewServer(s, Credentials{}, "us-east-1"), httptest.NewRequest(http.MethodGet, "/_zeros3/v1/reachability?bucket="+b+"&key=focus", nil)
}
func TestMA22RootQueryParity(t *testing.T) {
	for _, n := range []int{0, 24, 96} {
		srv, req := ma22RootFixture(t, n)
		a, b := httptest.NewRecorder(), httptest.NewRecorder()
		srv.ma22StockReach(a, req)
		srv.handleReachabilityQuery(b, req)
		if a.Code != 200 || b.Code != 200 || !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
			t.Fatalf("reachability differential %d %d %d: %s vs %s", n, a.Code, b.Code, a.Body.String(), b.Body.String())
		}
		var out reachabilityQueryResponse
		if e := json.Unmarshal(b.Body.Bytes(), &out); e != nil || len(out.Chunks) == 0 {
			t.Fatal(e)
		}
		for _, v := range out.Chunks {
			want := 1 + (n+12)/13
			if v.RootCount != want || v.ReachableElsewhere != (want > 1) {
				t.Fatal(v, want)
			}
		}
	}
}
func BenchmarkMA22Roots(b *testing.B) {
	for _, n := range []int{48, 320} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			srv, req := ma22RootFixture(b, n)
			b.ReportAllocs()
			for b.Loop() {
				w := httptest.NewRecorder()
				srv.handleReachabilityQuery(w, req)
				if w.Code != 200 {
					b.Fatal(w.Code, w.Body.String())
				}
				ma22Sink = w.Body.Bytes()
			}
		})
	}
}

func ma22File(tb testing.TB, n int, auth bool) string {
	tb.Helper()
	p := filepath.Join(tb.TempDir(), "input")
	f, e := os.Create(p)
	if e != nil {
		tb.Fatal(e)
	}
	defer f.Close()
	if auth {
		in, e := os.Open(os.Getenv("MA22_ARCHIVE"))
		if e != nil {
			tb.Fatal(e)
		}
		defer in.Close()
		r, e := gzip.NewReader(in)
		if e != nil {
			tb.Fatal(e)
		}
		defer r.Close()
		if _, e = io.CopyN(f, r, int64(n)); e != nil {
			tb.Fatal(e)
		}
	} else {
		p := make([]byte, n)
		r := rand.NewChaCha8([32]byte{22, 31})
		r.Read(p)
		if _, e = f.Write(p); e != nil {
			tb.Fatal(e)
		}
	}
	return p
}
func TestMA22ScanParity(t *testing.T) {
	for _, n := range []int{0, 1, 4096, 65536, 1 << 20, 5 << 20} {
		f := ma22File(t, n, false)
		a, x, e := ma22StockScan(f)
		if e != nil {
			t.Fatal(e)
		}
		b, y, e := scanLocalFileForSync(f)
		if e != nil || x != int64(n) || x != y || !slices.Equal(a, b) {
			t.Fatal(n, x, y, e)
		}
		for _, chunk := range b {
			r, e := os.Open(f)
			if e != nil {
				t.Fatal(e)
			}
			p := make([]byte, chunk.Length)
			m, e := r.ReadAt(p, chunk.Offset)
			r.Close()
			if e != nil || m != len(p) || fmt.Sprintf("%x", sha256.Sum256(p)) != chunk.SHA256 {
				t.Fatal(chunk, m, e)
			}
		}
	}
}
func BenchmarkMA22Scan(b *testing.B) {
	for _, n := range []int{128 << 10, 6 << 20} {
		for _, a := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/archive=%t", n, a), func(b *testing.B) {
				if a && os.Getenv("MA22_ARCHIVE") == "" {
					b.Skip("archive path unavailable")
				}
				p := ma22File(b, n, a)
				b.SetBytes(int64(n))
				b.ReportAllocs()
				for b.Loop() {
					got, sz, e := scanLocalFileForSync(p)
					if e != nil || sz != int64(n) {
						b.Fatal(sz, e)
					}
					ma22Chunks = got
				}
			})
		}
	}
}

func TestMA22WorkerSerial(t *testing.T) {
	errTrial := errors.New("normal test task failed")
	for _, w := range []int{1, 2} {
		for _, stop := range []bool{false, true} {
			var calls atomic.Int64
			items := make([]transferWork, 21)
			for i := range items {
				items[i] = transferWork{SHA256: fmt.Sprint(i), Length: int64(i), Do: func(ctx context.Context) error {
					if err := ctx.Err(); err != nil {
						return err
					}
					calls.Add(1)
					if i == 2 {
						return errTrial
					}
					return nil
				}}
			}
			r := runTransferWorkers(context.Background(), w, items, stop)
			if len(r) != len(items) || !errors.Is(firstTransferError(r), errTrial) {
				t.Fatal(w, stop, r)
			}
			for i, a := range r {
				if a.SHA256 != items[i].SHA256 || a.Length != items[i].Length {
					t.Fatal(w, i, a)
				}
				if i > 2 && w == 1 && stop && !errors.Is(a.Err, context.Canceled) {
					t.Fatal(i, a)
				}
			}
			if (!stop && calls.Load() != 21) || (w == 1 && stop && calls.Load() != 3) {
				t.Fatal(w, stop, calls.Load())
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			calls.Store(0)
			r = runTransferWorkers(ctx, w, items, stop)
			if calls.Load() != 0 || !errors.Is(firstTransferError(r), context.Canceled) {
				t.Fatal(r, calls.Load())
			}
		}
	}
}
func BenchmarkMA22Workers(b *testing.B) {
	for _, w := range []int{1, 4} {
		for _, n := range []int{1, 64, 512} {
			b.Run(fmt.Sprintf("%d/%d", w, n), func(b *testing.B) {
				q := make([]transferWork, n)
				for i := range q {
					q[i] = transferWork{SHA256: fmt.Sprint(i), Length: int64(i), Do: func(ctx context.Context) error { return ctx.Err() }}
				}
				b.ReportAllocs()
				for b.Loop() {
					ma22Results = runTransferWorkers(context.Background(), w, q, true)
				}
			})
		}
	}
}

type ma22ReadErr struct {
	p    []byte
	done bool
}

func (r *ma22ReadErr) Read(buf []byte) (int, error) {
	if len(r.p) == 0 {
		return 0, io.ErrUnexpectedEOF
	}
	n := copy(buf, r.p)
	r.p = r.p[n:]
	if len(r.p) == 0 {
		return n, io.ErrUnexpectedEOF
	}
	return n, nil
}
func TestMA22PeerReadParity(t *testing.T) {
	for _, row := range []struct {
		decl, limit, size int64
		systemError       bool
	}{
		{4096, 4096, 4096, false}, {4096, 4096, 4097, false}, {-1, 4096, 4096, false}, {-1, 4096, 4097, false},
		{8192, 16384, 4123, false}, {8192, 16384, 4123, true}, {-1, 16384, 4123, true}, {16385, 16384, 12, false},
		{16, 16384, 8200, false}, {262144, 1 << 20, 111, false}, {0, 16384, 0, false},
	} {
		data := bytes.Repeat([]byte{23}, int(row.size))
		newResp := func() *http.Response {
			var r io.Reader = bytes.NewReader(data)
			if row.systemError {
				r = &ma22ReadErr{p: data}
			}
			return &http.Response{ContentLength: row.decl, Body: io.NopCloser(r)}
		}
		x, e := ma22StockPeer(newResp(), row.limit)
		y, f := readPeerBody(newResp(), row.limit)
		if !bytes.Equal(x, y) || fmt.Sprint(e) != fmt.Sprint(f) || errors.Is(e, errPeerResponseTooLarge) != errors.Is(f, errPeerResponseTooLarge) {
			t.Fatal(row, len(x), len(y), e, f)
		}
	}
}
func BenchmarkMA22Peer(b *testing.B) {
	for _, sz := range []int{1024, 8 << 10, 64 << 10, 256 << 10, 1 << 20} {
		for _, known := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/known=%t", sz, known), func(b *testing.B) {
				p := bytes.Repeat([]byte{99}, sz)
				n := int64(-1)
				if known {
					n = int64(sz)
				}
				b.ReportAllocs()
				b.SetBytes(int64(sz))
				for b.Loop() {
					v, e := readPeerBody(&http.Response{ContentLength: n, Body: io.NopCloser(bytes.NewReader(p))}, int64(2<<20))
					if e != nil || len(v) != sz {
						b.Fatal(e, len(v))
					}
					ma22Sink = v
				}
			})
		}
	}
}

func ma22Snapshot(n int) snapshotDescriptorV1 {
	d := snapshotDescriptorV1{SourceBucket: "ma22-fixture", Entries: make([]snapshotEntryV1, n)}
	for i := range d.Entries {
		d.Entries[i] = snapshotEntryV1{Key: fmt.Sprintf("k/%08d", i), ManifestUUID: fmt.Sprintf("12345678-1234-7123-8123-%012x", i), ManifestSHA256: fmt.Sprintf("%064x", i+1)}
	}
	return d
}
func TestMA22SnapshotIndexParity(t *testing.T) {
	d := ma22Snapshot(283)
	x, e := ma22StockSnapshot("id", d, nil)
	if e != nil {
		t.Fatal(e)
	}
	y, e := newSnapshotIndex("id", d, nil)
	if e != nil || !slices.Equal(x.keys, y.keys) || !slices.Equal(x.mans, y.mans) || !slices.Equal(x.sums, y.sums) || x.cost != y.cost {
		t.Fatal(e)
	}
	for i, k := range x.keys {
		if j, ok := y.find(k); !ok || i != j {
			t.Fatal(k, j, ok)
		}
	}
	d.Entries[1].ManifestSHA256 = "not decoded"
	_, e = ma22StockSnapshot("id", d, nil)
	_, f := newSnapshotIndex("id", d, nil)
	if fmt.Sprint(e) != fmt.Sprint(f) || !errors.Is(f, errSnapshotCorrupt) {
		t.Fatal(e, f)
	}
}
func BenchmarkMA22Snapshot(b *testing.B) {
	for _, n := range []int{64, 2048, 16384} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			d := ma22Snapshot(n)
			b.ReportAllocs()
			for b.Loop() {
				v, e := newSnapshotIndex("id", d, nil)
				if e != nil {
					b.Fatal(e)
				}
				ma22Index = v
			}
		})
	}
}

func ma22NegFixture(tb testing.TB, n int, present bool) (*Server, []byte) {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	q := syncNegotiateRequest{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm, Chunks: make([]syncChunkDescriptor, n)}
	for i := range q.Chunks {
		p := []byte(fmt.Sprintf("prepared replication example %05d", i%max(1, n*3/4)))
		sum := sha256.Sum256(p)
		if present && i%4 != 0 {
			d, e := s.casWrite(p)
			if e != nil || d != sum {
				tb.Fatal(e)
			}
		}
		key := hex.EncodeToString(sum[:])
		if i%9 == 0 {
			key = strings.ToUpper(key)
		}
		q.Chunks[i] = syncChunkDescriptor{SHA256: key, Length: int64(len(p))}
	}
	v, e := json.Marshal(q)
	if e != nil {
		tb.Fatal(e)
	}
	return NewServer(s, Credentials{}, "us-east-1"), v
}
func TestMA22NegotiateParity(t *testing.T) {
	for _, have := range []bool{false, true} {
		s, v := ma22NegFixture(t, 64, have)
		a, b := httptest.NewRecorder(), httptest.NewRecorder()
		s.ma22StockNeg(a, v)
		s.handleSyncNegotiate(b, v)
		if a.Code != 200 || b.Code != 200 || !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
			t.Fatal(a.Code, b.Code, a.Body.String(), b.Body.String())
		}
	}
}
func BenchmarkMA22Negotiate(b *testing.B) {
	for _, n := range []int{64, 512} {
		for _, have := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/present=%t", n, have), func(b *testing.B) {
				s, v := ma22NegFixture(b, n, have)
				b.ReportAllocs()
				for b.Loop() {
					w := httptest.NewRecorder()
					s.handleSyncNegotiate(w, v)
					if w.Code != 200 {
						b.Fatal(w.Code, w.Body.String())
					}
					ma22Sink = w.Body.Bytes()
				}
			})
		}
	}
}
