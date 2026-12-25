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

type seek896Row struct {
	o, e, p, n, r, z int
	sha              [32]byte
}
type seek896Index struct {
	header, footer []byte
	rows           []seek896Row
	full           [32]byte
	total          int
}

func seek896CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func seek896Block(recipe, p []byte, d hcLz4z3_descriptor, lim hcLz4z3Limits) ([]byte, error) {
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
func seek896Build(t *testing.T, raw, plain, recipe []byte, lim hcLz4z3Limits) seek896Index {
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
	x := seek896Index{header: bytes.Clone(header), full: sha256.Sum256(raw), total: len(raw)}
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
		got, e := seek896Block(recipe[rs:r.i], plain[po:po+int(n)], d, lim)
		must(e)
		if !bytes.Equal(got, raw[at:at+z]) {
			t.Fatal("exact native block")
		}
		x.rows = append(x.rows, seek896Row{at, at + z, po, int(n), rs, r.i - rs, sha256.Sum256(got)})
		at += z
		po += int(n)
	}
	if po != len(plain) || binary.LittleEndian.Uint32(raw[at:]) != 0 {
		t.Fatal("complete frame geometry")
	}
	x.footer = bytes.Clone(raw[at:])
	return x
}
func (x seek896Index) wire() []byte {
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
func TestBacklogLZ4Seek896(t *testing.T) {
	oldSegments := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = oldSegments }()
	root := os.Getenv("ZEROS3_BACKLOG_896_ROOT")
	lim := hcLz4z3Limits{}.norm()
	for _, family := range []string{"go", "elf", "logs"} {
		for _, bs := range []int{4, 5} {
			for _, indep := range []int{0, 1} {
				name := fmt.Sprintf("%s-%d-%d", family, bs, indep)
				t.Run(name, func(t *testing.T) {
					raw, e := os.ReadFile(filepath.Join(root, "lz4seek894-frames", name+".lz4"))
					if e != nil {
						t.Fatal(e)
					}
					plain, recipe, stats, e := hcLz4z3AnalyzeFrames(raw, lim)
					if e != nil {
						t.Fatal("native actual frame analysis", e)
					}
					var initial bytes.Buffer
					if e = hcLz4z3ReplayFrames(&initial, recipe, bytes.NewReader(plain), lim); e != nil || !bytes.Equal(initial.Bytes(), raw) {
						t.Fatal("full native replay", e)
					}
					t.Logf("frame896 name=%s plain=%d compressed=%d recipe=%d independent=%d blocks=%d plain_sha=%x source_sha=%x", name, len(plain), len(raw), len(recipe), indep, stats.Blocks, sha256.Sum256(plain), sha256.Sum256(raw))
					if indep == 0 {
						return
					}
					x := seek896Build(t, raw, plain, recipe, lim)
					idx := x.wire()
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					must := func(e error) {
						if e != nil {
							t.Fatal(e)
						}
					}
					must(s.CreateBucket("b"))
					for k, b := range map[string][]byte{"raw": raw, "plain": plain, "recipe": recipe, "index": idx} {
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						must(e)
					}
					must(s.Close())
					co := defaultCompactOptions()
					co.TargetBytes = 1 << 20
					co.MinBytes = 1
					co.PackSmall = true
					co.Compress = false
					cr, e := compactStore(dir, co)
					must(e)
					if cr.PacksWritten == 0 {
						t.Fatal("actual pack source missing")
					}
					d, e := hcLz4z3_parseDescriptor(x.header)
					must(e)
					ranges := [][2]int{{0, min(4096, len(raw))}, {len(raw) / 2, min(len(raw), len(raw)/2+4096)}, {max(0, len(raw)-4096), len(raw)}, {max(0, x.rows[len(x.rows)/2].o-2048), min(len(raw), x.rows[len(x.rows)/2].o+2048)}, {0, len(raw)}}
					for i, rng := range ranges {
						for rep := 0; rep < 2; rep++ {
							for j := 0; j < 3; j++ {
								mode := (j + rep + i) % 3
								s, e := OpenStore(dir)
								must(e)
								tr := &packTrace{}
								s.packTrace = tr
								read := func(k string, lo, hi int) []byte {
									_, sm, e := s.headServed("b", k)
									must(e)
									b, e := s.readServedRange(sm, int64(lo), int64(hi))
									must(e)
									if len(b) != hi-lo {
										t.Fatal("native range extent")
									}
									return b
								}
								runtime.GC()
								var a, b runtime.MemStats
								runtime.ReadMemStats(&a)
								at, cpu := time.Now(), seek896CPU()
								var got []byte
								if mode == 0 {
									rr, pp := read("recipe", 0, len(recipe)), read("plain", 0, len(plain))
									var out bytes.Buffer
									must(hcLz4z3ReplayFrames(&out, rr, bytes.NewReader(pp), lim))
									got = bytes.Clone(out.Bytes()[rng[0]:rng[1]])
								} else if mode == 1 {
									if b := read("index", 0, len(idx)); !bytes.Equal(b, idx) {
										t.Fatal("exact stored index receipt")
									}
									appendClip := func(off int, p []byte) {
										lo, hi := max(rng[0], off), min(rng[1], off+len(p))
										if lo < hi {
											got = append(got, p[lo-off:hi-off]...)
										}
									}
									appendClip(0, x.header)
									for _, v := range x.rows {
										if v.o >= rng[1] || v.e <= rng[0] {
											continue
										}
										rr := read("recipe", v.r, v.r+v.z)
										pp := read("plain", v.p, v.p+v.n)
										blk, e := seek896Block(rr, pp, d, lim)
										must(e)
										if sha256.Sum256(blk) != v.sha {
											t.Fatal("per-block exact proof")
										}
										appendClip(v.o, blk)
									}
									appendClip(x.total-len(x.footer), x.footer)
								} else {
									got = read("raw", rng[0], rng[1])
								}
								wall, spent := time.Since(at), seek896CPU()-cpu
								runtime.ReadMemStats(&b)
								if !bytes.Equal(got, raw[rng[0]:rng[1]]) {
									t.Fatal("exact native compressed range")
								}
								t.Logf("range896 name=%s range=%d rep=%d mode=%d request=%d index=%d stored=%d reads=%d windows=%d winbytes=%d alloc=%d cpu=%s wall=%s", name, i, rep, mode, rng[1]-rng[0], len(idx), tr.StoredBytes.Load(), tr.ReadAts.Load(), tr.WinReads.Load(), tr.WinBytes.Load(), b.TotalAlloc-a.TotalAlloc, spent, wall)
								must(s.Close())
							}
						}
					}
					s, e = OpenStore(dir)
					must(e)
					defer s.Close()
					deep, e := s.Verify(true)
					must(e)
					if !deep.OK() {
						t.Fatal("actual native stored components deep", deep.Issues)
					}
				})
			}
		}
	}
}
