package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type seek901Row struct {
	o, e, p, n, r, z int
	sha              [32]byte
}
type seek901Index struct {
	header, footer []byte
	rows           []seek901Row
	full           [32]byte
	total          int
}

func seek901CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func seek901Block(recipe, p []byte, d hcLz4z3_descriptor, lim hcLz4z3Limits) ([]byte, error) {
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
func seek901Build(t *testing.T, raw, plain, recipe []byte, lim hcLz4z3Limits) seek901Index {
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
	x := seek901Index{header: bytes.Clone(header), full: sha256.Sum256(raw), total: len(raw)}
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
		got, e := seek901Block(recipe[rs:r.i], plain[po:po+int(n)], d, lim)
		must(e)
		if !bytes.Equal(got, raw[at:at+z]) {
			t.Fatal("exact native block")
		}
		x.rows = append(x.rows, seek901Row{at, at + z, po, int(n), rs, r.i - rs, sha256.Sum256(got)})
		at += z
		po += int(n)
	}
	if po != len(plain) || binary.LittleEndian.Uint32(raw[at:]) != 0 {
		t.Fatal("complete frame geometry")
	}
	x.footer = bytes.Clone(raw[at:])
	return x
}
func (x seek901Index) wire() []byte {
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

func storage901(dir string) (logical, allocated int64, e error) {
	e = filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		st, e := d.Info()
		if e != nil {
			return e
		}
		logical += st.Size()
		allocated += st.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	})
	return
}
func TestBacklogLZ4Archive901(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := os.Getenv("ZEROS3_BACKLOG_901_ROOT")
	lim := hcLz4z3Limits{}.norm()
	type version struct{ raw, plain, recipe, idx []byte }
	for _, family := range []string{"go", "elf"} {
		t.Run(family, func(t *testing.T) {
			var vv []version
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			for i := 0; i < 3; i++ {
				raw, e := os.ReadFile(filepath.Join(root, "lz4archive901-frames", fmt.Sprintf("%s-%d.lz4", family, i)))
				must(e)
				plain, recipe, st, e := hcLz4z3AnalyzeFrames(raw, lim)
				must(e)
				var got bytes.Buffer
				must(hcLz4z3ReplayFrames(&got, recipe, bytes.NewReader(plain), lim))
				if !bytes.Equal(raw, got.Bytes()) {
					t.Fatal("full native original")
				}
				idx := seek901Build(t, raw, plain, recipe, lim).wire()
				vv = append(vv, version{raw, plain, recipe, idx})
				t.Logf("source901 family=%s version=%d raw=%d plain=%d recipe=%d index=%d blocks=%d rawsha=%x plainsha=%x", family, i, len(raw), len(plain), len(recipe), len(idx), st.Blocks, sha256.Sum256(raw), sha256.Sum256(plain))
			}
			for _, compress := range []bool{false, true} {
				for mode := 0; mode < 2; mode++ {
					t.Run(fmt.Sprintf("%t-%d", compress, mode), func(t *testing.T) {
						dir := t.TempDir()
						var prior int64
						for i, v := range vv {
							s, e := OpenStore(dir)
							must(e)
							if i == 0 {
								must(s.CreateBucket("b"))
							}
							put := func(k string, data []byte) {
								done := s.beginOp()
								ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
								if e == nil {
									_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
								}
								done()
								must(e)
							}
							k := fmt.Sprint(i)
							if mode == 0 {
								put(k, v.raw)
							} else {
								put(k+"-plain", v.plain)
								put(k+"-recipe", v.recipe)
								put(k+"-idx", v.idx)
							}
							must(s.Close())
							co := defaultCompactOptions()
							co.TargetBytes = 2 << 20
							co.MinBytes = 1
							co.PackSmall = true
							co.Compress = compress
							cr, e := compactStore(dir, co)
							must(e)
							s, e = OpenStore(dir)
							must(e)
							pack := int64(0)
							ps := s.packSnap()
							for _, p := range ps.packs {
								pack += p.size
							}
							if len(ps.packs) == 0 {
								t.Fatal("actual native packs required")
							}
							// Ensure every stored version remains fully replayable after each increment.
							for n, o := range vv[:i+1] {
								id := fmt.Sprint(n)
								read := func(key string, w []byte) []byte {
									_, sm, e := s.headServed("b", key)
									must(e)
									got, e := s.readServedRange(sm, 0, int64(len(w)))
									must(e)
									if !bytes.Equal(got, w) {
										t.Fatal("actual persisted content", key)
									}
									return got
								}
								if mode == 0 {
									read(id, o.raw)
								} else {
									pp := read(id+"-plain", o.plain)
									rr := read(id+"-recipe", o.recipe)
									read(id+"-idx", o.idx)
									var got bytes.Buffer
									must(hcLz4z3ReplayFrames(&got, rr, bytes.NewReader(pp), lim))
									if !bytes.Equal(got.Bytes(), o.raw) {
										t.Fatal("native exact original archive", id)
									}
								}
							}
							deep, e := s.Verify(true)
							must(e)
							if !deep.OK() {
								t.Fatal("exact native store deep", deep.Issues)
							}
							must(s.Close())
							logical, allocated, e := storage901(dir)
							must(e)
							t.Logf("archive901 family=%s compress=%t mode=%d version=%d storelogical=%d allocated=%d increment=%d packed=%d packs=%d newlypacked=%d", family, compress, mode, i, logical, allocated, allocated-prior, pack, len(ps.packs), cr.PacksWritten)
							prior = allocated
						}
					})
				}
			}
		})
	}
}
