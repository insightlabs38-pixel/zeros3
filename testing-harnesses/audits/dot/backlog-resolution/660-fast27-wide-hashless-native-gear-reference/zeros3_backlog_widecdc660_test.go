package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type wide660 struct {
	width, look int
	low         bool
}

func cpu660() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func value660(b []byte, w int) uint64 {
	switch w {
	case 1:
		return uint64(b[0])
	case 2:
		return uint64(binary.BigEndian.Uint16(b))
	case 4:
		return uint64(binary.BigEndian.Uint32(b))
	default:
		return binary.BigEndian.Uint64(b)
	}
}
func cut660(b []byte, p wide660, gate bool) int {
	if p.width == 0 {
		return findCDCBoundary(b)
	}
	end := min(len(b), cdcMaxChunkSize)
	if end <= cdcMinChunkSize {
		return end
	}
	w := p.width
	best, bestAt := value660(b, w), 0
	// Every overlapping starting byte is considered. Gate uses only a necessary
	// most-significant-byte relation, then compares the full unsigned word.
	for i := 1; i+w <= end; i++ {
		first := byte(best >> uint(8*(w-1)))
		if !gate || (p.low && b[i] <= first) || (!p.low && b[i] >= first) {
			v := value660(b[i:], w)
			if (p.low && v < best) || (!p.low && v > best) {
				best, bestAt = v, i
			}
		}
		if i+w >= cdcMinChunkSize && i-bestAt >= p.look {
			return i + w
		}
	}
	return end
}
func boundaries660(b []byte, p wide660) []int { return boundariesMode660(b, p, true) }
func boundariesMode660(b []byte, p wide660, gate bool) []int {
	var ends []int
	for off := 0; off < len(b); {
		n := cut660(b[off:], p, gate)
		if n <= 0 || n > len(b)-off {
			panic("healthy cut length")
		}
		off += n
		ends = append(ends, off)
	}
	return ends
}
func load660(t *testing.T, path string, z bool) []byte {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(path, e)
	}
	if z {
		g, e := gzip.NewReader(bytes.NewReader(b))
		if e != nil {
			t.Fatal(e)
		}
		b, e = io.ReadAll(g)
		g.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Logf("source path=%s bytes=%d sha=%x", filepath.Base(path), len(b), sha256.Sum256(b))
	return b
}
func TestBacklogWideCDC660(t *testing.T) {
	r := os.Getenv("ZEROS3_BACKLOG_660_ROOT")
	ts := os.Getenv("ZEROS3_BACKLOG_660_TS")
	sq := os.Getenv("ZEROS3_BACKLOG_660_SQL")
	goA := load660(t, filepath.Join(r, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"), false)
	goB := load660(t, filepath.Join(r, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"), false)
	goC := load660(t, filepath.Join(r, "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"), false)
	elfA := load660(t, filepath.Join(r, "elf116-corpus/rg-14.1.1.elf"), false)
	elfB := load660(t, filepath.Join(r, "elf116-corpus/rg-15.0.0.elf"), false)
	elfC := load660(t, filepath.Join(r, "elf116-corpus/rg-15.1.0.elf"), false)
	tsA, tsB := load660(t, filepath.Join(ts, "4.3.2.tgz"), true), load660(t, filepath.Join(ts, "4.3.3.tgz"), true)
	sqlA, sqlB := load660(t, filepath.Join(sq, "p4096-0.sqlite"), false), load660(t, filepath.Join(sq, "p4096-1.sqlite"), false)
	shifted := append([]byte("explicit source-derived insert"), sqlA...)
	shifted = append(shifted[:len(shifted)/2:len(shifted)/2], append([]byte("middle insertion"), shifted[len(shifted)/2:]...)...)
	// Freeze all lookaheads using mean chunk size only, not dedup performance.
	target := float64(len(goA)+len(elfA)) / float64(len(boundaries660(goA, wide660{}))+len(boundaries660(elfA, wide660{})))
	params := []wide660{{}}
	for _, low := range []bool{false, true} {
		for _, w := range []int{1, 2, 4, 8} {
			best := math.Inf(1)
			var chosen wide660
			for _, k := range []int{16, 24, 32, 40, 48, 64, 80, 96} {
				p := wide660{w, k << 10, low}
				mean := float64(len(goA)+len(elfA)) / float64(len(boundaries660(goA, p))+len(boundaries660(elfA, p)))
				if err := math.Abs(mean - target); err < best {
					best, chosen = err, p
				}
			}
			t.Logf("calibration width=%d low=%t look=%d target_mean=%.1f error=%.1f", w, low, chosen.look, target, best)
			params = append(params, chosen)
		}
	}
	for _, f := range []struct {
		name string
		data [][]byte
	}{{"go-heldout", [][]byte{goB, goC}}, {"elf-heldout", [][]byte{elfB, elfC}}, {"typescript-heldout", [][]byte{tsA, tsB}}, {"sqlite-heldout", [][]byte{sqlA, sqlB}}, {"explicit-shift-control", [][]byte{sqlA, shifted}}} {
		t.Run(f.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i, b := range f.data {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				ent, m, e := s.headServed("b", fmt.Sprintf("v/%d", i))
				if e != nil || ent.size != int64(len(b)) {
					t.Fatal("native original", e)
				}
				v, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(v, b) {
					t.Fatal("native exact original", e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
			s.Close()
			for _, p := range params {
				var total, unique, chunks, forced int64
				var ct time.Duration
				entries := map[[32]byte][]byte{}
				for _, data := range f.data {
					runtime.GC()
					begin := cpu660()
					ends := boundaries660(data, p)
					ct += cpu660() - begin
					if p.width == 0 {
						ch := newCDCChunker(bytes.NewReader(data))
						var streamed []int
						off := 0
						for {
							v, e := ch.nextView()
							if e == io.EOF {
								break
							}
							if e != nil {
								ch.release()
								t.Fatal(e)
							}
							if !bytes.Equal(v, data[off:off+len(v)]) {
								ch.release()
								t.Fatal("native streamed exact bytes")
							}
							off += len(v)
							streamed = append(streamed, off)
						}
						ch.release()
						if !slices.Equal(streamed, ends) {
							t.Fatal("native streaming boundaries")
						}
					} else if !slices.Equal(ends, boundariesMode660(data, p, false)) {
						t.Fatal("exact gated vs all overlapping scalar word decisions")
					}

					total += int64(len(data))
					chunks += int64(len(ends))
					off := 0
					rebuilt := sha256.New()
					for _, end := range ends {
						chunk := data[off:end]
						if end-off == cdcMaxChunkSize {
							forced++
						}
						h := sha256.Sum256(chunk)
						if old, ok := entries[h]; ok {
							if !bytes.Equal(old, chunk) {
								t.Fatal("exact shared bytes")
							}
						} else {
							entries[h] = chunk
							unique += int64(len(chunk))
						}
						rebuilt.Write(entries[h])
						off = end
					}
					if off != len(data) || [32]byte(rebuilt.Sum(nil)) != sha256.Sum256(data) {
						t.Fatal("exact reconstructed source")
					}
				}
				t.Logf("wide_cdc family=%s width=%d low=%t look=%d logical=%d unique=%d chunks=%d forced=%d mean=%.1f der=%.5f boundary_cpu=%s", f.name, p.width, p.low, p.look, total, unique, chunks, forced, float64(total)/float64(chunks), float64(total)/float64(unique), ct)
			}
		})
	}
}
