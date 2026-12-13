package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
)

func ma2697Fixture(t testing.TB) (*Store, []bundleChunkDesc, []int) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	x := rand.New(rand.NewPCG(2697, 3))
	for i := 0; i < 160; i++ {
		n := 640
		if i >= 140 {
			n = 58 << 10
		}
		p := make([]byte, n)
		for at := range p {
			if i%2 == 0 {
				p[at] = byte(x.IntN(8))
			} else {
				p[at] = byte(x.IntN(256))
			}
		}
		if _, e = s.PutObject("b", fmt.Sprintf("key-%03d", i), p, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	d, e := s.captureSnapshotEntries("b", "")
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.planBundleSnapshotFrame(snapshotDescriptorV1{Entries: d}, nil)
	if e != nil {
		t.Fatal(e)
	}
	var counts []int
	for i, r := range p.plan {
		if r.length > packPresetMaxRecord {
			counts = append(counts, i)
		}
	}
	if len(counts) < 5 {
		t.Fatal("not enough large-chunk controls")
	}
	return s, p.plan, counts
}

type ma2697Code func([]bundleChunkDesc, func(int) bool, bool, func(int, *bundleCodedChunk) error) error

func ma2697Bytes(enc ma2697Code, p []bundleChunkDesc, want func(int) bool, compress bool) ([32]byte, error) {
	h := sha256.New()
	hdr := make([]byte, bundleChunkHdr)
	err := enc(p, want, compress, func(i int, r *bundleCodedChunk) error {
		if r == nil {
			return nil
		}
		return writeBundleChunkRecord(h, hdr, p[i], r.payload, r.codec)
	})
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, err
}

func ma2697ExactWire(enc ma2697Code, p []bundleChunkDesc, want func(int) bool, compress bool) ([]byte, error) {
	var out bytes.Buffer
	hdr := make([]byte, bundleChunkHdr)
	err := enc(p, want, compress, func(i int, r *bundleCodedChunk) error {
		if r == nil {
			return nil
		}
		return writeBundleChunkRecord(&out, hdr, p[i], r.payload, r.codec)
	})
	return out.Bytes(), err
}

func TestMA2697WorkerCompressionExact(t *testing.T) {
	s, p, big := ma2697Fixture(t)
	for _, w := range []func(int) bool{func(int) bool { return false }, func(i int) bool { return i == big[0] }, func(i int) bool { return p[i].length <= packPresetMaxRecord }, func(int) bool { return true }} {
		for _, compress := range []bool{false, true} {
			a, ae := ma2697ExactWire(s.ma2697StockCodeBundleChunks, p, w, compress)
			b, be := ma2697ExactWire(s.codeBundleChunks, p, w, compress)
			if ae != nil || be != nil || !bytes.Equal(a, b) {
				t.Fatal(len(a), len(b), ae, be)
			}
		}
	}
}

var ma2697Digest [32]byte

func BenchmarkMA2697WorkerCompression(b *testing.B) {
	s, p, big := ma2697Fixture(b)
	for _, procs := range []int{2, 8} {
		for _, lane := range []struct {
			name string
			want func(int) bool
		}{
			{"one-big", func(i int) bool { return i == big[0] }},
			{"small-only", func(i int) bool { return p[i].length <= packPresetMaxRecord }},
			{"all", func(int) bool { return true }},
		} {
			for _, v := range []struct {
				name string
				enc  ma2697Code
			}{{"stock", s.ma2697StockCodeBundleChunks}, {"lazy", s.codeBundleChunks}} {
				b.Run(fmt.Sprintf("%d/%s/%s", procs, lane.name, v.name), func(b *testing.B) {
					old := runtime.GOMAXPROCS(procs)
					defer runtime.GOMAXPROCS(old)
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						d, e := ma2697Bytes(v.enc, p, lane.want, true)
						if e != nil {
							b.Fatal(e)
						}
						ma2697Digest = d
					}
				})
			}
		}
	}
}
