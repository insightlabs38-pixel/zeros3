package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func fixture144(t *testing.T, s *Store, first, n, width int, shape string) ([][32]byte, [][]byte) {
	var comp *packCompressor
	if shape == "deflate" {
		comp = &packCompressor{}
	}
	if shape == "blocked" {
		comp = &packCompressor{blockLog: 12}
	}
	b, e := s.newPackBuilder(tierWarm, comp, n)
	mustOK(t, e)
	defer b.Abort()
	keys := make([][32]byte, n)
	data := make([][]byte, n)
	for i := range keys {
		unit := []byte("local pack verification stores uncompressed and compressed records together.\n")
		d := bytes.Repeat(unit, (width+len(unit)-1)/len(unit))
		if cap(d) < width {
			t.Fatal("fixture length", width, len(d))
		}
		d = d[:width]
		binary.LittleEndian.PutUint64(d, uint64(first+i))
		data[i] = d
		keys[i] = sha256.Sum256(d)
		b.Add(keys[i], d)
	}
	p, entries, e := b.Finish()
	mustOK(t, e)
	_, e = s.publishPack(tierWarm, p, entries)
	mustOK(t, e)
	want := byte(packCodecRaw)
	if shape == "deflate" {
		want = packCodecDeflate
	}
	if shape == "blocked" {
		want = packCodecBlocked
	}
	for _, v := range entries {
		if v.codec != want {
			t.Fatal("wrong fixture codec", shape, v.codec, want)
		}
	}
	return keys, data
}
func TestMA144ProofGrid(t *testing.T) {
	for _, cell := range []struct {
		shape    string
		width, n int
	}{
		{"raw", 4096, 384}, {"raw", 65536, 192}, {"deflate", 4096, 384}, {"deflate", 65536, 192},
		{"blocked", 65536, 192}, {"raw", 256 << 10, 24}, {"blocked", 256 << 10, 24},
	} {
		t.Run(fmt.Sprintf("%s-%d", cell.shape, cell.width), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			var keys [][32]byte
			for i := 0; i < 4; i++ {
				k, _ := fixture144(t, s, 100000*i, cell.n/4, cell.width, cell.shape)
				keys = append(keys, k...)
			}
			freq := make([]error, len(keys))
			for _, workers := range []int{1, 2} {
				for repeat := 0; repeat < 6; repeat++ {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					parallelForState(len(keys), workers, 32, func() *packHandles { return &packHandles{} }, (*packHandles).close,
						func(h *packHandles, i int) { freq[i] = s.copyAtTierH(keys[i], tierWarm, nil, h) })
					usec := time.Since(t0).Microseconds()
					runtime.ReadMemStats(&b)
					for _, err := range freq {
						mustOK(t, err)
					}
					fmt.Printf("MA144\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", cell.shape, cell.width, workers, repeat, len(keys), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, usec)
				}
			}
		})
	}
}
func TestMA144ProofParity(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	for j, codec := range []string{"raw", "deflate", "blocked"} {
		keys, truth := fixture144(t, s, 1+j*1000, 4, 64<<10, codec)
		h := &packHandles{}
		defer h.close()
		saved, e := s.casReadH(keys[0], nil, h)
		mustOK(t, e)
		for i, k := range keys {
			mustOK(t, s.copyAtTierH(k, tierWarm, nil, h))
			d, e := s.casReadH(k, nil, h)
			mustOK(t, e)
			if !bytes.Equal(d, truth[i]) {
				t.Fatal("read contents")
			}
		}
		if !bytes.Equal(saved, truth[0]) {
			t.Fatal("proof mutated a caller-held record")
		}
		h.close()
		flipPackedByte(t, s, keys[1]) // ordinary media corruption in a fresh fixture
		a, b := s.copyAtTier(keys[1], tierWarm, nil), s.copyAtTierH(keys[1], tierWarm, nil, h)
		if a == nil || b == nil || a.Error() != b.Error() {
			t.Fatal("proof differs from incumbent on corruption", a, b)
		}
		mustOK(t, s.copyAtTierH(keys[0], tierWarm, nil, h))
	}
}
