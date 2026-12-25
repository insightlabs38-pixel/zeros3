package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type seek909Row struct {
	o, e, p, n, r, z int
	sha              [32]byte
}
type seek909Index struct {
	header, footer []byte
	rows           []seek909Row
	full           [32]byte
	total          int
}

func seek909CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func seek909Block(recipe, p []byte, d hcLz4z3_descriptor, lim hcLz4z3Limits) ([]byte, error) {
	r := hcLz4z3_rd{b: recipe}
	tag, e := r.take(1)
	if e != nil {
		return nil, e
	}
	n, e := r.uv(uint64(d.bmax))
	if e != nil || int(n) != len(p) {
		return nil, fmt.Errorf("payload geometry %v", e)
	}
	blk := p
	size := uint32(n) | 0x80000000
	if tag[0]&1 == 0 {
		rc, k, e := hcLz4z3Unmarshal(r.b[r.i:], lim)
		if e != nil {
			return nil, e
		}
		r.i += k
		blk, e = rc.Replay(nil, p, lim)
		if e != nil {
			return nil, e
		}
		size = uint32(len(blk))
	}
	out := binary.LittleEndian.AppendUint32(nil, size)
	out = append(out, blk...)
	if d.bcks {
		c := hcLz4z3XXH32(blk, 0)
		if tag[0]&2 != 0 {
			ext, e := r.take(4)
			if e != nil {
				return nil, e
			}
			c = binary.LittleEndian.Uint32(ext)
		}
		out = binary.LittleEndian.AppendUint32(out, c)
	}
	if r.i != len(r.b) {
		return nil, fmt.Errorf("block recipe extent")
	}
	return out, nil
}
func seek909Build(t *testing.T, raw, plain, recipe []byte, lim hcLz4z3Limits) seek909Index {
	t.Helper()
	r := hcLz4z3_rd{b: recipe}
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	kind, e := r.take(1)
	must(e)
	if kind[0] != 1 {
		t.Fatal("single actual frame")
	}
	hl, e := r.uv(64)
	must(e)
	header, e := r.take(hl)
	must(e)
	d, e := hcLz4z3_parseDescriptor(header)
	must(e)
	if !d.indep || !bytes.Equal(header, raw[:hl]) {
		t.Fatal("independent native header")
	}
	nb, e := r.uv(uint64(lim.MaxBlocks))
	must(e)
	x := seek909Index{header: bytes.Clone(header), full: sha256.Sum256(raw), total: len(raw)}
	at, po := int(hl), 0
	for i := uint64(0); i < nb; i++ {
		rs := r.i
		tag, e := r.take(1)
		must(e)
		n, e := r.uv(uint64(d.bmax))
		must(e)
		if tag[0]&1 == 0 {
			_, k, e := hcLz4z3Unmarshal(r.b[r.i:], lim)
			must(e)
			r.i += k
		}
		if d.bcks && tag[0]&2 != 0 {
			_, e := r.take(4)
			must(e)
		}
		w := binary.LittleEndian.Uint32(raw[at:])
		z := 4 + int(w&0x7fffffff)
		if d.bcks {
			z += 4
		}
		got, e := seek909Block(recipe[rs:r.i], plain[po:po+int(n)], d, lim)
		must(e)
		if !bytes.Equal(got, raw[at:at+z]) {
			t.Fatal("exact native block")
		}
		x.rows = append(x.rows, seek909Row{at, at + z, po, int(n), rs, r.i - rs, sha256.Sum256(got)})
		at += z
		po += int(n)
	}
	if po != len(plain) || binary.LittleEndian.Uint32(raw[at:]) != 0 {
		t.Fatal("complete frame geometry")
	}
	x.footer = bytes.Clone(raw[at:])
	return x
}
func (x seek909Index) wire() []byte {
	b := append([]byte("LZ4TEST1"), x.full[:]...)
	for _, n := range []int{x.total, len(x.header), len(x.footer), len(x.rows)} {
		b = binary.LittleEndian.AppendUint64(b, uint64(n))
	}
	b = append(b, x.header...)
	b = append(b, x.footer...)
	for _, v := range x.rows {
		for _, n := range []int{v.o, v.e, v.p, v.n, v.r, v.z} {
			b = binary.LittleEndian.AppendUint64(b, uint64(n))
		}
		b = append(b, v.sha[:]...)
	}
	return b
}

func TestBacklogLZ4ArchiveRead909(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := os.Getenv("ZEROS3_BACKLOG_909_ROOT")
	lim := hcLz4z3Limits{}.norm()
	type version struct {
		raw, plain, recipe, idx []byte
		x                       seek909Index
		d                       hcLz4z3_descriptor
	}
	for _, family := range []string{"go", "elf"} {
		t.Run(family, func(t *testing.T) {
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			var vv []version
			for i := 0; i < 3; i++ {
				raw, e := os.ReadFile(filepath.Join(root, "lz4archive901-frames", fmt.Sprintf("%s-%d.lz4", family, i)))
				must(e)
				plain, recipe, _, e := hcLz4z3AnalyzeFrames(raw, lim)
				must(e)
				var b bytes.Buffer
				must(hcLz4z3ReplayFrames(&b, recipe, bytes.NewReader(plain), lim))
				if !bytes.Equal(raw, b.Bytes()) {
					t.Fatal("complete source replay")
				}
				x := seek909Build(t, raw, plain, recipe, lim)
				d, e := hcLz4z3_parseDescriptor(x.header)
				must(e)
				vv = append(vv, version{raw, plain, recipe, x.wire(), x, d})
			}
			dirs := [2]string{t.TempDir(), t.TempDir()}
			for mode, dir := range dirs {
				s, e := OpenStore(dir)
				must(e)
				must(s.CreateBucket("b"))
				put := func(k string, data []byte) {
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					must(e)
				}
				for i, v := range vv {
					k := fmt.Sprint(i)
					if mode == 0 {
						put(k, v.raw)
					} else {
						put(k+"-plain", v.plain)
						put(k+"-recipe", v.recipe)
						put(k+"-idx", v.idx)
					}
				}
				must(s.Close())
				co := defaultCompactOptions()
				co.TargetBytes = 2 << 20
				co.MinBytes = 1
				co.Compress = true
				co.PackSmall = true
				_, e = compactStore(dir, co)
				must(e)
				rp, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true})
				must(e)
				if !rp.LiveSetOK {
					t.Fatal("actual native pack recompression proof")
				}
				s, e = OpenStore(dir)
				must(e)
				rr, e := s.reachabilityScan(false, nil)
				must(e)
				var n, c int
				var physical int64
				for _, u := range s.packUsagesLive(rr.liveSet()) {
					n += u.Records
					c += u.CompressedRecs
					physical += u.Size
				}
				if c == 0 {
					t.Fatal("compressed physical native store not exercised")
				}
				for i, v := range vv {
					k := fmt.Sprint(i)
					read := func(key string, w []byte) []byte {
						_, sm, e := s.headServed("b", key)
						must(e)
						got, e := s.readServedRange(sm, 0, int64(len(w)))
						must(e)
						if !bytes.Equal(w, got) {
							t.Fatal("exact persisted component/corpus", key)
						}
						return got
					}
					if mode == 0 {
						read(k, v.raw)
					} else {
						p := read(k+"-plain", v.plain)
						r := read(k+"-recipe", v.recipe)
						read(k+"-idx", v.idx)
						var b bytes.Buffer
						must(hcLz4z3ReplayFrames(&b, r, bytes.NewReader(p), lim))
						if !bytes.Equal(b.Bytes(), v.raw) {
							t.Fatal("exact reconstructed original", i)
						}
					}
				}
				deep, e := s.Verify(true)
				must(e)
				if !deep.OK() {
					t.Fatal(deep.Issues)
				}
				t.Logf("archive909 family=%s mode=%d records=%d compressed=%d packbytes=%d packs=%d", family, mode, n, c, physical, len(s.packSnap().packs))
				must(s.Close())
			}
			for vi, v := range vv {
				k := fmt.Sprint(vi)
				mid := v.x.rows[len(v.x.rows)/2].o
				ranges := [][2]int{{len(v.raw) / 2, min(len(v.raw), len(v.raw)/2+4096)}, {mid - 32768, min(len(v.raw), mid+32768)}, {max(0, len(v.raw)-4096), len(v.raw)}, {0, len(v.raw)}}
				for i, rng := range ranges {
					rng[0] = max(0, rng[0])
					for rep := 0; rep < 2; rep++ {
						for j := 0; j < 3; j++ {
							mode := (rep + j + i) % 3
							dir := dirs[1]
							if mode == 2 {
								dir = dirs[0]
							}
							s, e := OpenStore(dir)
							must(e)
							tr := &packTrace{}
							s.packTrace = tr
							read := func(key string, lo, hi int) []byte {
								_, sm, e := s.headServed("b", key)
								must(e)
								b, e := s.readServedRange(sm, int64(lo), int64(hi))
								must(e)
								if len(b) != hi-lo {
									t.Fatal("native source extent")
								}
								return b
							}
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at, cpu := time.Now(), seek909CPU()
							var got []byte
							if mode == 0 {
								rr, pp := read(k+"-recipe", 0, len(v.recipe)), read(k+"-plain", 0, len(v.plain))
								var b bytes.Buffer
								must(hcLz4z3ReplayFrames(&b, rr, bytes.NewReader(pp), lim))
								got = bytes.Clone(b.Bytes()[rng[0]:rng[1]])
							} else if mode == 1 {
								if b := read(k+"-idx", 0, len(v.idx)); !bytes.Equal(b, v.idx) {
									t.Fatal("exact native index receipt")
								}
								clip := func(off int, p []byte) {
									lo, hi := max(rng[0], off), min(rng[1], off+len(p))
									if lo < hi {
										got = append(got, p[lo-off:hi-off]...)
									}
								}
								clip(0, v.x.header)
								for _, r := range v.x.rows {
									if r.o >= rng[1] || r.e <= rng[0] {
										continue
									}
									rr := read(k+"-recipe", r.r, r.r+r.z)
									pp := read(k+"-plain", r.p, r.p+r.n)
									block, e := seek909Block(rr, pp, v.d, lim)
									must(e)
									if sha256.Sum256(block) != r.sha {
										t.Fatal("verified exact reconstructed block")
									}
									clip(r.o, block)
								}
								clip(v.x.total-len(v.x.footer), v.x.footer)
							} else {
								got = read(k, rng[0], rng[1])
							}
							wall, spent := time.Since(at), seek909CPU()-cpu
							runtime.ReadMemStats(&b)
							if !bytes.Equal(got, v.raw[rng[0]:rng[1]]) {
								t.Fatal("exact native compressed range", family, vi, i, mode)
							}
							t.Logf("range909 family=%s version=%d range=%d rep=%d mode=%d request=%d stored=%d readats=%d winbytes=%d alloc=%d cpu=%s wall=%s", family, vi, i, rep, mode, len(got), tr.StoredBytes.Load(), tr.ReadAts.Load(), tr.WinBytes.Load(), b.TotalAlloc-a.TotalAlloc, spent, wall)
							must(s.Close())
						}
					}
				}
			}
		})
	}
}
