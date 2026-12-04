//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
)

func ma7DictReference(recs [][]byte) []byte {
	var out []byte
	for _, r := range recs {
		if len(r) <= 512 {
			out = append(out, r...)
			continue
		}
		for j := range 4 {
			off := (2*j+1)*len(r)/8 - 64
			out = append(out, r[off:off+128]...)
		}
	}
	if len(out) < 1024 {
		return nil
	}
	if len(out) > 32768 {
		out = out[len(out)-32768:]
	}
	return out
}

func ma7Source(tb testing.TB) []byte {
	tb.Helper()
	data, err := os.ReadFile("zeros3.go")
	if err != nil {
		tb.Fatal(err)
	}
	return data[:1<<20]
}

func TestMA7DictionaryExact(t *testing.T) {
	src := ma7Source(t)
	for n := 0; n < 240; n++ {
		recs := make([][]byte, n)
		for i := range recs {
			off := i * 3019
			length := (i*731 + n*13) % 3000
			recs[i] = src[off : off+length]
		}
		got, want := trainPackDict(recs), ma7DictReference(recs)
		if !bytes.Equal(got, want) || (got == nil) != (want == nil) {
			t.Fatalf("dictionary differs, %d records", n)
		}
	}
}

func BenchmarkMA7Dict(b *testing.B) {
	src := ma7Source(b)
	for _, n := range []int{8, 64, 256} {
		recs := make([][]byte, n)
		for i := range recs {
			off := i * 3019
			recs[i] = src[off : off+2200]
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			want := ma7DictReference(recs)
			if !bytes.Equal(trainPackDict(recs), want) {
				b.Fatal("dictionary differs")
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if len(trainPackDict(recs)) != len(want) {
					b.Fatal("dictionary length")
				}
			}
		})
	}
}

func TestMA7JoinedReadback(t *testing.T) {
	useProductionLayout(t)
	s, _ := p1cOpen(t)
	payload := make(map[string][]byte)
	for i := range 64 {
		id := fmt.Sprintf("object-%d", i)
		payload[id] = bytes.Repeat([]byte{byte(i)}, 5347)
		if _, err := s.PutObject("b", id, payload[id], "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
	}
	p1cCheck(t, s, payload)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkMA7Commit(b *testing.B) {
	for _, width := range []int{1, 24} {
		for _, fresh := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/fresh-%t", width, fresh), func(b *testing.B) {
				s, err := OpenStore(b.TempDir())
				if err != nil {
					b.Fatal(err)
				}
				defer s.Close()
				if !s.segmentsEnabled() {
					b.Fatal("segment path unavailable")
				}
				warm := make([]segRecord, width)
				for i := range warm {
					data := make([]byte, 140)
					binary.LittleEndian.PutUint64(data, uint64(i))
					warm[i] = segRecord{sum: sha256.Sum256(data), data: data}
				}
				if err := s.segs.commit(warm); err != nil {
					b.Fatal(err)
				}
				baseline := s.segs.nBatches.Load()
				var uid atomic.Uint64
				b.ReportAllocs()
				b.ResetTimer()
				b.RunParallel(func(pb *testing.PB) {
					var data [24][140]byte
					var slots [24]segRecord
					for pb.Next() {
						recs := warm
						if fresh {
							id := uid.Add(1)
							for j := range width {
								binary.LittleEndian.PutUint64(data[j][:], id*64+uint64(j)+10000)
								slots[j] = segRecord{sum: sha256.Sum256(data[j][:]), data: data[j][:]}
							}
							recs = slots[:width]
						}
						if err := s.segs.commit(recs); err != nil {
							b.Error(err)
							return
						}
					}
				})
				b.StopTimer()
				b.ReportMetric(float64(s.segs.nBatches.Load()-baseline)/float64(b.N), "batches/op")
			})
		}
	}
}
