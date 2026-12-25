package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type index744Bits struct {
	b []byte
	n int
}

func (w *index744Bits) put(v uint32, n int) {
	for n > 0 {
		at := w.n / 8
		shift := w.n % 8
		if at == len(w.b) {
			w.b = append(w.b, 0)
		}
		step := min(n, 8-shift)
		mask := uint32(1<<step) - 1
		w.b[at] |= byte(v&mask) << shift
		v >>= step
		w.n += step
		n -= step
	}
}

type index744Reader struct {
	b   []byte
	n   int
	bad bool
}

func (r *index744Reader) get(n int) (v uint32) {
	if n < 0 || n > 32 || n > len(r.b)*8-r.n {
		r.bad = true
		return 0
	}
	for shift := 0; n > 0; {
		off := r.n % 8
		step := min(n, 8-off)
		v |= (uint32(r.b[r.n/8]>>off) & ((1 << step) - 1)) << shift
		r.n += step
		shift += step
		n -= step
	}
	return
}
func index744Encode(es []packEntry, mode int) ([]byte, error) {
	if len(es) == 0 || uint64(len(es)) > uint64(^uint32(0)) || mode < 0 || mode > 2 {
		return nil, fmt.Errorf("empty index")
	}
	v2 := es[0].v2
	out := append([]byte("IX744"), 0, 0)
	if v2 {
		out[5] = 1
	}
	out[6] = byte(mode)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(es)))
	off := uint64(packHeaderSize)
	for _, e := range es {
		if e.v2 != v2 || e.off != off+uint64(e.recHdr()) || e.logical == 0 || e.codec == packCodecRaw && e.stored != e.logical {
			return nil, fmt.Errorf("physical geometry")
		}
		if err := checkPackLengths(e.codec, e.stored, e.logical); err != nil {
			return nil, err
		}
		off = e.off + uint64(e.stored)
	}
	if mode == 0 {
		for _, e := range es {
			if e.stored >= 1<<24 || e.logical >= 1<<24 {
				return nil, fmt.Errorf("fixed24 width")
			}
			out = append(out, e.sha[:]...)
			var z [7]byte
			putU24(z[:3], e.stored)
			putU24(z[3:6], e.logical)
			z[6] = e.codec
			out = append(out, z[:]...)
		}
	} else if mode == 1 {
		for _, e := range es {
			out = append(out, e.sha[:]...)
			out = append(out, e.codec)
			out = binary.AppendUvarint(out, uint64(e.logical))
			if e.codec != packCodecRaw {
				out = binary.AppendUvarint(out, uint64(e.stored))
			}
		}
	} else {
		for from := 0; from < len(es); from += 64 {
			rows := es[from:min(len(es), from+64)]
			var ml, ms, mc uint32
			for _, e := range rows {
				ml = max(ml, e.logical)
				if e.codec != packCodecRaw {
					ms = max(ms, e.stored)
				}
				mc = max(mc, uint32(e.codec))
			}
			wl, ws, wc := bits.Len32(ml), bits.Len32(ms), bits.Len32(mc)
			out = append(out, byte(wl), byte(ws), byte(wc))
			for _, e := range rows {
				out = append(out, e.sha[:]...)
			}
			var b index744Bits
			for _, e := range rows {
				b.put(uint32(e.codec), wc)
				b.put(e.logical, wl)
				if e.codec != packCodecRaw {
					b.put(e.stored, ws)
				}
			}
			out = append(out, b.b...)
		}
	}
	out = binary.LittleEndian.AppendUint64(out, off)
	out = binary.LittleEndian.AppendUint32(out, crc32.Checksum(out, packCRC))
	return out, nil
}
func index744Decode(b []byte) ([]packEntry, error) {
	bad := fmt.Errorf("invalid prototype index")
	if len(b) < 23 || string(b[:5]) != "IX744" || b[5] > 1 || b[6] > 2 || binary.LittleEndian.Uint32(b[len(b)-4:]) != crc32.Checksum(b[:len(b)-4], packCRC) {
		return nil, bad
	}
	count := int(binary.LittleEndian.Uint32(b[7:11]))
	if count <= 0 || count > (len(b)-23)/32 {
		return nil, bad
	}
	v2, mode := b[5] == 1, b[6]
	end := binary.LittleEndian.Uint64(b[len(b)-12:])
	b = b[11 : len(b)-12]
	es := make([]packEntry, count)
	off := uint64(packHeaderSize)
	add := func(e *packEntry) error {
		e.v2 = v2
		if e.logical == 0 || e.codec == packCodecRaw && e.stored != e.logical {
			return bad
		}
		if err := checkPackLengths(e.codec, e.stored, e.logical); err != nil {
			return err
		}
		e.off = off + uint64(e.recHdr())
		if e.off > end || uint64(e.stored) > end-e.off {
			return bad
		}
		off = e.off + uint64(e.stored)
		return nil
	}
	if mode == 0 {
		if len(b)/39 != count || len(b)%39 != 0 {
			return nil, bad
		}
		for i := range es {
			e := &es[i]
			copy(e.sha[:], b[:32])
			e.stored = getU24(b[32:35])
			e.logical = getU24(b[35:38])
			e.codec = b[38]
			b = b[39:]
			if err := add(e); err != nil {
				return nil, err
			}
		}
	} else if mode == 1 {
		get := func() (uint32, bool) {
			x, n := binary.Uvarint(b)
			if n <= 0 || x > 1<<32-1 || n != max(1, (bits.Len64(x)+6)/7) {
				return 0, false
			}
			b = b[n:]
			return uint32(x), true
		}
		for i := range es {
			e := &es[i]
			if len(b) < 33 {
				return nil, bad
			}
			copy(e.sha[:], b[:32])
			e.codec = b[32]
			b = b[33:]
			var ok bool
			e.logical, ok = get()
			if !ok {
				return nil, bad
			}
			e.stored = e.logical
			if e.codec != packCodecRaw {
				e.stored, ok = get()
				if !ok {
					return nil, bad
				}
			}
			if err := add(e); err != nil {
				return nil, err
			}
		}
	} else {
		for from := 0; from < count; from += 64 {
			rows := es[from:min(count, from+64)]
			if len(b) < 3+32*len(rows) {
				return nil, bad
			}
			wl, ws, wc := int(b[0]), int(b[1]), int(b[2])
			if wl == 0 || wl > 32 || ws > 32 || wc > 8 {
				return nil, bad
			}
			b = b[3:]
			for i := range rows {
				copy(rows[i].sha[:], b[:32])
				b = b[32:]
			}
			r := index744Reader{b: b}
			var ml, ms, mc uint32
			for i := range rows {
				e := &rows[i]
				e.codec = byte(r.get(wc))
				e.logical = r.get(wl)
				e.stored = e.logical
				if e.codec != packCodecRaw {
					e.stored = r.get(ws)
					ms = max(ms, e.stored)
				}
				ml = max(ml, e.logical)
				mc = max(mc, uint32(e.codec))
				if r.bad {
					return nil, bad
				}
				if err := add(e); err != nil {
					return nil, err
				}
			}
			if bits.Len32(ml) != wl || bits.Len32(ms) != ws || bits.Len32(mc) != wc {
				return nil, bad
			}
			used := (r.n + 7) / 8
			if r.n%8 != 0 && b[used-1]>>uint(r.n%8) != 0 {
				return nil, bad
			}
			b = b[used:]
		}
	}
	if len(b) != 0 || off != end {
		return nil, bad
	}
	var seen packDigestSet
	seen.reset(uint64(len(es)))
	for i := range es {
		seen.add(&es[i].sha)
	}
	if err := seen.check(len(es), func(i int) *[32]byte { return &es[i].sha }); err != nil {
		return nil, err
	}
	return es, nil
}
func TestBacklogNativeCompactIndex744(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_744_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, family := range []string{"A", "B"} {
		exe, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+family, "bin", "zeros3"))
		if e != nil {
			t.Fatal(e)
		}
		source, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+family, "src", "new.go"))
		if e != nil {
			t.Fatal(e)
		}
		for _, profile := range []string{"tiny", "cdc-raw", "cdc-compressed"} {
			t.Run(family+"/"+profile, func(t *testing.T) {
				var data [][]byte
				if profile == "tiny" {
					for off := 0; off < len(source); {
						n := min(len(source)-off, 128+int(source[off]))
						data = append(data, source[off:off+n])
						off += n
					}
				} else {
					ch := newCDCChunker(bytes.NewReader(exe))
					defer ch.release()
					for {
						q, e := ch.nextView()
						if e == io.EOF {
							break
						}
						if e != nil {
							t.Fatal(e)
						}
						data = append(data, bytes.Clone(q))
					}
				}
				all := map[[32]byte][]byte{}
				var batch []compactCandidate
				for _, b := range data {
					h := sha256.Sum256(b)
					if all[h] == nil {
						all[h] = b
						batch = append(batch, compactCandidate{sum: h, size: int64(len(b))})
					}
				}
				comp := newBlockCompressor(profile == "cdc-compressed", 14)
				p, _, e := s.stagePack(tierHot, batch, func(h [32]byte) ([]byte, error) {
					q := all[h]
					if q == nil {
						return nil, fmt.Errorf("missing source")
					}
					return q, nil
				}, func(_ compactCandidate, e error) error { return e }, comp)
				if e != nil {
					t.Fatal(e)
				}
				defer os.Remove(p)
				info, es, e := verifyPackFile(p)
				if e != nil {
					t.Fatal(e)
				}
				found := 0
				for _, x := range es {
					if b := all[x.sha]; b != nil {
						if uint32(len(b)) != x.logical {
							t.Fatal("source row length")
						}
						found++
					} else if !isPackDict(x.codec) {
						t.Fatal("unexpected auxiliary row", x.codec)
					}
				}
				if found != len(batch) {
					t.Fatal("native source membership", found, len(batch))
				}
				f, e := os.Open(p)
				if e != nil {
					t.Fatal(e)
				}
				defer f.Close()
				idx := make([]byte, len(es)*packIndexEntrySize)
				if _, e = f.ReadAt(idx, info.size-int64(len(idx))-packFooterSize); e != nil {
					t.Fatal(e)
				}
				var gold [3][]byte
				for j := 0; j < 3; j++ {
					gold[j], e = index744Encode(es, j)
					if e != nil {
						t.Fatal(e)
					}
					if _, e := index744Decode(gold[j][:len(gold[j])-1]); e == nil {
						t.Fatal("truncated reference index")
					}
					changed := bytes.Clone(gold[j])
					changed[len(changed)-1] ^= 1
					if _, e := index744Decode(changed); e == nil {
						t.Fatal("altered checksum accepted")
					}
					got, e := index744Decode(gold[j])
					if e != nil || len(got) != len(es) {
						t.Fatal(e)
					}
					var row [packIndexEntrySize]byte
					for k, v := range got {
						if v != es[k] {
							t.Fatal("exact row", k)
						}
						putPackIndexEntry(row[:], v)
						if !bytes.Equal(row[:], idx[k*packIndexEntrySize:(k+1)*packIndexEntrySize]) {
							t.Fatal("native row bytes")
						}
					}
				}
				for round := 0; round < 4; round++ {
					for arm := 0; arm < 3; arm++ {
						group := (arm + round) % 3
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						var encoded []byte
						for range 8 {
							encoded, e = index744Encode(es, group)
							if e != nil || !bytes.Equal(encoded, gold[group]) {
								t.Fatal("deterministic index")
							}
						}
						encodeWall := time.Since(at)
						at = time.Now()
						for range 8 {
							decoded, e := index744Decode(encoded)
							if e != nil || len(decoded) != len(es) {
								t.Fatal(e)
							}
							for k, v := range decoded {
								if v != es[k] {
									t.Fatal("decode row", k)
								}
							}
						}
						decodeWall := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("index744 family=%s profile=%s rows=%d pack=%d native=%d fixed39=%d variable=%d group=%d round=%d mode=%d encode=%s decode=%s alloc=%d", family, profile, len(es), info.size, len(idx), len(gold[0]), len(gold[1]), len(gold[2]), round, group, encodeWall, decodeWall, b.TotalAlloc-a.TotalAlloc)
					}
				}
			})
		}
	}
}
