package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

var ma23PlanSink syncPlan
var ma23FrameSink []byte
var ma23RemoteSink replicationPlan

func ma23Locals(n int, dup bool) ([]syncLocalChunk, int64) {
	out := make([]syncLocalChunk, n)
	m := n
	if dup {
		m = max(1, n/16)
	}
	var off int64
	for i := range out {
		id := i % m
		size := int64(1024 + id%65536)
		out[i] = syncLocalChunk{SHA256: fmt.Sprintf("%064x", id), Length: size, Offset: off}
		off += size
	}
	return out, off
}
func TestMA23LocalPlanParity(t *testing.T) {
	for _, n := range []int{0, 1, 24, 8192} {
		for _, d := range []bool{false, true} {
			c, tot := ma23Locals(n, d)
			w, g := ma23StockPlan(c, tot), buildSyncPlan(c, tot)
			if !slices.Equal(w.ordered, g.ordered) || !slices.Equal(w.unique, g.unique) || w.logicalBytes != g.logicalBytes || len(w.offsetBySHA) != len(g.offsetBySHA) {
				t.Fatal(n, d)
			}
			for k, v := range w.offsetBySHA {
				if x, ok := g.offsetBySHA[k]; !ok || x != v {
					t.Fatal(k, v, x)
				}
			}
		}
	}
}
func BenchmarkMA23LocalPlan(b *testing.B) {
	for _, n := range []int{256, 16384} {
		for _, d := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/dup=%t", n, d), func(b *testing.B) {
				c, tot := ma23Locals(n, d)
				b.ReportAllocs()
				for b.Loop() {
					ma23PlanSink = buildSyncPlan(c, tot)
				}
			})
		}
	}
}

func ma23Descriptors(n int) []syncChunkDescriptor {
	x, _ := ma23Locals(n, false)
	out := make([]syncChunkDescriptor, n)
	for i, row := range x {
		h := row.SHA256
		if i%9 == 0 {
			h = strings.ToUpper(h)
		}
		out[i] = syncChunkDescriptor{SHA256: h, Length: row.Length}
	}
	return out
}
func TestMA23DescriptorParity(t *testing.T) {
	for _, kind := range []byte{bulkKindFetch, bulkKindNegotiate} {
		for _, n := range []int{1, 8, 128, 4096} {
			d := ma23Descriptors(n)
			a, e := ma23StockDesc(kind, d)
			if e != nil {
				t.Fatal(e)
			}
			b, e := encodeBulkDescriptors(kind, d)
			if e != nil || !bytes.Equal(a, b) {
				t.Fatal(kind, n, e)
			}
		}
	}
}
func BenchmarkMA23Descriptor(b *testing.B) {
	for _, n := range []int{16, 256, 4096} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			d := ma23Descriptors(n)
			b.ReportAllocs()
			for b.Loop() {
				a, e := encodeBulkDescriptors(bulkKindFetch, d)
				if e != nil {
					b.Fatal(e)
				}
				ma23FrameSink = a
			}
		})
	}
}

func TestMA23Budget(t *testing.T) {
	b := newByteBudget(8192)
	a, e := b.acquire(context.Background(), 8192)
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	done := make(chan error, 1)
	wg.Go(func() {
		r, e := b.acquire(ctx, 4096)
		if e == nil {
			r()
		}
		done <- e
	})
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled wait did not terminate")
	}
	wg.Wait()
	a()
	r, e := b.acquire(context.Background(), 12288)
	if e != nil || b.avail != 0 {
		t.Fatal(b.avail, e)
	}
	r()
	if b.avail != 8192 {
		t.Fatal(b.avail)
	}
	if _, e = b.acquire(ctx, 1); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
func BenchmarkMA23Budget(b *testing.B) {
	for _, n := range []int64{4096, 8 << 20} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			k := newByteBudget(64 << 20)
			ctx := context.Background()
			b.ReportAllocs()
			for b.Loop() {
				r, e := k.acquire(ctx, n)
				if e != nil {
					b.Fatal(e)
				}
				r()
			}
		})
	}
}

func ma23ResetFrames() {
	bulkFrames.Lock()
	bulkFrames.free = nil
	bulkFrames.Unlock()
}
func ma23FreeBytes() (int64, int) {
	bulkFrames.Lock()
	defer bulkFrames.Unlock()
	var n int64
	for _, v := range bulkFrames.free {
		n += int64(cap(v))
	}
	return n, len(bulkFrames.free)
}
func TestMA23FrameAllocator(t *testing.T) {
	ma23ResetFrames()
	defer ma23ResetFrames()
	for _, n := range []int64{18000, 312000, 3 << 20, 7 << 20, 8<<20 + 91} {
		parts := make([][]byte, 4)
		var held int64
		for i := range parts {
			b := getBulkFrame(n)
			if len(b) != 0 || int64(cap(b)) < n {
				t.Fatal(n, len(b), cap(b))
			}
			held += int64(cap(b))
			parts[i] = append(b, byte(i+1))
		}
		for i, p := range parts {
			if p[0] != byte(i+1) {
				t.Fatal("allocator aliases owned frame")
			}
			putBulkFrame(p[:0])
		}
		f, count := ma23FreeBytes()
		if count > maxBulkWorkers+1 || f > int64(bulkFrameCap())*int64(maxBulkWorkers+1) {
			t.Fatal(f, count)
		}
		fmt.Printf("FRAME,%d,%d,%d,%d\n", n, held, f, count)
	}
}
func BenchmarkMA23Frames(b *testing.B) {
	for _, typ := range []string{"tiny", "mixed", "large"} {
		b.Run(typ, func(b *testing.B) {
			ma23ResetFrames()
			defer ma23ResetFrames()
			var sizes []int64
			switch typ {
			case "tiny":
				sizes = []int64{18000, 22000, 38000, 51000}
			case "mixed":
				sizes = []int64{18000, 3 << 20, 72000, 8 << 20, 390000, 1 << 20, 110000, 6 << 20, 40960, 670000}
			default:
				sizes = []int64{8 << 20, 7 << 20, 8 << 20}
			}
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				var hold [4][]byte
				for k := range hold {
					hold[k] = getBulkFrame(sizes[(i+k)%len(sizes)])
				}
				for _, x := range hold {
					putBulkFrame(x)
				}
				i++
			}
			bytes, _ := ma23FreeBytes()
			b.ReportMetric(float64(bytes), "idle_B")
		})
	}
}

type ma23Server struct {
	store *Store
	cfg   syncClientConfig
}

func ma23Peer(tb testing.TB, tag string) ma23Server {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	if e = s.CreateBucket("ma23-fixture"); e != nil {
		tb.Fatal(e)
	}
	c := Credentials{AccessKeyID: tag, SecretAccessKey: tag + "-local-fixture"}
	ts := httptest.NewServer(NewServer(s, c, "us-east-1"))
	tb.Cleanup(ts.Close)
	return ma23Server{s, syncClientConfig{Endpoint: ts.URL, Bucket: "ma23-fixture", Key: "item", Region: "us-east-1", Creds: c, HTTPClient: ts.Client(), Workers: 4}}
}
func ma23Payload(tb testing.TB, p ma23Server, n, size int) ([]syncChunkDescriptor, [][]byte) {
	tb.Helper()
	d := make([]syncChunkDescriptor, n)
	b := make([][]byte, n)
	for i := range d {
		piece := bytes.Repeat([]byte{byte(i), byte(i >> 8), 42, 23}, size/4)
		sum, e := p.store.casWrite(piece)
		if e != nil || sum != sha256.Sum256(piece) {
			tb.Fatal(e)
		}
		d[i] = syncChunkDescriptor{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(piece))}
		b[i] = piece
	}
	return d, b
}
func TestMA23SignedFetch(t *testing.T) {
	src := ma23Peer(t, "source")
	d, a := ma23Payload(t, src, 41, 4096)
	d[0].SHA256 = strings.ToUpper(d[0].SHA256)
	var stock, got bytes.Buffer
	if e := ma23StockFetch(context.Background(), src.cfg, d, nil, &stock); e != nil {
		t.Fatal(e)
	}
	n := 0
	e := fetchBulkChunks(context.Background(), src.cfg, d, func(i int, p []byte) error {
		if i != n || !bytes.Equal(p, a[i]) {
			return fmt.Errorf("record mismatch at %d", i)
		}
		n++
		return nil
	}, &got)
	if e != nil || n != len(d) || !bytes.Equal(stock.Bytes(), got.Bytes()) {
		t.Fatal(e, n, stock.Len(), got.Len())
	}
}
func BenchmarkMA23Fetch(b *testing.B) {
	for _, n := range []int{8, 64} {
		for _, sz := range []int{2048, 32768} {
			b.Run(fmt.Sprintf("%d/%d", n, sz), func(b *testing.B) {
				p := ma23Peer(b, "source-benchmark")
				d, a := ma23Payload(b, p, n, sz)
				b.ReportAllocs()
				b.SetBytes(int64(n * sz))
				for b.Loop() {
					if e := fetchBulkChunks(context.Background(), p.cfg, d, func(i int, data []byte) error {
						if !bytes.Equal(data, a[i]) {
							return errors.New("local fixture differs")
						}
						return nil
					}, nil); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
func TestMA23SignedRelay(t *testing.T) {
	src, dst := ma23Peer(t, "source-relay"), ma23Peer(t, "dest-relay")
	d, p := ma23Payload(t, src, 88, 4096)
	pol := bulkPolicy{maxRecords: 32, targetBytes: 64 << 10}
	if e := relayBulkChunks(context.Background(), 4, src.cfg, dst.cfg, pol, d, "local fixture"); e != nil {
		t.Fatal(e)
	}
	for i, row := range d {
		key, e := decodeHexSHA256(row.SHA256)
		if e != nil {
			t.Fatal(e)
		}
		got, e := dst.store.casRead(key)
		if e != nil || !bytes.Equal(got, p[i]) {
			t.Fatal(i, e)
		}
	}
}
func BenchmarkMA23Relay(b *testing.B) {
	for _, n := range []int{12, 64} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			src, dst := ma23Peer(b, "source-relay-bench"), ma23Peer(b, "dest-relay-bench")
			d, _ := ma23Payload(b, src, n, 4096)
			ma23ResetFrames()
			defer ma23ResetFrames()
			b.ReportAllocs()
			b.SetBytes(int64(n * 4096))
			pol := bulkPolicy{maxRecords: 32, targetBytes: 64 << 10}
			for b.Loop() {
				if e := relayBulkChunks(context.Background(), 4, src.cfg, dst.cfg, pol, d, "local fixture"); e != nil {
					b.Fatal(e)
				}
			}
			v, _ := ma23FreeBytes()
			b.ReportMetric(float64(v), "idle_B")
		})
	}
}
func ma23SourcePlanFixture(tb testing.TB, n int, dup bool) (replicateConfig, int, int) {
	tb.Helper()
	src, dst := ma23Peer(tb, "source-plan"), ma23Peer(tb, "dest-plan")
	distinct := n
	if dup {
		distinct = max(1, n/4)
	}
	d, data := ma23Payload(tb, src, distinct, 1024)
	for i := range d {
		if i%2 == 0 {
			if _, e := dst.store.casWrite(data[i]); e != nil {
				tb.Fatal(e)
			}
		}
	}
	want := make([]syncChunkDescriptor, n)
	for i := range want {
		want[i] = d[i%distinct]
	}
	srv := NewServer(src.store, src.cfg.Creds, src.cfg.Region)
	w := httptest.NewRecorder()
	srv.commitSyncRequest(w, syncCommitRequest{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm, Bucket: src.cfg.Bucket, Key: src.cfg.Key, Chunks: want})
	if w.Code != 200 {
		tb.Fatal(w.Code, w.Body.String())
	}
	return replicateConfig{Source: src.cfg, Dest: dst.cfg, session: newSyncSession()}, distinct, (distinct / 2) * 1024
}
func TestMA23RemotePlan(t *testing.T) {
	for _, dup := range []bool{false, true} {
		c, d, b := ma23SourcePlanFixture(t, 128, dup)
		p, e := planReplication(c)
		if e != nil || len(p.plan.ordered) != 128 || len(p.plan.unique) != d || p.wouldTransferBytes != int64(b) {
			t.Fatal(e, p.wouldTransferBytes, d, b)
		}
		for i, row := range p.plan.ordered {
			if row.Offset != 0 || row.SHA256 != p.desc.Chunks[i].SHA256 || row.Length != p.desc.Chunks[i].Length {
				t.Fatal(i, row)
			}
		}
	}
}
func BenchmarkMA23RemotePlan(b *testing.B) {
	for _, n := range []int{256, 1024} {
		for _, dup := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/dup=%t", n, dup), func(b *testing.B) {
				c, distinct, want := ma23SourcePlanFixture(b, n, dup)
				if _, e := planReplication(c); e != nil {
					b.Fatal(e)
				}
				b.ReportAllocs()
				for b.Loop() {
					p, e := planReplication(c)
					if e != nil || len(p.plan.unique) != distinct || p.wouldTransferBytes != int64(want) {
						b.Fatal(e)
					}
					ma23RemoteSink = p
				}
			})
		}
	}
}
