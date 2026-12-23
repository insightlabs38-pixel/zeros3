package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"io"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

const hist125Versions = 12
const hist125Window = 4 << 20

type hist125Body []byte

func (b hist125Body) Size() int64                             { return int64(len(b)) }
func (b hist125Body) ReadAt(p []byte, off int64) (int, error) { return dwDcore_mem(b).ReadAt(p, off) }

type hist125Edit struct {
	off     int
	payload []byte
}

func hist125Edits(src, extra []byte) [][]hist125Edit {
	ret := make([][]hist125Edit, hist125Versions)
	for off := 0; off < len(src); off += hist125Window {
		sz := min(hist125Window, len(src)-off)
		for v := range ret {
			n := min(1024, sz/(hist125Versions*3))
			if n < 1 {
				panic("window too short")
			}
			at := (v+1)*sz/(hist125Versions+1) - n/2
			lit := ((off/hist125Window)*13499 + v*1543) % (len(extra) - n)
			ret[v] = append(ret[v], hist125Edit{off + at, extra[lit : lit+n]})
		}
	}
	return ret
}
func hist125Apply(dst []byte, off int, edits [][]hist125Edit) {
	for _, v := range edits {
		for _, e := range v {
			lo, hi := max(off, e.off), min(off+len(dst), e.off+len(e.payload))
			if lo < hi {
				copy(dst[lo-off:hi-off], e.payload[lo-e.off:hi-e.off])
			}
		}
	}
}
func hist125RunFrame(t *testing.T, h *jhBlock, m int, base []byte, a, b int64) []byte {
	t.Helper()
	pr, e := h.frame(m, a, b, 0)
	if e != nil {
		t.Fatal(e)
	}
	out := make([]byte, b-a)
	var x authExecState
	n, e := x.run(pr, []authBody{hist125Body(base)}, out, a)
	if e != nil || n != len(out) {
		t.Fatalf("native composed frame %d %v", n, e)
	}
	return out
}
func TestBacklogHistory125(t *testing.T) {
	src, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_BASE"))
	if e != nil {
		t.Fatal(e)
	}
	extra, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_EDITS"))
	if e != nil {
		t.Fatal(e)
	}
	if len(src) <= 32<<20 || len(extra) < 1<<20 {
		t.Fatal("actual base or edit source too small")
	}
	edits := hist125Edits(src, extra)
	root := sha256.Sum256(src)
	t.Logf("root=%x source=%d edits_per_version=%d donor=%x", root, len(src), len(edits[0]), sha256.Sum256(extra))
	wp := authWParams(2, int64(len(src)))
	wp.Coded = true
	wp.Locality = rgDefaultLocality
	base := dwDcore_mem(src)
	at, cpu := time.Now(), heat93CPU()
	idx, e := dwDcoreBuildWIndex(base, int64(len(src)), wp.Anchor, wp.Workers, &root)
	if e != nil {
		t.Fatal(e)
	}
	indexCPU := heat93CPU() - cpu
	t.Logf("native WDX index CPU=%s wall=%s", indexCPU, time.Since(at))
	var nativeBytes, nativeReadBytes int64
	var nativeEncode, nativeVerify, nativeRange time.Duration
	sums := make([][32]byte, hist125Versions)
	for v := 0; v < hist125Versions; v++ {
		b := bytes.Clone(src)
		hist125Apply(b, 0, edits[:v+1])
		sums[v] = sha256.Sum256(b)
		var w bytes.Buffer
		at, cpu = time.Now(), heat93CPU()
		_, e := dwDcoreWEncode(&w, dwDcore_mem(b), int64(len(b)), base, int64(len(src)), idx, wp)
		if e != nil {
			t.Fatal(e)
		}
		nc := heat93CPU() - cpu
		nativeEncode += nc
		rec, e := dwDcoreOpenWRecord(bytes.NewReader(w.Bytes()), int64(w.Len()))
		if e != nil {
			t.Fatal(e)
		}
		at, cpu = time.Now(), heat93CPU()
		out := sha256.New()
		_, e = rec.Decode(out, base, wp)
		if e != nil || !bytes.Equal(out.Sum(nil), sums[v][:]) {
			t.Fatalf("whole WDX identity %v", e)
		}
		vc := heat93CPU() - cpu
		nativeVerify += vc
		rng := rand.New(rand.NewPCG(125, uint64(v+1)))
		at, cpu = time.Now(), heat93CPU()
		for k := 0; k < 16; k++ {
			off := rng.Int64N(int64(len(b)) - 4096 + 1)
			if k < 4 {
				off = int64((k+1)*hist125Window) - 2048
			}
			p, st, e := rec.DecodeRange(base, wp, off, 4096)
			if e != nil || !bytes.Equal(p, b[off:off+4096]) {
				t.Fatalf("native WDX range %v", e)
			}
			nativeReadBytes += st.BaseReadBytes
		}
		nativeRange += heat93CPU() - cpu
		nativeBytes += int64(w.Len())
		t.Logf("native v=%d envelope=%d encodeCPU=%s verifyCPU=%s sha=%x", v+1, w.Len(), nc, vc, sums[v])
	}
	// Store serialized native bounded joint blocks over successive windows, and
	// a compact ordered root/whole-version/blocks/window-digest directory.
	var blobs [][]byte
	var jsums [][32]byte
	var jointBytes, starGroupBytes, starSingleBytes int64
	var jointEncode, jointVerify, jointRange time.Duration
	full := make([]hash.Hash, hist125Versions)
	for i := range full {
		full[i] = sha256.New()
	}
	recipe := []byte("JH125")
	recipe = binary.AppendUvarint(recipe, uint64(len(src)))
	recipe = binary.AppendUvarint(recipe, hist125Window)
	recipe = append(recipe, root[:]...)
	recipe = binary.AppendUvarint(recipe, hist125Versions)
	for _, sum := range sums {
		recipe = append(recipe, sum[:]...)
	}
	recipe = binary.AppendUvarint(recipe, uint64((len(src)+hist125Window-1)/hist125Window))
	prm := dwDcoreLocalParams([]int{rgDefaultLocality})
	for off := 0; off < len(src); off += hist125Window {
		bw := src[off:min(off+hist125Window, len(src))]
		bs := sha256.Sum256(bw)
		prev := bw
		var ms, star []jhEdit
		rootIndex, e := dwDcoreBuildIndex([][]byte{bw}, prm)
		if e != nil {
			t.Fatal(e)
		}
		at, cpu = time.Now(), heat93CPU()
		for v := 0; v < hist125Versions; v++ {
			next := bytes.Clone(prev)
			hist125Apply(next, off, edits[v:v+1])
			ix, e := dwDcoreBuildIndex([][]byte{prev}, prm)
			if e != nil {
				t.Fatal(e)
			}
			ops := ix.MatchLocal(next, rgDefaultLocality)
			ms = append(ms, jhEdit{sha256.Sum256(next), int64(len(next)), v, ops})
			star = append(star, jhEdit{sha256.Sum256(next), int64(len(next)), 0, rootIndex.MatchLocal(next, rgDefaultLocality)})
			prev = next
		}
		blob := jhEncode([]xdBaseRef{{bs, int64(len(bw))}}, ms, false)
		if len(blob) == 0 {
			t.Fatal("native bounded joint block rejected")
		}
		jointEncode += heat93CPU() - cpu // includes matching comparison star in this diagnostic run
		// The two comparison arms hold exactly the same target member states.
		stblob := jhEncode([]xdBaseRef{{bs, int64(len(bw))}}, star, false)
		if len(stblob) == 0 {
			t.Fatal("star group rejected")
		}
		starGroupBytes += int64(len(stblob))
		for i, m := range star {
			single := jhEncode([]xdBaseRef{{bs, int64(len(bw))}}, []jhEdit{m}, false)
			if len(single) == 0 {
				t.Fatal("single star rejected")
			}
			starSingleBytes += int64(len(single))
			for _, z := range []struct {
				blob []byte
				idx  int
			}{{single, 0}, {stblob, i}} {
				h, e := jhOpen(z.blob)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = h.path(z.idx); e != nil {
					t.Fatal(e)
				}
				hh := sha256.New()
				for a := int64(0); a < m.size; a += jhFrameSpan {
					hh.Write(hist125RunFrame(t, h, z.idx, bw, a, min(a+jhFrameSpan, m.size)))
				}
				if !bytes.Equal(hh.Sum(nil), m.sha[:]) {
					t.Fatal("star arm whole digest")
				}
			}
		}
		bsig := sha256.Sum256(blob)
		blobs = append(blobs, blob)
		jsums = append(jsums, bsig)
		jointBytes += int64(len(blob))
		recipe = append(recipe, bsig[:]...)
		for _, m := range ms {
			recipe = append(recipe, m.sha[:]...)
		}
		h, e := jhOpen(blob)
		if e != nil {
			t.Fatal(e)
		}
		at, cpu = time.Now(), heat93CPU()
		for v, m := range ms {
			i := h.find(m.sha, m.size)
			if i != v {
				t.Fatal("member identity")
			}
			if _, e = h.path(i); e != nil {
				t.Fatal(e)
			}
			hh := sha256.New()
			for a := int64(0); a < m.size; a += jhFrameSpan {
				p := hist125RunFrame(t, h, i, bw, a, min(a+jhFrameSpan, m.size))
				hh.Write(p)
				full[v].Write(p)
			}
			if !bytes.Equal(hh.Sum(nil), m.sha[:]) {
				t.Fatal("joint window full digest")
			}
		}
		jointVerify += heat93CPU() - cpu
		t.Logf("joint window=%d size=%d block=%d members=%d", off/hist125Window, len(bw), len(blob), len(ms))
	}
	for v := range full {
		if !bytes.Equal(full[v].Sum(nil), sums[v][:]) {
			t.Fatal("joint full object digest")
		}
	}
	// Independent recipe decode verifies every block hash and picks by full
	// window digest, then executes only needed native 32KiB frames.
	d := recipe[5:]
	get := func() int {
		v, n := binary.Uvarint(d)
		if n <= 0 {
			t.Fatal("recipe")
		}
		d = d[n:]
		return int(v)
	}
	if get() != len(src) || get() != hist125Window || !bytes.Equal(d[:32], root[:]) {
		t.Fatal("directory root")
	}
	d = d[32:]
	if get() != hist125Versions {
		t.Fatal("directory versions")
	}
	for _, h := range sums {
		if !bytes.Equal(h[:], d[:32]) {
			t.Fatal("directory whole")
		}
		d = d[32:]
	}
	if get() != len(blobs) {
		t.Fatal("directory windows")
	}
	winDigests := make([][][32]byte, len(blobs))
	for i, bb := range blobs {
		h := sha256.Sum256(bb)
		if h != jsums[i] || !bytes.Equal(h[:], d[:32]) {
			t.Fatal("directory block hash")
		}
		d = d[32:]
		for range hist125Versions {
			var v [32]byte
			copy(v[:], d[:32])
			d = d[32:]
			winDigests[i] = append(winDigests[i], v)
		}
	}
	if len(d) != 0 {
		t.Fatal("directory trailing")
	}
	for v := 0; v < hist125Versions; v++ {
		rng := rand.New(rand.NewPCG(125, uint64(v+1)))
		at, cpu = time.Now(), heat93CPU()
		for k := 0; k < 16; k++ {
			off := rng.Int64N(int64(len(src)) - 4096 + 1)
			if k < 4 {
				off = int64((k+1)*hist125Window) - 2048
			}
			want := bytes.Clone(src[off : off+4096])
			hist125Apply(want, int(off), edits[:v+1])
			var got []byte
			for pos, end := off, off+4096; pos < end; {
				wi := int(pos / hist125Window)
				wo := int64(wi * hist125Window)
				bw := src[wo:min(wo+hist125Window, int64(len(src)))]
				h, e := jhOpen(blobs[wi])
				if e != nil {
					t.Fatal(e)
				}
				sha := winDigests[wi][v]
				m := h.find(sha, int64(len(bw)))
				if m < 0 {
					t.Fatal("joint range member")
				}
				if _, e = h.path(m); e != nil {
					t.Fatal(e)
				}
				a := pos - wo
				stop := min(end-wo, int64(len(bw)), (a/jhFrameSpan+1)*jhFrameSpan)
				p := hist125RunFrame(t, h, m, bw, a, stop)
				got = append(got, p...)
				pos = wo + stop
			}
			if !bytes.Equal(got, want) {
				t.Fatal("joint exact range")
			}
		}
		jointRange += heat93CPU() - cpu
	}
	t.Logf("native WDX envelopes=%d indexCPU=%s encodeCPU=%s wholeProofCPU=%s rangeCPU=%s selected_base_bytes=%d; joint_blocks=%d recipe=%d total=%d encodeCPU=%s wholeProofCPU=%s rangeCPU=%s", nativeBytes, indexCPU, nativeEncode, nativeVerify, nativeRange, nativeReadBytes, jointBytes, len(recipe), jointBytes+int64(len(recipe)), jointEncode, jointVerify, jointRange)
	t.Logf("equivalent-window encoded blocks, prior pairwise-star singles=%d pooled-star=%d chronological-tree=%d (same block geometry; excludes shared directory, single-star directory would hold additional block IDs)", starSingleBytes, starGroupBytes, jointBytes)
	var _ io.ReaderAt = hist125Body(src)
}
