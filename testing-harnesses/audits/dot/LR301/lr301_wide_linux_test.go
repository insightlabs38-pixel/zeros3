package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

type lr301Kind struct {
	w, window int
	gated     bool
}

func lr301Wide(b []byte, k lr301Kind) uint32 {
	switch k.w {
	case 1:
		return uint32(b[0])
	case 2:
		return uint32(binary.BigEndian.Uint16(b))
	default:
		return binary.BigEndian.Uint32(b)
	}
}

// First region consists of window candidate start offsets; a cut points to
// the first byte of the qualifying word. Later bytes are never part of a
// chunk already returned. Every overlapping start is covered.
func lr301Cut(b []byte, k lr301Kind) int {
	n := min(len(b), cdcMaxChunkSize)
	last := n - k.w
	if last < k.window {
		return n
	}
	var maxV uint32
	for i := range k.window {
		maxV = max(maxV, lr301Wide(b[i:], k))
	}
	high := byte(maxV >> ((k.w - 1) * 8))
	for i := k.window; i <= last; i++ {
		if k.gated && b[i] < high {
			continue
		}
		if lr301Wide(b[i:], k) >= maxV {
			return i
		}
	}
	return n
}
func lr301Ends(b []byte, k lr301Kind) []int {
	var out []int
	if k.w == 0 {
		c := newCDCChunker(bytes.NewReader(b))
		defer c.release()
		total := 0
		for {
			p, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				panic(e)
			}
			total += len(p)
			out = append(out, total)
		}
		return out
	}
	for p := 0; p < len(b); {
		n := lr301Cut(b[p:], k)
		if n < 1 || p+n > len(b) {
			panic("invalid coverage")
		}
		p += n
		out = append(out, p)
	}
	return out
}
func lr301Body(t *testing.T, root, f, v string) []byte {
	p, e := os.Open(filepath.Join(root, f+"-"+v+".tar.gz"))
	mustOK(t, e)
	defer p.Close()
	g, e := gzip.NewReader(p)
	mustOK(t, e)
	defer g.Close()
	raw, e := io.ReadAll(io.LimitReader(g, 128<<20))
	mustOK(t, e)
	if len(raw) == 0 || len(raw) == 128<<20 {
		t.Fatal("native corpus bounds")
	}
	return raw
}
func TestLR301GateExact(t *testing.T) {
	for _, w := range []int{1, 2, 4} {
		for _, n := range []int{1, 2, 3, 4, 63, 32767, 32768, 32769, 65536, 131079, 262144, 262145} {
			for mode := range 3 {
				b := b4Body(631000+w+n+mode, n)
				if mode == 1 {
					for i := range b {
						b[i] = 0xff
					}
				}
				if mode == 2 {
					for i := range b {
						b[i] = byte(i % 5)
					}
				}
				a, c := lr301Kind{w, 32768, false}, lr301Kind{w, 32768, true}
				if !slices.Equal(lr301Ends(b, a), lr301Ends(b, c)) {
					t.Fatalf("gate changed an actual boundary w=%d n=%d mode=%d", w, n, mode)
				}
			}
		}
	}
}
func TestLR301WideArchiveResearch(t *testing.T) {
	root := os.Getenv("LR301_CORPUS")
	if root == "" {
		t.Skip("pinned release archives required")
	}
	discovery := [][]byte{lr301Body(t, root, "curl", "8.20.0"), lr301Body(t, root, "curl", "8.21.0")}
	goal := 0
	for _, b := range discovery {
		goal += len(lr301Ends(b, lr301Kind{}))
	}
	kinds := []lr301Kind{{}}
	for _, w := range []int{1, 2, 4} {
		best, cur := int(^uint(0)>>1), 0
		for _, k := range []int{24, 32, 40, 48, 56, 64} {
			counts := 0
			for _, b := range discovery {
				counts += len(lr301Ends(b, lr301Kind{w, k << 10, true}))
			}
			diff := max(counts-goal, goal-counts)
			if diff < best {
				best, cur = diff, k<<10
			}
		}
		kinds = append(kinds, lr301Kind{w, cur, true})
		t.Logf("LR301 frozen w=%d window=%d canonicalDiscoveryChunks=%d absoluteDifference=%d", w, cur, goal, best)
	}
	// Actual held-out release streams; sizes and decisions never tune windows.
	for _, f := range []struct {
		name     string
		versions []string
	}{
		{"curl", []string{"8.22.0", "8.23.0"}},
		{"nginx", []string{"1.26.0", "1.26.1", "1.26.2", "1.26.3"}},
		{"jq", []string{"1.7.1", "1.8.0", "1.8.1", "1.8.2"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			bodies := make([][]byte, 0, len(f.versions))
			for _, v := range f.versions {
				bodies = append(bodies, lr301Body(t, root, f.name, v))
			}
			for _, k := range kinds {
				occurrences, nb, kept, packs := 0, 0, 0, 0
				active := packFixedBytes
				unique := map[[32]byte]bool{}
				var startTicks []int64
				for cycle := range 3 {
					runtime.GC()
					start := ma483CPU(t)
					for _, b := range bodies {
						_ = lr301Ends(b, k)
					}
					startTicks = append(startTicks, int64(ma483CPU(t)-start))
					if cycle != 0 {
						continue
					}
					for _, b := range bodies {
						regular := lr301Ends(b, k)
						if k.w > 0 {
							ref := k
							ref.gated = false
							if !slices.Equal(regular, lr301Ends(b, ref)) {
								t.Fatal("wide gate changed actual archive boundary")
							}
						}
						if len(regular) == 0 || regular[len(regular)-1] != len(b) {
							t.Fatal("did not account whole archive")
						}
						p := 0
						nb += len(b)
						for _, end := range regular {
							if end <= p || end-p > cdcMaxChunkSize {
								t.Fatal("wrong chunk window")
							}
							occurrences++
							d := sha256.Sum256(b[p:end])
							if !unique[d] {
								unique[d] = true
								kept += end - p
								charge := end - p + packRecordBytes
								if active+charge > 512<<10 {
									packs++
									active = packFixedBytes
								}
								active += charge
							}
							p = end
						}
					}
				}
				if active > packFixedBytes {
					packs++
				}
				slices.Sort(startTicks)
				t.Logf("LR301 family=%s width=%d window=%d logical=%d chunks=%d unique=%d uniquePayload=%d paid=%d packs=%d medianScanCPU=%d", f.name, k.w, k.window, nb, occurrences, len(unique), kept, kept+len(unique)*packRecordBytes+packs*packFixedBytes, packs, startTicks[1])
			}
		})
	}
}
