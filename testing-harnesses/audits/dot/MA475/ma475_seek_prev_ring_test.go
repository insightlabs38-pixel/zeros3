package main

import (
	"bytes"
	"fmt"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
)

func TestMA475RingParity(t *testing.T) {
	for _, span := range []int64{4095, 4096, 4097, 65535, 65536, 65537, 131073, 262145} {
		t.Run(fmt.Sprint(span), func(t *testing.T) {
			const window = 1 << 20
			p := make([]byte, span)
			r := rand.New(rand.NewSource(span))
			r.Read(p)
			for j := 96; j+32 < len(p); j += 53 {
				i := r.Intn(j - 32)
				copy(p[j:j+32], p[i:i+32])
			}
			for _, base := range []int64{0, 1<<32 - span/2} {
				wide, small := repZSnewMatchModel(window), repZSnewMatchModelSpan(window, span)
				if len(small.prev) <= 0 || (os.Getenv("MA475_CANDIDATE") == "1") != (len(small.prev) == 1<<bits.Len64(uint64(span-1))) {
					t.Fatalf("unexpected reservation %d", len(small.prev))
				}
				last := base
				for q := base + 21; q < base+span-4; q += int64(1 + r.Intn(160)) {
					// Move the visible history base forward and preserve context up to max 128KiB.
					lo := max(base, q-(128<<10), last-span/3) // never backward
					if lo > q {
						t.Fatal("invalid test view")
					}
					last = lo
					v := repZSblockView{buf: p[lo-base:], base: lo, start: q, end: base + span}
					walk := func(m *repZSmatchModel) []int64 {
						m.advance(&v, q)
						var got []int64
						m.walk(&v, q, func(x int64) bool { got = append(got, x); return false })
						return got
					}
					if !slices.Equal(walk(wide), walk(small)) {
						t.Fatalf("rank order changed at %d", q)
					}
				}
			}
		})
	}
}

func TestMA475Native(t *testing.T) {
	for _, family := range []string{"lua", "zlib", "nginx", "curl"} {
		for _, level := range []int{3, 9} {
			name := fmt.Sprintf("%s-%d.zst", family, level)
			t.Run(name, func(t *testing.T) {
				data, e := os.ReadFile(filepath.Join(os.Getenv("MA455_INPUT"), name))
				mustOK(t, e)
				l := newAuthLab(t)
				l.put(name, data)
				root, _ := reachRoot(t, l, name)
				z, ok := seekOf(t, l.s, root).(*zsSeek)
				if !ok {
					t.Fatal("no native Zstd seeker")
				}
				samples, checks := 0, 0
				oldBytes, trialBytes := int64(0), int64(0)
				for i, sg := range z.segs {
					if sg.block < 0 {
						continue
					}
					f, h := &z.s.Frames[sg.frame], z.hdrs[sg.frame]
					if !f.Blocks[sg.block].Model || h.window > repZSmodelMaxWindow {
						continue
					}
					off := sg.off + 1
					n := min(int64(len(data))-off, 4096)
					last := sort.Search(len(z.segs), func(j int) bool { return z.segs[j].off >= off+n })
					lo := z.windowStart(f, h, sg, i, last, z.segs[z.first[sg.frame]].plain)
					end := sg.plain
					for j := i; j < last && z.segs[j].frame == sg.frame; j++ {
						x := z.segs[j]
						if x.block >= 0 {
							end = x.plain + int64(f.Blocks[x.block].DecLen)
						}
					}
					span := end - lo
					if span <= 0 || span >= h.window {
						continue
					}
					before, after := 1<<bits.Len64(uint64(span+2*repZSmaxBlock-1)), 1<<bits.Len64(uint64(span-1))
					samples++
					oldBytes += int64(4 * before)
					trialBytes += int64(4 * after)
					if before == after || checks >= 8 {
						continue
					}
					p, e := seekRead(t, l.s, root, off, n)
					if e != nil || !bytes.Equal(p, data[off:off+n]) {
						t.Fatalf("native range mismatch %d: %v", off, e)
					}
					checks++
				}
				if checks == 0 {
					t.Fatal("no bounded native reads hit smaller history geometry")
				}
				t.Logf("MA475 starts=%d exact=%d ring_base_B=%d ring_span_B=%d", samples, checks, oldBytes, trialBytes)
			})
		}
	}
}
