package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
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

type stemSpan922 struct {
	lo, hi, header int
	starts         []int
	name           string
}
type stemView922 struct {
	gap, recipe []byte
	parts       [][]byte
}

func cpu922() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func stemSpans922(t *testing.T, raw []byte) []stemSpan922 {
	t.Helper()
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	var out []stemSpan922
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
		v := stemSpan922{name: filepath.Base(f.Name), lo: off + hl, hi: off + n, header: hl, starts: make([]int, N)}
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
func stemCanonical922(t *testing.T, raw []byte, logical bool) stemView922 {
	t.Helper()
	sp := stemSpans922(t, raw)
	v := stemView922{recipe: binary.AppendUvarint(nil, uint64(len(sp)))}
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
func stemReplay922(t *testing.T, v stemView922, logical bool) []byte {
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

type query922 struct {
	Source, Chunk              string
	X, Y, Block, Blocks, Bytes int
	SHA256                     string
}
type querySource922 struct {
	raw   []byte
	spans []stemSpan922
	view  stemView922
	index [][]byte
	names map[string]int
}
type queryExtent922 struct{ lo, hi, i int }

func decodePattern922(t *testing.T, cat []byte, q query922) []byte {
	t.Helper()
	var p bytes.Buffer
	z, e := repZSParse(bytes.NewReader(cat), &p, nil, repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: true})
	if e != nil || z.Stats.Frames != q.Blocks || p.Len() != q.Bytes {
		t.Fatal("actual native zstd pattern decode", e)
	}
	out := make([]byte, p.Len())
	src := p.Bytes()
	for off := 0; off < len(src); off += 32768 {
		for i := 0; i < 8192; i++ {
			for j := 0; j < 4; j++ {
				out[off+i*4+j] = src[off+j*8192+i]
			}
		}
	}
	w, e := hex.DecodeString(q.SHA256)
	hash := sha256.Sum256(out)
	if e != nil || !bytes.Equal(w, hash[:]) {
		t.Fatal("independent whole pattern identity", q.Source, q.X, q.Y, e)
	}
	return out
}
func TestBacklogStemQuery922(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	root := os.Getenv("ZEROS3_BACKLOG_922_ROOT")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	data := map[string]querySource922{}
	for _, name := range []string{"pos1-1.zspy", "pos5-1.zspy", "pos6-1.zspy"} {
		b, e := os.ReadFile(filepath.Join(root, "stem918-corpus", name))
		must(e)
		v := querySource922{raw: b, spans: stemSpans922(t, b), view: stemCanonical922(t, b, true), names: map[string]int{}}
		for j, sp := range v.spans {
			v.names[sp.name] = j
			var idx []byte
			offset := 0
			part := v.view.parts[j]
			for range sp.starts {
				idx = binary.LittleEndian.AppendUint32(idx, uint32(offset))
				n := int(binary.LittleEndian.Uint32(part[offset:]))
				offset += n + 4
			}
			if offset != len(part) {
				t.Fatal("canonical exact index")
			}
			idx = binary.LittleEndian.AppendUint32(idx, uint32(offset))
			v.index = append(v.index, idx)
		}
		data[name] = v
	}
	expected, e := os.ReadFile(filepath.Join(root, "stemquery922-study", "expected.json"))
	must(e)
	var queries []query922
	must(json.Unmarshal(expected, &queries))
	if len(queries) != 36 {
		t.Fatal("independent reference count")
	}
	dirs := [2]string{t.TempDir(), t.TempDir()}
	for mode, dir := range dirs {
		s, e := OpenStore(dir)
		must(e)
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
		for _, name := range []string{"pos1-1.zspy", "pos5-1.zspy", "pos6-1.zspy"} {
			v := data[name]
			if mode == 0 {
				put(name, v.raw)
			} else {
				put(name+"/gap", v.view.gap)
				put(name+"/recipe", v.view.recipe)
				for j, x := range v.view.parts {
					put(fmt.Sprintf("%s/part/%d", name, j), x)
					put(fmt.Sprintf("%s/index/%d", name, j), v.index[j])
				}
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
			t.Fatal("native pack proof")
		}
		s, e = OpenStore(dir)
		must(e)
		read := func(k string, n int) []byte {
			_, m, e := s.headServed("b", k)
			must(e)
			b, e := s.readServedRange(m, 0, int64(n))
			must(e)
			return b
		}
		for name, v := range data {
			if mode == 0 {
				if !bytes.Equal(read(name, len(v.raw)), v.raw) {
					t.Fatal("full original")
				}
			} else {
				got := stemView922{gap: read(name+"/gap", len(v.view.gap)), recipe: read(name+"/recipe", len(v.view.recipe))}
				for j, x := range v.view.parts {
					got.parts = append(got.parts, read(fmt.Sprintf("%s/part/%d", name, j), len(x)))
					if !bytes.Equal(read(fmt.Sprintf("%s/index/%d", name, j), len(v.index[j])), v.index[j]) {
						t.Fatal("exact index")
					}
				}
				if !bytes.Equal(stemReplay922(t, got, true), v.raw) {
					t.Fatal("full original")
				}
			}
		}
		vr, e := s.Verify(true)
		must(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		rr, e := s.reachabilityScan(false, nil)
		must(e)
		var packed int64
		for _, u := range s.packUsagesLive(rr.liveSet()) {
			packed += u.Size
		}
		t.Logf("store922 mode=%d packed=%d", mode, packed)
		must(s.Close())
	}
	for rep := 0; rep < 2; rep++ {
		for qi, q := range queries {
			v := data[q.Source]
			idx, ok := v.names[q.Chunk]
			if !ok {
				t.Fatal("chunk", q.Chunk, v.names)
			}
			sp := v.spans[idx]
			for j := 0; j < 4; j++ {
				mode := (rep + j + qi) % 4
				dir := dirs[0]
				if mode == 3 {
					dir = dirs[1]
				}
				s, e := OpenStore(dir)
				must(e)
				tr := &packTrace{}
				s.packTrace = tr
				read := func(key string, lo, hi int) []byte {
					_, m, e := s.headServed("b", key)
					must(e)
					b, e := s.readServedRange(m, int64(lo), int64(hi))
					must(e)
					if len(b) != hi-lo {
						t.Fatal("native range extent")
					}
					return b
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at, cpu := time.Now(), cpu922()
				var cat []byte
				if mode == 3 {
					key := fmt.Sprintf("%s/index/%d", q.Source, idx)
					index := read(key, 0, len(v.index[idx]))
					if !bytes.Equal(index, v.index[idx]) {
						t.Fatal("verified derived index")
					}
					lo := int(binary.LittleEndian.Uint32(index[q.Block*4:]))
					hi := int(binary.LittleEndian.Uint32(index[(q.Block+q.Blocks)*4:]))
					p := read(fmt.Sprintf("%s/part/%d", q.Source, idx), lo, hi)
					for n := 0; n < q.Blocks; n++ {
						if len(p) < 4 {
							t.Fatal("logical frame extent")
						}
						l := int(binary.LittleEndian.Uint32(p))
						if l < 4 || l > len(p)-4 {
							t.Fatal("frame length")
						}
						cat = append(cat, p[4:4+l]...)
						p = p[4+l:]
					}
					if len(p) != 0 {
						t.Fatal("trailing selected range")
					}
				} else {
					header := read(q.Source, sp.lo-sp.header, sp.lo)
					if !bytes.Equal(header, v.raw[sp.lo-sp.header:sp.lo]) {
						t.Fatal("verified source header")
					}
					starts := make([]int, len(sp.starts))
					for i := range starts {
						starts[i] = int(binary.LittleEndian.Uint32(header[16+4*i:]))
						if starts[i] != sp.starts[i] {
							t.Fatal("source offset")
						}
					}
					sorted := append([]int(nil), starts...)
					sort.Ints(sorted)
					ends := map[int]int{}
					for i, x := range sorted {
						e := sp.hi - (sp.lo - sp.header)
						if i+1 < len(sorted) {
							e = sorted[i+1]
						}
						ends[x] = e
					}
					req := make([]queryExtent922, q.Blocks)
					for i := range req {
						x := starts[q.Block+i]
						req[i] = queryExtent922{sp.lo - sp.header + x, sp.lo - sp.header + ends[x], i}
					}
					sort.Slice(req, func(i, j int) bool { return req[i].lo < req[j].lo })
					gap := 0
					if mode == 1 {
						gap = 4096
					} else if mode == 2 {
						gap = 32768
					}
					frames := make([][]byte, q.Blocks)
					for i := 0; i < len(req); {
						end := i + 1
						hi := req[i].hi
						if mode != 0 {
							for end < len(req) && req[end].lo-hi <= gap {
								hi = req[end].hi
								end++
							}
						}
						chunk := read(q.Source, req[i].lo, hi)
						for _, x := range req[i:end] {
							p := chunk[x.lo-req[i].lo : x.hi-req[i].lo]
							n := int(binary.LittleEndian.Uint32(p))
							if n != len(p)-4 {
								t.Fatal("actual exact physical frame")
							}
							frames[x.i] = p[4:]
						}
						i = end
					}
					for _, p := range frames {
						cat = append(cat, p...)
					}
				}
				readCPU := cpu922() - cpu
				readWall := time.Since(at)
				got := decodePattern922(t, cat, q)
				wall, spent := time.Since(at), cpu922()-cpu
				runtime.ReadMemStats(&b)
				s.packTrace = nil
				t.Logf("query922 mode=%d rep=%d source=%s x=%d y=%d bytes=%d sourceframes=%d stored=%d readats=%d readCPU=%s readWall=%s totalCPU=%s totalWall=%s alloc=%d", mode, rep, q.Source, q.X, q.Y, len(got), len(cat), tr.StoredBytes.Load(), tr.ReadAts.Load(), readCPU, readWall, spent, wall, b.TotalAlloc-a.TotalAlloc)
				must(s.Close())
			}
		}
	}
}
