package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type seek913Row struct {
	o, e, p, n, r, z int
	sha              [32]byte
}
type seek913Index struct {
	header, footer []byte
	rows           []seek913Row
	full           [32]byte
	total          int
}

func seek913CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func seek913Block(recipe, p []byte, d hcLz4z3_descriptor, lim hcLz4z3Limits) ([]byte, error) {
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
func seek913Build(t *testing.T, raw, plain, recipe []byte, lim hcLz4z3Limits) seek913Index {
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
	x := seek913Index{header: bytes.Clone(header), full: sha256.Sum256(raw), total: len(raw)}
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
		got, e := seek913Block(recipe[rs:r.i], plain[po:po+int(n)], d, lim)
		must(e)
		if !bytes.Equal(got, raw[at:at+z]) {
			t.Fatal("exact native block")
		}
		x.rows = append(x.rows, seek913Row{at, at + z, po, int(n), rs, r.i - rs, sha256.Sum256(got)})
		at += z
		po += int(n)
	}
	if po != len(plain) || binary.LittleEndian.Uint32(raw[at:]) != 0 {
		t.Fatal("complete frame geometry")
	}
	x.footer = bytes.Clone(raw[at:])
	return x
}
func (x seek913Index) wire() []byte {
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

func TestBacklogLZ4ArchiveRead913(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := os.Getenv("ZEROS3_BACKLOG_913_ROOT")
	lim := hcLz4z3Limits{}.norm()
	type version struct {
		raw, plain, recipe, idx []byte
		x                       seek913Index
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
				x := seek913Build(t, raw, plain, recipe, lim)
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
				t.Logf("archive913 family=%s mode=%d records=%d compressed=%d packbytes=%d packs=%d", family, mode, n, c, physical, len(s.packSnap().packs))
				must(s.Close())
			}
			for vi, v := range vv {
				k := fmt.Sprint(vi)
				mid := v.x.rows[len(v.x.rows)/2].o
				ranges := [][2]int{{len(v.raw) / 2, min(len(v.raw), len(v.raw)/2+4096)}, {mid - 32768, min(len(v.raw), mid+32768)}, {max(0, len(v.raw)-4096), len(v.raw)}, {0, len(v.raw)}}
				for i, rng := range ranges {
					if i != 3 {
						continue
					}
					rng[0] = max(0, rng[0])
					for rep := 0; rep < 3; rep++ {
						for j := 0; j < 2; j++ {
							mode := (rep + j) % 2
							dir := dirs[1]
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
							at, cpu := time.Now(), seek913CPU()
							var got []byte
							stream913 = mode == 1
							rr, pp := read(k+"-recipe", 0, len(v.recipe)), read(k+"-plain", 0, len(v.plain))
							var out bytes.Buffer
							must(hcLz4z3ReplayFrames(&out, rr, bytes.NewReader(pp), lim))
							got = bytes.Clone(out.Bytes()[rng[0]:rng[1]])
							stream913 = false
							wall, spent := time.Since(at), seek913CPU()-cpu
							runtime.ReadMemStats(&b)
							if !bytes.Equal(got, v.raw[rng[0]:rng[1]]) {
								t.Fatal("exact native compressed range", family, vi, i, mode)
							}
							t.Logf("range913 family=%s version=%d range=%d rep=%d mode=%d request=%d stored=%d readats=%d winbytes=%d alloc=%d cpu=%s wall=%s", family, vi, i, rep, mode, len(got), tr.StoredBytes.Load(), tr.ReadAts.Load(), tr.WinBytes.Load(), b.TotalAlloc-a.TotalAlloc, spent, wall)
							must(s.Close())
						}
					}
				}
			}
		})
	}
}

var stream913 bool

type xxh913 struct {
	v     [4]uint32
	seed  uint32
	total uint64
	tail  [16]byte
	n     int
}

func newXXH913(seed uint32) xxh913 {
	return xxh913{seed: seed, v: [4]uint32{seed + hcLz4z3_p32a + hcLz4z3_p32b, seed + hcLz4z3_p32b, seed, seed - hcLz4z3_p32a}}
}
func (h *xxh913) stripe(p []byte) {
	for i := 0; i < 4; i++ {
		h.v[i] = bits.RotateLeft32(h.v[i]+binary.LittleEndian.Uint32(p[4*i:])*hcLz4z3_p32b, 13) * hcLz4z3_p32a
	}
}
func (h *xxh913) add(p []byte) {
	h.total += uint64(len(p))
	if h.n != 0 {
		n := copy(h.tail[h.n:], p)
		h.n += n
		p = p[n:]
		if h.n < 16 {
			return
		}
		h.stripe(h.tail[:])
		h.n = 0
	}
	for len(p) >= 16 {
		h.stripe(p[:16])
		p = p[16:]
	}
	h.n = copy(h.tail[:], p)
}
func (h *xxh913) sum32() uint32 {
	x := h.seed + hcLz4z3_p32e
	if h.total >= 16 {
		x = bits.RotateLeft32(h.v[0], 1) + bits.RotateLeft32(h.v[1], 7) + bits.RotateLeft32(h.v[2], 12) + bits.RotateLeft32(h.v[3], 18)
	}
	x += uint32(h.total)
	b := h.tail[:h.n]
	for len(b) >= 4 {
		x = bits.RotateLeft32(x+binary.LittleEndian.Uint32(b)*hcLz4z3_p32c, 17) * hcLz4z3_p32d
		b = b[4:]
	}
	for _, c := range b {
		x = bits.RotateLeft32(x+uint32(c)*hcLz4z3_p32e, 11) * hcLz4z3_p32a
	}
	x ^= x >> 15
	x *= hcLz4z3_p32b
	x ^= x >> 13
	x *= hcLz4z3_p32c
	x ^= x >> 16
	return x
}

type failWriter913 struct {
	b           bytes.Buffer
	fail, calls int
}

func (w *failWriter913) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == w.fail {
		return 0, io.ErrClosedPipe
	}
	return w.b.Write(p)
}
func TestBacklogLZ4Stream913(t *testing.T) {
	rng := rand.New(rand.NewSource(913))
	for n := 0; n < 8192; n += 17 {
		p := make([]byte, n)
		_, _ = rng.Read(p)
		for _, seed := range []uint32{0, 1, 0xffffffff} {
			h := newXXH913(seed)
			for i := 0; i < n; {
				z := min(n, i+rng.Intn(37)+1)
				h.add(p[i:z])
				i = z
			}
			if h.sum32() != hcLz4z3XXH32(p, seed) {
				t.Fatal("stream digest", n, seed)
			}
		}
	}
	lim := hcLz4z3Limits{}.norm()
	root := os.Getenv("ZEROS3_BACKLOG_913_ROOT")
	paths, e := filepath.Glob(filepath.Join(root, "lz4seek894-frames", "*.lz4"))
	if e != nil || len(paths) != 12 {
		t.Fatal("producer fixtures", e, len(paths))
	}
	for _, path := range paths {
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		p, r, _, e := hcLz4z3AnalyzeFrames(raw, lim)
		if e != nil {
			t.Fatal(e)
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 2; j++ {
					mode := (pair + j) % 2
					stream913 = mode == 1
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), seek913CPU()
					var out bytes.Buffer
					e := hcLz4z3ReplayFrames(&out, r, bytes.NewReader(p), lim)
					wall, spent := time.Since(at), seek913CPU()-cpu
					runtime.ReadMemStats(&b)
					if e != nil || !bytes.Equal(out.Bytes(), raw) {
						t.Fatal("exact producer replay", e)
					}
					t.Logf("replay913 file=%s mode=%d pair=%d raw=%d plain=%d alloc=%d cpu=%s wall=%s", filepath.Base(path), mode, pair, len(raw), len(p), b.TotalAlloc-a.TotalAlloc, spent, wall)
				}
			}
			for _, fail := range []int{1, 2, 4, 8, 16, 32} {
				a, b := &failWriter913{fail: fail}, &failWriter913{fail: fail}
				stream913 = false
				e0 := hcLz4z3ReplayFrames(a, r, bytes.NewReader(p), lim)
				stream913 = true
				e1 := hcLz4z3ReplayFrames(b, r, bytes.NewReader(p), lim)
				if fmt.Sprint(e0) != fmt.Sprint(e1) || a.calls != b.calls || !bytes.Equal(a.b.Bytes(), b.b.Bytes()) {
					t.Fatal("writer boundary", fail, e0, e1)
				}
			}
		})
	}
	stream913 = false
}
