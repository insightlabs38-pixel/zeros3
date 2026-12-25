package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type index750Layout struct {
	wo, ws, wl, wc, meta, row int
	crc, v2                   bool
	count                     int
	end                       uint64
}

func index750Encode(es []packEntry, end uint64, crc bool) (index750Layout, []byte, error) {
	if len(es) == 0 {
		return index750Layout{}, nil, fmt.Errorf("empty")
	}
	l := index750Layout{crc: crc, v2: es[0].v2, count: len(es), end: end}
	for _, e := range es {
		if e.v2 != l.v2 {
			return l, nil, fmt.Errorf("mixed v2")
		}
		l.wo = max(l.wo, bits.Len64(e.off))
		l.ws = max(l.ws, bits.Len32(e.stored))
		l.wl = max(l.wl, bits.Len32(e.logical))
		l.wc = max(l.wc, bits.Len8(e.codec))
	}
	total := l.wo + l.ws + l.wl + l.wc
	if total > 64 {
		return l, nil, fmt.Errorf("reference uses narrow 64-bit row, wider format retained as future work")
	}
	l.meta = (total + 7) / 8
	l.row = 32 + l.meta
	if crc {
		l.row += 4
	}
	b := make([]byte, len(es)*l.row)
	for j, e := range es {
		r := b[j*l.row : (j+1)*l.row]
		copy(r, e.sha[:])
		q := e.off | uint64(e.stored)<<l.wo | uint64(e.logical)<<(l.wo+l.ws) | uint64(e.codec)<<(l.wo+l.ws+l.wl)
		var m [8]byte
		binary.LittleEndian.PutUint64(m[:], q)
		copy(r[32:], m[:l.meta])
		if crc {
			binary.LittleEndian.PutUint32(r[l.row-4:], crc32.Checksum(r[:l.row-4], packCRC))
		}
	}
	return l, b, nil
}
func (l index750Layout) parse(b []byte) (packEntry, error) {
	var e packEntry
	if len(b) != l.row || l.row < 32 || l.meta < 1 || l.meta > 8 {
		return e, fmt.Errorf("row width")
	}
	if l.crc && binary.LittleEndian.Uint32(b[l.row-4:]) != crc32.Checksum(b[:l.row-4], packCRC) {
		return e, fmt.Errorf("row checksum")
	}
	var m [8]byte
	copy(m[:], b[32:32+l.meta])
	q := binary.LittleEndian.Uint64(m[:])
	get := func(w int) uint64 {
		if w == 0 {
			return 0
		}
		x := q & (^uint64(0) >> (64 - w))
		q >>= w
		return x
	}
	e.off = get(l.wo)
	e.stored = uint32(get(l.ws))
	e.logical = uint32(get(l.wl))
	e.codec = byte(get(l.wc))
	e.v2 = l.v2
	copy(e.sha[:], b[:32])
	if q != 0 || e.off > l.end || uint64(e.stored) > l.end-e.off || e.logical == 0 {
		return e, fmt.Errorf("row bounds")
	}
	if err := checkPackLengths(e.codec, e.stored, e.logical); err != nil {
		return e, err
	}
	return e, nil
}
func TestBacklogCompressedIndex752(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_752_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, fam := range []string{"A", "B"} {
		for _, small := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/small=%v", fam, small), func(t *testing.T) {
				rel := "src/new.go"
				if !small {
					rel = "bin/zeros3"
				}
				raw, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, rel))
				if e != nil {
					t.Fatal(e)
				}
				if small {
					raw = raw[:min(len(raw), 2<<20)]
				} else {
					raw = raw[:min(len(raw), 16<<20)]
				}
				all := map[[32]byte][]byte{}
				var batch []compactCandidate
				for off := 0; off < len(raw); {
					n := 128 + int(raw[off])
					if small && len(batch)%5 == 0 {
						n = 1024 + int(raw[off])*8
					}
					if !small {
						n = 16384 + int(raw[off])*128
					}
					n = min(n, len(raw)-off)
					b := raw[off : off+n]
					off += n
					h := sha256.Sum256(b)
					if all[h] == nil {
						all[h] = b
						batch = append(batch, compactCandidate{sum: h, size: int64(n)})
					}
				}
				p, _, e := s.stagePack(tierWarm, batch, func(h [32]byte) ([]byte, error) {
					if b := all[h]; b != nil {
						return b, nil
					}
					return nil, fmt.Errorf("missing")
				}, func(_ compactCandidate, e error) error { return e }, newPackCompressor())
				if e != nil {
					t.Fatal(e)
				}
				defer os.Remove(p)
				info, es, e := verifyPackFile(p)
				if e != nil || len(es) < len(batch) {
					t.Fatal(e, len(es), len(batch))
				}
				codecs := map[byte]int{}
				for _, row := range es {
					codecs[row.codec]++
				}
				t.Logf("family=%s small=%v exact native codec inventory=%v aux=%d", fam, small, codecs, len(es)-len(batch))
				verified := map[[32]byte]bool{}
				for _, row := range es {
					verified[row.sha] = true
				}
				for _, item := range batch {
					if !verified[item.sum] {
						t.Fatal("native pack candidate missing")
					}
				}
				idx := info.size - packFooterSize - int64(len(es))*packIndexEntrySize
				native, e := os.Open(p)
				if e != nil {
					t.Fatal(e)
				}
				defer native.Close()
				var layouts [2]index750Layout
				var files [2]*os.File
				for j, crc := range []bool{false, true} {
					l, b, e := index750Encode(es, uint64(idx), crc)
					if e != nil {
						t.Fatal(e)
					}
					layouts[j] = l
					// The reference header (32 bytes, not yet a format) reserves widths,
					// flags, count, length, and whole-lane CRC. Price its bytes explicitly.
					for i, want := range es {
						got, e := l.parse(b[i*l.row : (i+1)*l.row])
						if e != nil || got != want {
							t.Fatal("full exact open verification", i, e, got, want)
						}
					}
					if crc {
						row := append([]byte(nil), b[:l.row]...)
						row[0] ^= 1
						if _, e = l.parse(row); e == nil {
							t.Fatal("row checksum failed to detect altered local byte")
						}
					}
					fp := filepath.Join(t.TempDir(), "fixed.index")
					if e = os.WriteFile(fp, b, 0600); e != nil {
						t.Fatal(e)
					}
					f, e := os.Open(fp)
					if e != nil {
						t.Fatal(e)
					}
					defer f.Close()
					files[j] = f
					t.Logf("family=%s small=%v crc=%v count=%d native_bytes=%d compact_bytes=%d pack_bytes=%d row=%d widths=%d/%d/%d/%d", fam, small, crc, len(es), len(es)*52, 32+len(b), info.size, l.row, l.wo, l.ws, l.wl, l.wc)
				}
				rng := rand.New(rand.NewPCG(750, 31))
				random, seq := make([]int, 4096), make([]int, 4096)
				for j := range random {
					random[j] = rng.IntN(len(es))
					seq[j] = (j + len(es)/3) % len(es)
				}
				for _, prof := range []struct {
					name string
					ids  []int
				}{{"random", random}, {"sequential", seq}} {
					for round := 0; round < 3; round++ {
						for arm := 0; arm < 3; arm++ {
							mode := (round + arm) % 3
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							rowBytes := 0
							var row [52]byte
							for _, i := range prof.ids {
								var got packEntry
								if mode == 0 {
									if _, e = native.ReadAt(row[:], idx+int64(i*52)); e != nil {
										t.Fatal(e)
									}
									copy(got.sha[:], row[:32])
									got.off = binary.LittleEndian.Uint64(row[32:40])
									got.stored = binary.LittleEndian.Uint32(row[40:44])
									got.logical = binary.LittleEndian.Uint32(row[44:48])
									got.codec = row[48]
									got.v2 = es[i].v2
									rowBytes += 52
								} else {
									l := layouts[mode-1]
									if _, e = files[mode-1].ReadAt(row[:l.row], int64(i*l.row)); e != nil {
										t.Fatal(e)
									}
									got, e = l.parse(row[:l.row])
									if e != nil {
										t.Fatal(e)
									}
									rowBytes += l.row
								}
								if got != es[i] {
									t.Fatal("ordinal mismatch", i, mode, got, es[i])
								}
							}
							wall := time.Since(at)
							runtime.ReadMemStats(&b)
							t.Logf("family=%s small=%v profile=%s mode=%d round=%d calls=%d bytes=%d alloc=%d wall=%s", fam, small, prof.name, mode, round, len(prof.ids), rowBytes, b.TotalAlloc-a.TotalAlloc, wall)
						}
					}
				}
			})
		}
	}
}
