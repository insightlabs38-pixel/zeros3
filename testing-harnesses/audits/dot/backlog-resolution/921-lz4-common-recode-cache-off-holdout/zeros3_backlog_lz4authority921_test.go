package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

type seek921Row struct {
	o, e, p, n, r, z int
	sha              [32]byte
}
type seek921Index struct {
	header, footer []byte
	rows           []seek921Row
	full           [32]byte
	total          int
}

func seek921CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func seek921Block(recipe, p []byte, d hcLz4z3_descriptor, lim hcLz4z3Limits) ([]byte, error) {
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
func seek921Build(t *testing.T, raw, plain, recipe []byte, lim hcLz4z3Limits) seek921Index {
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
	x := seek921Index{header: bytes.Clone(header), full: sha256.Sum256(raw), total: len(raw)}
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
		got, e := seek921Block(recipe[rs:r.i], plain[po:po+int(n)], d, lim)
		must(e)
		if !bytes.Equal(got, raw[at:at+z]) {
			t.Fatal("exact native block")
		}
		x.rows = append(x.rows, seek921Row{at, at + z, po, int(n), rs, r.i - rs, sha256.Sum256(got)})
		at += z
		po += int(n)
	}
	if po != len(plain) || binary.LittleEndian.Uint32(raw[at:]) != 0 {
		t.Fatal("complete frame geometry")
	}
	x.footer = bytes.Clone(raw[at:])
	return x
}
func (x seek921Index) wire() []byte {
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

func TestBacklogLZ4Authority921(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := os.Getenv("ZEROS3_BACKLOG_921_ROOT")
	lim := hcLz4z3Limits{}.norm()
	type version struct{ raw, plain, recipe, index []byte }
	for _, fam := range []string{"go", "elf"} {
		t.Run(fam, func(t *testing.T) {
			var versions []version
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			for i := 0; i < 3; i++ {
				raw, e := os.ReadFile(filepath.Join(root, "lz4archive901-frames", fmt.Sprintf("%s-%d.lz4", fam, i)))
				must(e)
				p, r, _, e := hcLz4z3AnalyzeFrames(raw, lim)
				must(e)
				x := seek921Build(t, raw, p, r, lim)
				versions = append(versions, version{raw, p, r, x.wire()})
			}
			for _, mode := range []string{"raw", "canonical"} {
				for _, optimize := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s-%t", mode, optimize), func(t *testing.T) {
						dir := t.TempDir()
						s, e := OpenStore(dir)
						must(e)
						defer func() { s.Close() }()
						must(s.CreateBucket("b"))
						must(s.ensureFeature(agFeature))
						put := func(k string, b []byte) {
							done := s.beginOp()
							ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
							if e == nil {
								_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
							}
							done()
							must(e)
						}
						for i, v := range versions {
							key := fmt.Sprintf("release/%02d", i)
							if mode == "raw" {
								put(key, v.raw)
							} else {
								put(key, v.plain)
								put(fmt.Sprintf("recipe/%02d", i), v.recipe)
								put(fmt.Sprintf("index/%02d", i), v.index)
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
							t.Fatal("common explicit native recompress proof")
						}
						s, e = OpenStore(dir)
						must(e)
						_, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, archiveMinBenefit, 0)
						must(e)
						inventory := func(stage string) {
							rr, e := s.reachabilityScan(false, nil)
							must(e)
							if !rr.OK() {
								t.Fatal(rr.Issues)
							}
							var packed int64
							var records int
							for _, u := range s.packUsagesLive(rr.liveSet()) {
								packed += u.Size
								records += u.Records
							}
							var logical, allocated, cacheLogical, cacheAllocated int64
							must(filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
								if e != nil {
									return e
								}
								if d.Type().IsRegular() {
									f, e := d.Info()
									if e != nil {
										return e
									}
									logical += f.Size()
									allocated += f.Sys().(*syscall.Stat_t).Blocks * 512
									rel, e := filepath.Rel(dir, path)
									if e != nil {
										return e
									}
									if strings.HasPrefix(rel, rgPlanCacheDir+string(os.PathSeparator)) {
										cacheLogical += f.Size()
										cacheAllocated += f.Sys().(*syscall.Stat_t).Blocks * 512
									}
								}
								return nil
							}))
							t.Logf("authority921 family=%s mode=%s optimize=%t stage=%s logical=%d physical=%d packed=%d records=%d packs=%d cacheLogical=%d cacheAllocated=%d durableExPlanCache=%d", fam, mode, optimize, stage, logical, allocated, packed, records, len(s.packSnap().packs), cacheLogical, cacheAllocated, allocated-cacheAllocated)
						}
						read := func(k string, b []byte) []byte {
							_, sm, e := s.headServed("b", k)
							must(e)
							got, e := s.readServedRange(sm, 0, int64(len(b)))
							must(e)
							if !bytes.Equal(got, b) {
								t.Fatal("exact source component", k)
							}
							return got
						}
						check := func(stage string) {
							for i, v := range versions {
								key := fmt.Sprintf("release/%02d", i)
								runtime.GC()
								var a, b runtime.MemStats
								runtime.ReadMemStats(&a)
								at, cpu := time.Now(), seek921CPU()
								tr := &packTrace{}
								s.packTrace = tr
								if mode == "raw" {
									read(key, v.raw)
								} else {
									p := read(key, v.plain)
									r := read(fmt.Sprintf("recipe/%02d", i), v.recipe)
									read(fmt.Sprintf("index/%02d", i), v.index)
									var out bytes.Buffer
									must(hcLz4z3ReplayFrames(&out, r, bytes.NewReader(p), lim))
									if !bytes.Equal(out.Bytes(), v.raw) {
										t.Fatal("exact original producer frame", i)
									}
								}
								s.packTrace = nil
								wall, spent := time.Since(at), seek921CPU()-cpu
								runtime.ReadMemStats(&b)
								t.Logf("read921 family=%s mode=%s optimize=%t stage=%s version=%d cpu=%s wall=%s alloc=%d", fam, mode, optimize, stage, i, spent, wall, b.TotalAlloc-a.TotalAlloc)
								_, sm, e := s.headServed("b", key)
								must(e)
								body := v.raw
								if mode == "canonical" {
									body = v.plain
								}
								for trial := 0; trial < 16; trial++ {
									off := (trial*39217 + 13) % (len(body) - 4096)
									got, e := s.readServedRange(sm, int64(off), int64(off+4096))
									must(e)
									if !bytes.Equal(got, body[off:off+4096]) {
										t.Fatal("exact native range", key, trial)
									}
								}
							}
							deep, e := s.Verify(true)
							must(e)
							if !deep.OK() {
								t.Fatal(deep.Issues)
							}
						}
						check("baseline")
						inventory("baseline")
						if optimize {
							at, cpu := time.Now(), seek921CPU()
							r, e := s.AuthorityOptimize(t.Context(), OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: "release/", Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, Workers: 2, MaxDepth: 2, MaxBases: 1, Candidates: 2, MinSaving: .005, ReserveFreeBytes: 128 << 20}, Profile: "archive", Algorithm: "global", FastReencode: true, noPlanCache: true})
							must(e)
							if r.Failed != 0 {
								t.Fatal("native optimizer failed", r.Failed)
							}
							t.Logf("plan921 family=%s mode=%s options=%d applied=%d retired=%d written=%d cpu=%s wall=%s", fam, mode, r.Options, r.Applied, r.Retired, r.Written, seek921CPU()-cpu, time.Since(at))
							for i, v := range versions {
								b := v.raw
								if mode == "canonical" {
									b = v.plain
								}
								rec, e := s.authLoad(sha256.Sum256(b))
								must(e)
								if rec != nil {
									t.Logf("root921 family=%s mode=%s version=%d form=%v depth=%d", fam, mode, i, rec.Form, rec.Depth)
								}
							}
						}
						at, cpu := time.Now(), seek921CPU()
						_, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, archiveMinBenefit, 0)
						must(e)
						t.Logf("finish921 family=%s mode=%s optimize=%t cpu=%s wall=%s", fam, mode, optimize, seek921CPU()-cpu, time.Since(at))
						must(s.Close())
						s, e = OpenStore(dir)
						must(e)
						check("final")
						inventory("final")
					})
				}
			}
		})
	}
}
