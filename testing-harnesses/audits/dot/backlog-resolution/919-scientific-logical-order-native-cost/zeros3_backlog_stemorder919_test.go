package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

type stemSpan919 struct {
	lo, hi, header int
	starts         []int
}
type stemView919 struct {
	gap, recipe []byte
	parts       [][]byte
}

func cpu919() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func stemSpans919(t *testing.T, raw []byte) []stemSpan919 {
	t.Helper()
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	var out []stemSpan919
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
		v := stemSpan919{lo: off + hl, hi: off + n, header: hl, starts: make([]int, N)}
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
func stemCanonical919(t *testing.T, raw []byte, logical bool) stemView919 {
	t.Helper()
	sp := stemSpans919(t, raw)
	v := stemView919{recipe: binary.AppendUvarint(nil, uint64(len(sp)))}
	prev := 0
	for _, s := range sp {
		if s.lo < prev || s.hi < s.lo {
			t.Fatal("overlap")
		}
		g := raw[prev:s.lo]
		v.gap = append(v.gap, g...)
		v.recipe = binary.AppendUvarint(v.recipe, uint64(len(g)))
		v.recipe = binary.AppendUvarint(v.recipe, uint64(s.header))
		v.recipe = binary.AppendUvarint(v.recipe, uint64(s.hi-s.lo))
		if logical {
			var a []byte
			start := s.lo - s.header
			for _, x := range s.starts {
				off := start + x
				n := int(binary.LittleEndian.Uint32(raw[off:]))
				a = append(a, raw[off:off+4+n]...)
			}
			v.parts = append(v.parts, a)
		} else {
			v.parts = append(v.parts, bytes.Clone(raw[s.lo:s.hi]))
		}
		prev = s.hi
	}
	v.gap = append(v.gap, raw[prev:]...)
	id := sha256.Sum256(raw)
	v.recipe = append(v.recipe, id[:]...)
	return v
}
func stemReplay919(t *testing.T, v stemView919, logical bool) []byte {
	t.Helper()
	r := v.recipe
	read := func() int {
		n, k := binary.Uvarint(r)
		if k <= 0 || n > 1<<28 {
			t.Fatal("recipe bound")
		}
		r = r[k:]
		return int(n)
	}
	n := read()
	if n != len(v.parts) || n != 4 {
		t.Fatal("recipe count")
	}
	gi := 0
	var out []byte
	for i := range n {
		g, h, b := read(), read(), read()
		if g < h || gi > len(v.gap)-g || len(v.parts[i]) != b {
			t.Fatal("recipe extent")
		}
		out = append(out, v.gap[gi:gi+g]...)
		gi += g
		if !logical {
			out = append(out, v.parts[i]...)
			continue
		}
		hdr := out[len(out)-h:]
		if h < 16 || (h-16)%4 != 0 {
			t.Fatal("header")
		}
		N := (h - 16) / 4
		in := v.parts[i]
		body := make([]byte, b)
		cursor := 0
		var spans [][2]int
		for j := range N {
			if cursor > len(in)-4 {
				t.Fatal("missing block")
			}
			size := int(binary.LittleEndian.Uint32(in[cursor:]))
			if size <= 0 || size > 32768 || cursor+4+size > len(in) {
				t.Fatal("exact frame")
			}
			a := int(binary.LittleEndian.Uint32(hdr[16+4*j:])) - h
			if a < 0 || a > len(body)-(4+size) {
				t.Fatal("output extent")
			}
			copy(body[a:a+4+size], in[cursor:cursor+4+size])
			spans = append(spans, [2]int{a, a + 4 + size})
			cursor += 4 + size
		}
		sort.Slice(spans, func(i, j int) bool { return spans[i][0] < spans[j][0] })
		k := 0
		for _, s := range spans {
			if s[0] != k {
				t.Fatal("non-tiling output")
			}
			k = s[1]
		}
		if k != len(body) || cursor != len(in) {
			t.Fatal("unconsumed frame")
		}
		out = append(out, body...)
	}
	out = append(out, v.gap[gi:]...)
	hash := sha256.Sum256(out)
	if len(r) != 32 || !bytes.Equal(r, hash[:]) {
		t.Fatal("exact original ZIP SHA")
	}
	return out
}
func TestBacklogStemOrder919(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := os.Getenv("ZEROS3_BACKLOG_919_ROOT")
	var raw [][]byte
	for _, n := range []string{"pos1-1.zspy", "pos5-1.zspy", "pos6-1.zspy"} {
		b, e := os.ReadFile(filepath.Join(root, "stem918-corpus", n))
		if e != nil {
			t.Fatal(e)
		}
		raw = append(raw, b)
	}
	for mode := 0; mode < 3; mode++ {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			must(s.CreateBucket("b"))
			views := make([]stemView919, len(raw))
			put := func(k string, b []byte) {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				must(e)
			}
			for i, b := range raw {
				key := fmt.Sprint(i)
				if mode == 0 {
					put(key, b)
				} else {
					v := stemCanonical919(t, b, mode == 2)
					if !bytes.Equal(stemReplay919(t, v, mode == 2), b) {
						t.Fatal("acquisition exact")
					}
					put(key+"/gap", v.gap)
					put(key+"/recipe", v.recipe)
					for j, x := range v.parts {
						put(fmt.Sprintf("%s/part/%d", key, j), x)
					}
					views[i] = v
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
			rr, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true})
			must(e)
			if !rr.LiveSetOK {
				t.Fatal("native recompress proof")
			}
			s, e = OpenStore(dir)
			must(e)
			reach, e := s.reachabilityScan(false, nil)
			must(e)
			if !reach.OK() {
				t.Fatal(reach.Issues)
			}
			var packed int64
			var n, c int
			for _, u := range s.packUsagesLive(reach.liveSet()) {
				packed += u.Size
				n += u.Records
				c += u.CompressedRecs
			}
			var logical, allocated int64
			must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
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
				}
				return nil
			}))
			t.Logf("store919 mode=%d logical=%d allocated=%d packed=%d records=%d compressed=%d packs=%d", mode, logical, allocated, packed, n, c, len(s.packSnap().packs))
			read := func(k string, n int) []byte {
				_, sm, e := s.headServed("b", k)
				must(e)
				b, e := s.readServedRange(sm, 0, int64(n))
				must(e)
				if len(b) != n {
					t.Fatal("native exact extent")
				}
				return b
			}
			for i, b := range raw {
				for rep := 0; rep < 3; rep++ {
					runtime.GC()
					tr := &packTrace{}
					s.packTrace = tr
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), cpu919()
					k := fmt.Sprint(i)
					var got []byte
					if mode == 0 {
						got = read(k, len(b))
					} else {
						v := views[i]
						gotv := stemView919{gap: read(k+"/gap", len(v.gap)), recipe: read(k+"/recipe", len(v.recipe))}
						for j, p := range v.parts {
							gotv.parts = append(gotv.parts, read(fmt.Sprintf("%s/part/%d", k, j), len(p)))
						}
						got = stemReplay919(t, gotv, mode == 2)
					}
					wall, spent := time.Since(at), cpu919()-cpu
					runtime.ReadMemStats(&z)
					s.packTrace = nil
					if !bytes.Equal(got, b) {
						t.Fatal("whole original source")
					}
					zr, e := zip.NewReader(bytes.NewReader(got), int64(len(got)))
					must(e)
					for _, f := range zr.File {
						r, e := f.Open()
						must(e)
						_, e = io.Copy(io.Discard, r)
						must(e)
						must(r.Close())
					}
					t.Logf("read919 mode=%d version=%d rep=%d cpu=%s wall=%s alloc=%d stored=%d calls=%d", mode, i, rep, spent, wall, z.TotalAlloc-a.TotalAlloc, tr.StoredBytes.Load(), tr.ReadAts.Load())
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
