package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

type stemSpan920 struct {
	lo, hi, header int
	starts         []int
}
type stemView920 struct {
	gap, recipe []byte
	parts       [][]byte
}

func cpu920() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func stemSpans920(t *testing.T, raw []byte) []stemSpan920 {
	t.Helper()
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	var out []stemSpan920
	for _, f := range z.File {
		if !strings.Contains(f.Name, "/data/") || f.UncompressedSize64 <= 1024 {
			continue
		}
		o, e := f.DataOffset()
		if e != nil {
			t.Fatal(e)
		}
		if f.Method != zip.Store || f.CompressedSize64 != f.UncompressedSize64 {
			t.Fatal("actual stored Blosc entry")
		}
		off, n := int(o), int(f.CompressedSize64)
		if off < 0 || n < 16 || off > len(raw)-n {
			t.Fatal("exact ZIP extent")
		}
		p := raw[off : off+n]
		if p[0] != 2 || p[1] != 1 || p[2] != 0x91 || p[3] != 4 || binary.LittleEndian.Uint32(p[8:]) != 32768 || int(binary.LittleEndian.Uint32(p[12:])) != n {
			t.Fatal("actual Blosc1 geometry")
		}
		logical := int(binary.LittleEndian.Uint32(p[4:]))
		if logical <= 0 || logical > 128<<20 || logical%32768 != 0 {
			t.Fatal("actual block count")
		}
		N := logical / 32768
		hl := 16 + 4*N
		if hl >= n {
			t.Fatal("offset table")
		}
		v := stemSpan920{lo: off + hl, hi: off + n, header: hl, starts: make([]int, N)}
		type extent struct{ lo, hi int }
		all := make([]extent, N)
		for i := range N {
			s := int(binary.LittleEndian.Uint32(p[16+i*4:]))
			if s < hl || s > n-4 {
				t.Fatal("block start")
			}
			z := int(binary.LittleEndian.Uint32(p[s:]))
			if z < 4 || z > 32768 || s+4+z > n || !bytes.Equal(p[s+4:s+8], []byte{0x28, 0xb5, 0x2f, 0xfd}) {
				t.Fatal("actual exact zstd extent")
			}
			v.starts[i] = s
			all[i] = extent{s, s + 4 + z}
		}
		sort.Slice(all, func(i, j int) bool { return all[i].lo < all[j].lo })
		cursor := hl
		for _, x := range all {
			if x.lo != cursor {
				t.Fatal("physical tiling")
			}
			cursor = x.hi
		}
		if cursor != n {
			t.Fatal("complete tile")
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].lo < out[j].lo })
	if len(out) != 4 {
		t.Fatal("actual four chunks", len(out))
	}
	return out
}

type stemReplay920Data struct{ raw, plain, unshuffle, model, units, explicit, eunits []byte }

func stemShuffle920(p []byte, decode bool) []byte {
	if len(p)%32768 != 0 {
		panic("fixed healthy source geometry")
	}
	out := make([]byte, len(p))
	for off := 0; off < len(p); off += 32768 {
		for i := 0; i < 8192; i++ {
			for j := 0; j < 4; j++ {
				if decode {
					out[off+i*4+j] = p[off+j*8192+i]
				} else {
					out[off+j*8192+i] = p[off+i*4+j]
				}
			}
		}
	}
	return out
}
func TestBacklogStemZstd920(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := os.Getenv("ZEROS3_BACKLOG_920_ROOT")
	limit := repZstdLimits()
	var data []stemReplay920Data
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, name := range []string{"pos1-1.zspy", "pos5-1.zspy", "pos6-1.zspy"} {
		raw, e := os.ReadFile(filepath.Join(root, "stem918-corpus", name))
		must(e)
		spans := stemSpans920(t, raw)
		var cat []byte
		frames := 0
		for _, sp := range spans {
			// Fixed coordinates sampled across complete chunk, no compression-dependent selection.
			for j := 0; j < 32; j++ {
				i := j * (len(sp.starts) - 1) / 31
				o := sp.lo - sp.header + sp.starts[i]
				n := int(binary.LittleEndian.Uint32(raw[o:]))
				cat = append(cat, raw[o+4:o+4+n]...)
				frames++
			}
		}
		v := stemReplay920Data{raw: cat}
		for _, explicit := range []bool{false, true} {
			runtime.GC()
			at, cpu := time.Now(), cpu920()
			var p, u bytes.Buffer
			z, e := repZSParse(bytes.NewReader(cat), &p, &u, repZSOptions{repZSLimits: limit, NoSeqModel: explicit})
			must(e)
			if z.Stats.Frames != frames || p.Len() != frames*32768 {
				t.Fatal("actual native independent zstd geometry", z.Stats.Frames, p.Len(), frames)
			}
			wall, spent := time.Since(at), cpu920()-cpu
			var out bytes.Buffer
			_, e = repZSReplay(&out, z.Raw, bytes.NewReader(u.Bytes()), bytes.NewReader(p.Bytes()), limit)
			must(e)
			if !bytes.Equal(out.Bytes(), cat) {
				t.Fatal("every sampled original compressed frame")
			}
			if !explicit {
				v.plain = p.Bytes()
				v.model = z.Raw
				v.units = u.Bytes()
				v.unshuffle = stemShuffle920(v.plain, true)
				if !bytes.Equal(stemShuffle920(v.unshuffle, false), v.plain) {
					t.Fatal("exact byte-plane inversion")
				}
			} else {
				if !bytes.Equal(v.plain, p.Bytes()) {
					t.Fatal("native plaintext mismatch")
				}
				v.explicit = z.Raw
				v.eunits = u.Bytes()
			}
			t.Logf("source920 name=%s frames=%d explicit=%t raw=%d plain=%d skeleton=%d units=%d fallback=%d parseCPU=%s parseWall=%s rawSHA=%x plainSHA=%x", name, frames, explicit, len(cat), p.Len(), len(z.Raw), u.Len(), z.Stats.FallbackBytes, spent, wall, sha256.Sum256(cat), sha256.Sum256(p.Bytes()))
		}
		data = append(data, v)
	}
	for mode := 0; mode < 4; mode++ {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer func() { s.Close() }()
			must(s.CreateBucket("b"))
			put := func(k string, b []byte) {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				must(e)
			}
			components := func(v stemReplay920Data) ([]byte, []byte, []byte) {
				switch mode {
				case 1:
					return v.plain, v.model, v.units
				case 2:
					return v.plain, v.explicit, v.eunits
				case 3:
					return v.unshuffle, v.model, v.units
				}
				return v.raw, nil, nil
			}
			for i, v := range data {
				k := fmt.Sprint(i)
				p, r, u := components(v)
				put(k+"/data", p)
				if mode != 0 {
					put(k+"/skel", r)
					put(k+"/units", u)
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
				t.Fatal("native recode proof")
			}
			s, e = OpenStore(dir)
			must(e)
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			var bytesStored int64
			var records int
			for _, u := range s.packUsagesLive(rr.liveSet()) {
				bytesStored += u.Size
				records += u.Records
			}
			var logical, allocated int64
			must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.Type().IsRegular() {
					st, e := d.Info()
					if e != nil {
						return e
					}
					logical += st.Size()
					allocated += st.Sys().(*syscall.Stat_t).Blocks * 512
				}
				return nil
			}))
			t.Logf("store920 mode=%d packbytes=%d logical=%d allocated=%d records=%d", mode, bytesStored, logical, allocated, records)
			read := func(k string, w []byte) []byte {
				_, sm, e := s.headServed("b", k)
				must(e)
				b, e := s.readServedRange(sm, 0, int64(len(w)))
				must(e)
				if !bytes.Equal(b, w) {
					t.Fatal("native component identity", k)
				}
				return b
			}
			for i, v := range data {
				for rep := 0; rep < 3; rep++ {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), cpu920()
					tr := &packTrace{}
					s.packTrace = tr
					k := fmt.Sprint(i)
					p, r, u := components(v)
					p = read(k+"/data", p)
					var raw []byte
					if mode == 0 {
						raw = p
					} else {
						r = read(k+"/skel", r)
						u = read(k+"/units", u)
						if mode == 3 {
							p = stemShuffle920(p, false)
						}
						var out bytes.Buffer
						_, e := repZSReplay(&out, r, bytes.NewReader(u), bytes.NewReader(p), limit)
						must(e)
						raw = out.Bytes()
					}
					wall, spent := time.Since(at), cpu920()-cpu
					runtime.ReadMemStats(&b)
					s.packTrace = nil
					if !bytes.Equal(raw, v.raw) {
						t.Fatal("exact all sampled native original frames")
					}
					t.Logf("read920 mode=%d ver=%d rep=%d cpu=%s wall=%s alloc=%d stored=%d calls=%d", mode, i, rep, spent, wall, b.TotalAlloc-a.TotalAlloc, tr.StoredBytes.Load(), tr.ReadAts.Load())
				}
			}
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
