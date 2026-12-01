package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// df19FlateExact is the compress/flate contract inflateExact replaces: exactly
// n bytes, then EOF, with the whole input consumed.
func df19FlateExact(src, dict []byte, n int) ([]byte, error) {
	br := bytes.NewReader(src)
	fr := flate.NewReaderDict(br, dict)
	out := make([]byte, n)
	if _, err := io.ReadFull(fr, out); err != nil {
		return nil, err
	}
	var probe [1]byte
	if k, err := fr.Read(probe[:]); k != 0 || err != io.EOF || br.Len() != 0 {
		return nil, errors.New("does not end at the declared length")
	}
	return out, nil
}

func df19Deflate(t testing.TB, data, dict []byte, level int) []byte {
	var b bytes.Buffer
	w, err := flate.NewWriterDict(&b, level, dict)
	if err != nil {
		t.Fatal(err)
	}
	w.Write(data)
	w.Close()
	return b.Bytes()
}

// df19InflateSamples are inputs across block kinds: stored (level 0),
// Huffman-only, fixed and dynamic codes, long and overlapping matches,
// dictionary references and multi-block streams.
func df19InflateSamples() [][]byte {
	r := rand.New(rand.NewPCG(19, 19))
	text := []byte("the quick brown fox jumps over the lazy dog; ")
	var out [][]byte
	out = append(out, nil, []byte{0}, []byte("a"), bytes.Repeat([]byte("a"), 1000), bytes.Repeat([]byte("ab"), 70000))
	for _, n := range []int{7, 300, 4096, 65536, 200000} {
		rnd := make([]byte, n)
		for i := range rnd {
			rnd[i] = byte(r.IntN(256))
		}
		out = append(out, rnd)
		var tx []byte
		for len(tx) < n {
			if r.IntN(4) == 0 {
				tx = append(tx, byte(r.IntN(256)))
			} else {
				tx = append(tx, text[r.IntN(len(text)):]...)
			}
		}
		out = append(out, tx[:n])
		low := make([]byte, n) // skewed alphabet: long codes and second-level tables
		for i := range low {
			low[i] = byte(min(255, int(r.ExpFloat64()*3)))
		}
		out = append(out, low)
	}
	return out
}

func TestDF19InflateMatchesFlate(t *testing.T) {
	dict := bytes.Repeat([]byte("dictionary context for preset records. "), 900)[:32<<10]
	for i, data := range df19InflateSamples() {
		for _, level := range []int{flate.NoCompression, flate.HuffmanOnly, flate.BestSpeed, 6, flate.BestCompression} {
			for _, d := range [][]byte{nil, dict, dict[:100]} {
				src := df19Deflate(t, data, d, level)
				got := make([]byte, len(data))
				if err := inflateExact(got, src, d); err != nil || !bytes.Equal(got, data) {
					t.Fatalf("sample %d level %d dict %d: err=%v equal=%v", i, level, len(d), err, bytes.Equal(got, data))
				}
				b, err := inflateBounded(src, d, len(data))
				if err != nil || !bytes.Equal(b, data) {
					t.Fatalf("bounded sample %d level %d: %v", i, level, err)
				}
				if len(data) > 0 {
					if _, err := inflateBounded(src, d, len(data)-1); err == nil {
						t.Fatalf("bounded sample %d accepted a short limit", i)
					}
					if inflateExact(make([]byte, len(data)-1), src, d) == nil || inflateExact(make([]byte, len(data)+1), src, d) == nil {
						t.Fatalf("sample %d: wrong length accepted", i)
					}
				}
				if inflateExact(got, append(bytes.Clone(src), 0), d) == nil {
					t.Fatalf("sample %d: trailing byte accepted", i)
				}
				if len(src) > 1 && inflateExact(got, src[:len(src)-1], d) == nil {
					t.Fatalf("sample %d: truncated stream accepted", i)
				}
			}
		}
	}
}

// TestDF19InflateCorruptAgrees flips and truncates real streams and requires
// the same accept/reject decision and output as compress/flate.
func TestDF19InflateCorruptAgrees(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 19))
	dict := []byte("preset dictionary bytes")
	for i, data := range df19InflateSamples() {
		for _, d := range [][]byte{nil, dict} {
			src := df19Deflate(t, data, d, 6)
			for range 200 {
				bad := bytes.Clone(src)
				switch r.IntN(3) {
				case 0:
					if len(bad) > 0 {
						bad[r.IntN(len(bad))] ^= 1 << r.IntN(8)
					}
				case 1:
					bad = bad[:r.IntN(len(bad)+1)]
				default:
					if len(bad) > 0 {
						bad[r.IntN(len(bad))] = byte(r.IntN(256))
					}
				}
				df19InflateAgree(t, i, bad, d, len(data))
			}
		}
	}
}

func df19InflateAgree(t *testing.T, sample int, src, dict []byte, n int) {
	want, werr := df19FlateExact(src, dict, n)
	got := make([]byte, n)
	gerr := inflateExact(got, src, dict)
	if (werr == nil) != (gerr == nil) || werr == nil && !bytes.Equal(got, want) {
		t.Fatalf("sample %d: flate err=%v, inflateExact err=%v (src %x)", sample, werr, gerr, src[:min(len(src), 32)])
	}
}

func FuzzDF19Inflate(f *testing.F) {
	for _, data := range df19InflateSamples()[:8] {
		f.Add(df19Deflate(f, data, nil, 6), uint16(len(data)), false)
		f.Add(df19Deflate(f, data, nil, flate.HuffmanOnly), uint16(len(data)), false)
		f.Add(df19Deflate(f, data, []byte("dict"), 1), uint16(len(data)), true)
	}
	f.Fuzz(func(t *testing.T, src []byte, n uint16, useDict bool) {
		var dict []byte
		if useDict {
			dict = []byte("dict")
		}
		df19InflateAgree(t, 0, src, dict, int(n))
	})
}

func BenchmarkDF19Inflate(b *testing.B) {
	data := df19InflateSamples()
	var src [][]byte
	var total int
	for _, d := range data {
		src = append(src, df19Deflate(b, d, nil, 6))
		total += len(d)
	}
	b.Run("flate", func(b *testing.B) {
		b.SetBytes(int64(total))
		for b.Loop() {
			for i, s := range src {
				if _, err := df19FlateExact(s, nil, len(data[i])); err != nil {
					b.Fatal(err)
				}
			}
		}
	})
	b.Run("exact", func(b *testing.B) {
		b.SetBytes(int64(total))
		bufs := make([][]byte, len(data))
		for i := range bufs {
			bufs[i] = make([]byte, len(data[i]))
		}
		for b.Loop() {
			for i, s := range src {
				if err := inflateExact(bufs[i], s, nil); err != nil {
					b.Fatal(err)
				}
			}
		}
	})
}

// TestDF19InflateStoreRecords decodes every DEFLATE record (codecs 1 and 2,
// without pack dictionaries) of the packs under ZEROS3_DF19_PACKS with
// compress/flate and inflateExact, checks both against the record digest
// and reports the decode throughput of each. A research measurement.
func TestDF19InflateStoreRecords(t *testing.T) {
	root := os.Getenv("ZEROS3_DF19_PACKS")
	if root == "" {
		t.Skip("set ZEROS3_DF19_PACKS to a store directory")
	}
	type rec struct {
		stored  []byte
		logical int
		sum     [32]byte
	}
	var recs []rec
	var logical int64
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".pack" {
			return err
		}
		raw, err := os.ReadFile(path)
		mustOK(t, err)
		_, err = scanPackLayout(bytes.NewReader(raw), int64(len(raw)), nil, nil, func(_ uint64, e *packEntry) error {
			if e.codec == packCodecDeflate {
				recs = append(recs, rec{raw[e.off : e.off+uint64(e.stored)], int(e.logical), e.sha})
				logical += int64(e.logical)
			}
			return nil
		})
		mustOK(t, err)
		return nil
	})
	if len(recs) == 0 {
		t.Skip("no DEFLATE records")
	}
	out := make([]byte, 1<<20)
	measure := func(decode func(r rec, dst []byte) error) float64 {
		best := math.Inf(1)
		for range 3 {
			start := time.Now()
			for _, r := range recs {
				dst := out[:r.logical]
				mustOK(t, decode(r, dst))
				if sha256.Sum256(dst) != r.sum {
					t.Fatal("record digest differs")
				}
			}
			best = min(best, time.Since(start).Seconds())
		}
		return float64(logical) / best / 1e6
	}
	// The replaced path: one pooled compress/flate reader reset per record.
	var br bytes.Reader
	fr := flate.NewReader(&br)
	old := measure(func(r rec, dst []byte) error {
		br.Reset(r.stored)
		mustOK(t, fr.(flate.Resetter).Reset(&br, nil))
		if _, err := io.ReadFull(fr, dst); err != nil {
			return err
		}
		var probe [1]byte
		if k, err := fr.Read(probe[:]); k != 0 || err != io.EOF || br.Len() != 0 {
			return errors.New("does not end at the declared length")
		}
		return nil
	})
	cur := measure(func(r rec, dst []byte) error { return inflateExact(dst, r.stored, nil) })
	t.Logf("DF19_INFLATE_RECORDS {\"records\":%d,\"logical\":%d,\"flate_mb_s\":%.1f,\"exact_mb_s\":%.1f}", len(recs), logical, old, cur)
}

// TestDF19YieldExactConcurrent reads DEFLATE-packed objects whole and by
// ranges from many goroutines while every pack run yields after each record
// (and never stops yielding), and requires exact bytes throughout.
func TestDF19YieldExactConcurrent(t *testing.T) {
	defer func(b int, w time.Duration) { readYieldBytes, readYieldMaxWait = b, w }(readYieldBytes, readYieldMaxWait)
	readYieldBytes, readYieldMaxWait = 1, time.Hour
	l := newAuthLab(t)
	r := rand.New(rand.NewPCG(19, 1))
	for i := range 6 {
		var data []byte
		for len(data) < 1<<20+i*77777 {
			data = append(data, fmt.Sprintf("record %d of object %d: %x\n", len(data), i, r.Uint64()%4096)...)
		}
		l.put(fmt.Sprintf("o/%d", i), data)
	}
	l.offline(func() {
		_, err := repackStore(l.dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})
		mustOK(t, err)
	})
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			rr := rand.New(rand.NewPCG(uint64(g), 2))
			for range 20 {
				key := fmt.Sprintf("o/%d", rr.IntN(6))
				want := l.want[key]
				lo := int64(rr.IntN(len(want)))
				hi := min(int64(len(want))-1, lo+int64(rr.IntN(600<<10)))
				if rr.IntN(3) == 0 {
					lo, hi = 0, int64(len(want))-1
				}
				if got := l.read(key, byteRange{lo, hi}); !bytes.Equal(got, want[lo:hi+1]) {
					t.Errorf("%s [%d,%d] differs", key, lo, hi)
					return
				}
			}
		})
	}
	wg.Wait()
}
