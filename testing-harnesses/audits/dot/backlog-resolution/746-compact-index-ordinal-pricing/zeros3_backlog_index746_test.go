package main

import (
	"bytes"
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

const index746DirRow = 24 // physical base, encoded position, encoded length, group CRC
type index746Stats struct{ calls, bytes, hits int64 }

func index746Layout(es []packEntry, width int) ([]byte, []byte, error) {
	var dir, data []byte
	for at := 0; at < len(es); at += width {
		rows := es[at:min(len(es), at+width)]
		base := rows[0].off - uint64(rows[0].recHdr())
		pos := len(data)
		var ml, ms, mc uint32
		for _, e := range rows {
			ml = max(ml, e.logical)
			if e.codec != packCodecRaw {
				ms = max(ms, e.stored)
			}
			mc = max(mc, uint32(e.codec))
			if e.off != base+uint64(e.recHdr()) {
				return nil, nil, fmt.Errorf("noncontiguous")
			}
			base = e.off + uint64(e.stored)
		}
		wl, ws, wc := bits.Len32(ml), bits.Len32(ms), bits.Len32(mc)
		data = append(data, byte(wl), byte(ws), byte(wc))
		for _, e := range rows {
			data = append(data, e.sha[:]...)
		}
		var b index744Bits
		for _, e := range rows {
			b.put(uint32(e.codec), wc)
			b.put(e.logical, wl)
			if e.codec != packCodecRaw {
				b.put(e.stored, ws)
			}
		}
		data = append(data, b.b...)
		dir = binary.LittleEndian.AppendUint64(dir, rows[0].off-uint64(rows[0].recHdr()))
		dir = binary.LittleEndian.AppendUint64(dir, uint64(pos))
		dir = binary.LittleEndian.AppendUint32(dir, uint32(len(data)-pos))
		dir = binary.LittleEndian.AppendUint32(dir, crc32.Checksum(data[pos:], packCRC))
	}
	return dir, data, nil
}

type index746Reader struct {
	f            *os.File
	count, width int
	v2           bool
	dirBytes     int64
	dataBytes    int64
	dataEnd      uint64
	cache        bool
	groups       map[int][]packEntry
	order        []int
	stats        index746Stats
}

func (r *index746Reader) fetch(group int) ([]packEntry, error) {
	if r.cache {
		if g, ok := r.groups[group]; ok {
			r.stats.hits++
			return g, nil
		}
	}
	var d [index746DirRow]byte
	if _, e := r.f.ReadAt(d[:], int64(group*index746DirRow)); e != nil {
		return nil, e
	}
	r.stats.calls++
	r.stats.bytes += index746DirRow
	base, pos, n := binary.LittleEndian.Uint64(d[:]), binary.LittleEndian.Uint64(d[8:]), binary.LittleEndian.Uint32(d[16:])
	count := min(r.width, r.count-group*r.width)
	if n < uint32(3+count*32) || n > uint32(3+count*44) || pos > uint64(r.dataBytes) || uint64(n) > uint64(r.dataBytes)-pos {
		return nil, fmt.Errorf("group bounds")
	}
	b := make([]byte, n)
	if _, e := r.f.ReadAt(b, r.dirBytes+int64(pos)); e != nil {
		return nil, e
	}
	r.stats.calls++
	r.stats.bytes += int64(n)
	if crc32.Checksum(b, packCRC) != binary.LittleEndian.Uint32(d[20:]) {
		return nil, fmt.Errorf("group checksum")
	}
	wl, ws, wc := int(b[0]), int(b[1]), int(b[2])
	if wl < 1 || wl > 32 || ws > 32 || wc > 8 {
		return nil, fmt.Errorf("width")
	}
	out := make([]packEntry, count)
	b = b[3:]
	for i := range out {
		copy(out[i].sha[:], b[:32])
		b = b[32:]
	}
	p := index744Reader{b: b}
	for i := range out {
		e := &out[i]
		e.codec = byte(p.get(wc))
		e.logical = p.get(wl)
		e.stored = e.logical
		if e.codec != packCodecRaw {
			e.stored = p.get(ws)
		}
		e.v2 = r.v2
		if base > r.dataEnd || uint64(e.recHdr()) > r.dataEnd-base {
			return nil, fmt.Errorf("physical base")
		}
		e.off = base + uint64(e.recHdr())
		if uint64(e.stored) > r.dataEnd-e.off {
			return nil, fmt.Errorf("physical record")
		}
		base = e.off + uint64(e.stored)
		if p.bad {
			return nil, fmt.Errorf("metadata")
		}
		if e := checkPackLengths(e.codec, e.stored, e.logical); e != nil {
			return nil, e
		}
	}
	if (p.n+7)/8 != len(b) {
		return nil, fmt.Errorf("trailing")
	}
	if r.cache {
		if len(r.order) == 4 {
			delete(r.groups, r.order[0])
			r.order = r.order[1:]
		}
		r.groups[group] = out
		r.order = append(r.order, group)
	}
	return out, nil
}
func (r *index746Reader) at(i int) (packEntry, error) {
	if i < 0 || i >= r.count {
		return packEntry{}, fmt.Errorf("ordinal")
	}
	g, e := r.fetch(i / r.width)
	if e != nil {
		return packEntry{}, e
	}
	return g[i%r.width], nil
}
func TestBacklogNativeOrdinalIndex746(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_746_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, "src", "new.go"))
			if e != nil {
				t.Fatal(e)
			}
			all := map[[32]byte][]byte{}
			var batch []compactCandidate
			for off := 0; off < len(raw); {
				n := min(len(raw)-off, 128+int(raw[off]))
				b := raw[off : off+n]
				off += n
				h := sha256.Sum256(b)
				if all[h] == nil {
					all[h] = b
					batch = append(batch, compactCandidate{sum: h, size: int64(n)})
				}
			}
			p, _, e := s.stagePack(tierHot, batch, func(h [32]byte) ([]byte, error) {
				q := all[h]
				if q == nil {
					return nil, fmt.Errorf("missing")
				}
				return q, nil
			}, func(_ compactCandidate, e error) error { return e }, nil)
			if e != nil {
				t.Fatal(e)
			}
			defer os.Remove(p)
			info, es, e := verifyPackFile(p)
			if e != nil || len(es) != len(batch) {
				t.Fatal(e, len(es), len(batch))
			}
			f, e := os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			idx := info.size - packFooterSize - int64(len(es))*packIndexEntrySize
			rng := rand.New(rand.NewPCG(746, 17))
			random, seq := make([]int, 4096), make([]int, 4096)
			for i := range random {
				random[i] = rng.IntN(len(es))
				seq[i] = (i + len(es)/3) % len(es)
			}
			for _, width := range []int{32, 64, 128} {
				d, b, e := index746Layout(es, width)
				if e != nil {
					t.Fatal(e)
				}
				path := filepath.Join(t.TempDir(), "reference.idx")
				if e = os.WriteFile(path, append(bytes.Clone(d), b...), 0600); e != nil {
					t.Fatal(e)
				}
				h, e := os.Open(path)
				if e != nil {
					t.Fatal(e)
				}
				for _, profile := range []struct {
					name string
					ids  []int
				}{{"random", random}, {"sequential", seq}} {
					for round := 0; round < 3; round++ {
						for arm := 0; arm < 3; arm++ {
							mode := (round + arm) % 3
							rd := &index746Reader{f: h, count: len(es), width: width, v2: es[0].v2, dirBytes: int64(len(d)), dataBytes: int64(len(b)), dataEnd: uint64(idx), cache: mode == 2, groups: map[int][]packEntry{}}
							var baseline index746Stats
							runtime.GC()
							var u, v runtime.MemStats
							runtime.ReadMemStats(&u)
							at := time.Now()
							for _, i := range profile.ids {
								var got packEntry
								if mode == 0 {
									var row [packIndexEntrySize]byte
									if _, e = f.ReadAt(row[:], idx+int64(i*packIndexEntrySize)); e != nil {
										t.Fatal(e)
									}
									baseline.calls++
									baseline.bytes += packIndexEntrySize
									copy(got.sha[:], row[:32])
									got.off = binary.LittleEndian.Uint64(row[32:40])
									got.stored = binary.LittleEndian.Uint32(row[40:44])
									got.logical = binary.LittleEndian.Uint32(row[44:48])
									got.codec = row[48]
									got.v2 = es[i].v2
								} else {
									got, e = rd.at(i)
									if e != nil {
										t.Fatal(e)
									}
								}
								if got != es[i] {
									t.Fatal("exact ordinal row", i)
								}
							}
							wall := time.Since(at)
							runtime.ReadMemStats(&v)
							st := rd.stats
							if mode == 0 {
								st = baseline
							}
							t.Logf("ordinal746 family=%s width=%d profile=%s round=%d mode=%d rows=%d native=%d compact=%d calls=%d bytes=%d hits=%d alloc=%d wall=%s", fam, width, profile.name, round, mode, len(es), len(es)*packIndexEntrySize, len(d)+len(b), st.calls, st.bytes, st.hits, v.TotalAlloc-u.TotalAlloc, wall)
						}
					}
				}
				h.Close()
			}
		})
	}
}
