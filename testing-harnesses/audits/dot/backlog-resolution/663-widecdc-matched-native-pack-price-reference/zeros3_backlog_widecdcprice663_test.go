package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type p663 struct {
	kind                string
	target, width, look int
	low                 bool
}

func val663(b []byte, w int) uint64 {
	if w == 4 {
		return uint64(binary.BigEndian.Uint32(b))
	}
	return binary.BigEndian.Uint64(b)
}
func cut663(b []byte, p p663) int {
	if p.kind == "fixed" {
		return min(len(b), p.target)
	}
	mn, mx := p.target/4, p.target*4
	end := min(len(b), mx)
	if end < mn {
		return end
	}
	if p.kind == "gear" {
		if p.target == cdcTargetChunkSize {
			return findCDCBoundary(b)
		}
		sz := bits.TrailingZeros(uint(p.target))
		look := sz
		var h uint64
		i := mn - look
		for ; i < mn-1; i++ {
			h = h<<1 + gearTable[b[i]]
		}
		at := min(end, p.target-1)
		j, h := cdcScan(b[i:at], h, (uint64(1)<<sz)-1)
		if j >= 0 {
			return i + j + 1
		}
		j, _ = cdcScan(b[at:end], h, (uint64(1)<<(sz-1))-1)
		if j >= 0 {
			return at + j + 1
		}
		return end
	}
	w := p.width
	best, bestAt := val663(b, w), 0
	for i := 1; i+w <= end; i++ {
		first := byte(best >> uint(8*(w-1)))
		if (p.low && b[i] <= first) || (!p.low && b[i] >= first) {
			v := val663(b[i:], w)
			if (p.low && v < best) || (!p.low && v > best) {
				best, bestAt = v, i
			}
		}
		if i+w >= mn && i-bestAt >= p.look {
			return i + w
		}
	}
	return end
}
func ends663(b []byte, p p663) []int {
	var out []int
	for off := 0; off < len(b); {
		n := cut663(b[off:], p)
		if n <= 0 || n > len(b)-off {
			panic("healthy cut length")
		}
		off += n
		out = append(out, off)
	}
	return out
}
func cpu663() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogWideCDCPackPrice663(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_663_SQL")
	load := func(page, i int) []byte {
		b, e := os.ReadFile(filepath.Join(root, fmt.Sprintf("p%d-%d.sqlite", page, i)))
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("source page=%d generation=%d bytes=%d sha=%x", page, i, len(b), sha256.Sum256(b))
		return b
	}
	dev := load(4096, 0)
	var params []p663
	for _, target := range []int{32 << 10, 64 << 10} {
		gear := p663{kind: "gear", target: target}
		params = append(params, gear)
		desired := float64(len(dev)) / float64(len(ends663(dev, gear)))
		fixed := max(4096, int(math.Round(desired/4096))*4096)
		params = append(params, p663{kind: "fixed", target: fixed})
		for _, low := range []bool{false, true} {
			for _, width := range []int{4, 8} {
				var choice p663
				best := math.Inf(1)
				for j := 2; j <= 24; j++ {
					p := p663{kind: "wide", target: target, width: width, look: target * j / 8, low: low}
					mean := float64(len(dev)) / float64(len(ends663(dev, p)))
					if e := math.Abs(mean - desired); e < best {
						best, choice = e, p
					}
				}
				params = append(params, choice)
				t.Logf("calibration target=%d width=%d low=%t look=%d gear_mean=%.1f error=%.1f", target, width, low, choice.look, desired, best)
			}
		}
	}
	a, b, c := load(4096, 1), load(4096, 2), load(4096, 3)
	d, e, f, g := load(16384, 0), load(16384, 1), load(16384, 2), load(16384, 3)
	shifted := append([]byte("controlled insert"), d...)
	for _, f := range []struct {
		name string
		data [][]byte
	}{
		{"heldout-4K", [][]byte{a, b, c}}, {"heldout-16K", [][]byte{d, e, f, g}}, {"explicit-shift", [][]byte{d, shifted}},
	} {
		t.Run(f.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i, body := range f.data {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				ent, m, e := s.headServed("b", fmt.Sprintf("v/%d", i))
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(got, body) {
					t.Fatal("native whole", e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
			for _, p := range params {
				var logical, unique, chunkCount int64
				var cpu time.Duration
				chunks := map[[32]byte][]byte{}
				var order [][32]byte
				var programs [][][32]byte
				for _, body := range f.data {
					start := cpu663()
					ends := ends663(body, p)
					cpu += cpu663() - start
					if p.kind == "gear" && p.target == cdcTargetChunkSize {
						off := 0
						var native []int
						for off < len(body) {
							off += findCDCBoundary(body[off:])
							native = append(native, off)
						}
						if !slices.Equal(ends, native) {
							t.Fatal("native exact frozen cuts")
						}
					}
					logical += int64(len(body))
					chunkCount += int64(len(ends))
					off := 0
					var ids [][32]byte
					for _, end := range ends {
						b := body[off:end]
						h := sha256.Sum256(b)
						ids = append(ids, h)
						if old, ok := chunks[h]; ok {
							if !bytes.Equal(old, b) {
								t.Fatal("exact dedup identity")
							}
						} else {
							unique += int64(len(b))
							chunks[h] = b
							order = append(order, h)
						}
						off = end
					}
					programs = append(programs, ids)
				}
				builder, e := s.newPackBuilder(tierHot, newCompressor(true), len(order))
				if e != nil {
					t.Fatal(e)
				}
				at := cpu663()
				for _, h := range order {
					builder.Add(h, chunks[h])
				}
				path, _, e := builder.Finish()
				enc := cpu663() - at
				if e != nil {
					t.Fatal(e)
				}
				actual := map[[32]byte][]byte{}
				info, entries, e := verifyPackFileWhile(path, func(entry packEntry, body, stored []byte) bool {
					if !bytes.Equal(body, chunks[entry.sha]) {
						return false
					}
					actual[entry.sha] = bytes.Clone(body)
					return true
				})
				if e != nil || len(entries) != len(order) || len(actual) != len(order) {
					t.Fatal("physical native complete pack proof", e, len(entries), len(actual))
				}
				for i, ids := range programs {
					h := sha256.New()
					for _, id := range ids {
						h.Write(actual[id])
					}
					if [32]byte(h.Sum(nil)) != sha256.Sum256(f.data[i]) {
						t.Fatal("exact source reconstruction from emitted verified native pack")
					}
				}
				st, e := os.Stat(path)
				if e != nil || st.Size() != info.size {
					t.Fatal(e)
				}
				alloc := st.Sys().(*syscall.Stat_t).Blocks * 512
				t.Logf("pack_price family=%s kind=%s target=%d width=%d low=%t look=%d logical=%d unique=%d chunks=%d mean=%.1f pack=%d allocated=%d boundary_cpu=%s encode_cpu=%s", f.name, p.kind, p.target, p.width, p.low, p.look, logical, unique, chunkCount, float64(logical)/float64(chunkCount), info.size, alloc, cpu, enc)
				if e = os.Remove(path); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
