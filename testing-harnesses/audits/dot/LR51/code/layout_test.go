package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

type lr51Row struct {
	name, family, dtype, cohort string
	data                        []byte
	w                           int
}

func lr51Rows(t testing.TB) []lr51Row {
	t.Helper()
	dir := os.Getenv("LR51_MODELS")
	table, e := os.ReadFile(filepath.Join(dir, "manifest.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []lr51Row
	for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
		f := strings.Split(line, "\t")
		if len(f) != 11 {
			t.Fatal(line)
		}
		data, e := os.ReadFile(filepath.Join(dir, f[0]+".bin"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != f[10] {
			t.Fatal("source SHA", f[0])
		}
		switch f[2] {
		case "BF16", "F16":
			rows = append(rows, lr51Row{f[0], f[1], f[2], f[3], data, 2})
		case "F32":
			rows = append(rows, lr51Row{f[0], f[1], f[2], f[3], data, 4})
		case "FULL-GG", "PREFIX-GG":
			sz, e := strconv.ParseInt(f[9], 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			gg, e := repGGParse(bytes.NewReader(data), sz, repGGLimits{})
			if e != nil {
				t.Fatal(e)
			}
			n := 0
			for _, tensor := range gg.Tensors {
				g := repGGGeom[tensor.Type]
				w := int(g.Bytes)
				if tensor.Begin < 0 || tensor.Begin >= int64(len(data)) || w <= 0 {
					continue
				}
				avail := min(tensor.End, int64(len(data))) - tensor.Begin
				length := min(avail, 512<<10) / int64(w) * int64(w)
				if length < 24576 {
					continue
				}
				dt := "QUANT"
				if g.Name == "F32" {
					dt = "F32"
				}
				cohort := "fit"
				if n%2 != 0 {
					cohort = "holdout"
				}
				rows = append(rows, lr51Row{fmt.Sprintf("%s-lane%d", f[0], n), f[1], dt, cohort, data[tensor.Begin : tensor.Begin+length], w})
				n++
				if n == 4 {
					break
				}
			}
		case "FULL-ST":
			st, e := repSTParse(bytes.NewReader(data), int64(len(data)), repSTOptions{})
			if e != nil {
				t.Fatal(e)
			}
			n := 0
			for _, q := range st.Tensors {
				if q.DType != "F32" || q.Size() < 16384 {
					continue
				}
				off := st.DataStart + q.Begin
				rows = append(rows, lr51Row{fmt.Sprintf("%s-lane%d", f[0], n), f[1], "F32", "control", data[off : off+q.Size()], 4})
				n++
				if n == 3 {
					break
				}
			}
		}
	}
	base := make(map[string]lr51Row)
	for _, r := range rows {
		base[r.name] = r
	}
	for _, p := range [][2]string{{"oa", "oc"}, {"oc", "oe"}, {"ra", "rb"}, {"rb", "rd"}, {"ra", "rd"}} {
		for _, role := range []string{"embedding", "attention", "attention0", "delta", "mlp"} {
			for _, cohort := range []string{"fit", "holdout"} {
				a, ok := base[p[0]+"-"+role+"-"+cohort]
				b, good := base[p[1]+"-"+role+"-"+cohort]
				if !ok || !good || a.dtype != b.dtype || len(a.data) != len(b.data) {
					continue
				}
				out := make([]byte, len(a.data))
				for j := range out {
					out[j] = a.data[j] ^ b.data[j]
				}
				rows = append(rows, lr51Row{p[0] + "_" + p[1] + "-" + role + "-" + cohort, a.family + "-xor", a.dtype, cohort, out, a.w})
			}
		}
	}
	if len(rows) < 20 {
		t.Fatal("insufficient corpus", len(rows))
	}
	return rows
}

// bf16Rot only rearranges bits. F32 exact fields produce an exponent byte
// followed by three unmodified sign+mantissa planes. Nothing normalizes NaNs.
func lr51Fields(dst, src []byte, w int, decode bool) {
	n := len(src) / w
	if w == 2 {
		for i := 0; i < n; i++ {
			if decode {
				e, r := src[i], src[n+i]
				dst[2*i], dst[2*i+1] = e<<7|r&127, e>>1|r&128
			} else {
				a, b := src[2*i], src[2*i+1]
				dst[i], dst[n+i] = b<<1|a>>7, a&127|b&128
			}
		}
		return
	}
	for i := 0; i < n; i++ {
		if decode {
			e := src[i]
			dst[4*i], dst[4*i+1], dst[4*i+2], dst[4*i+3] = src[n+i], src[2*n+i], e<<7|src[3*n+i]&127, e>>1|src[3*n+i]&128
		} else {
			a, b, c, d := src[4*i], src[4*i+1], src[4*i+2], src[4*i+3]
			dst[i], dst[n+i], dst[2*n+i], dst[3*n+i] = d<<1|c>>7, a, b, c&127|d&128
		}
	}
}

// Bitshuffle keeps ragged groups of <8 elements as a literal tail.
func lr51Bits(dst, src []byte, w int, decode bool) {
	n := len(src) / w
	groups := n / 8
	for byteNo := 0; byteNo < w; byteNo++ {
		for group := 0; group < groups; group++ {
			if decode {
				for j := 0; j < 8; j++ {
					var val byte
					for b := 0; b < 8; b++ {
						val |= (src[(8*byteNo+b)*groups+group] >> j & 1) << b
					}
					dst[(8*group+j)*w+byteNo] = val
				}
			} else {
				for b := 0; b < 8; b++ {
					var val byte
					for j := 0; j < 8; j++ {
						val |= (src[(8*group+j)*w+byteNo] >> b & 1) << j
					}
					dst[(8*byteNo+b)*groups+group] = val
				}
			}
		}
	}
	copy(dst[groups*8*w:], src[groups*8*w:])
}

// Exp15 is a standalone price trial, not an engine format. Symbols 0..14
// store a codebook index; symbol 15 adds its full exponent to the tail.
func lr51Exp15(src []byte) []byte {
	n := len(src) / 2
	var counts [256]int
	data := make([]byte, len(src))
	lr51Fields(data, src, 2, false)
	for _, e := range data[:n] {
		counts[e]++
	}
	order := make([]int, 256)
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if counts[a] != counts[b] {
			return counts[a] > counts[b]
		}
		return a < b
	})
	dst := binary.AppendUvarint(nil, uint64(n))
	var ids [256]byte
	for i := range ids {
		ids[i] = 15
	}
	for i, e := range order[:15] {
		dst = append(dst, byte(e))
		ids[e] = byte(i)
	}
	at := len(dst)
	dst = append(dst, make([]byte, (n+1)/2)...)
	dst = append(dst, data[n:]...)
	for i, e := range data[:n] {
		id := ids[e]
		dst[at+i/2] |= id << (4 * (i % 2))
		if id == 15 {
			dst = append(dst, e)
		}
	}
	return dst
}
func lr51Unexp15(dst, data []byte) error {
	n, r := binary.Uvarint(data)
	if r <= 0 || n != uint64(len(dst)/2) {
		return errors.New("exp15 length")
	}
	start := r + 15
	half := (int(n) + 1) / 2
	end := start + half + int(n)
	if end > len(data) {
		return io.ErrUnexpectedEOF
	}
	var seen [256]bool
	for _, e := range data[r:start] {
		if seen[e] {
			return errors.New("duplicate exponent")
		}
		seen[e] = true
	}
	tail := data[end:]
	for i := 0; i < int(n); i++ {
		id := data[start+i/2] >> (4 * (i % 2)) & 15
		var e byte
		if id == 15 {
			if len(tail) == 0 {
				return io.ErrUnexpectedEOF
			}
			e = tail[0]
			tail = tail[1:]
		} else {
			e = data[r+int(id)]
		}
		b := data[start+half+i]
		dst[2*i], dst[2*i+1] = e<<7|b&127, e>>1|b&128
	}
	if len(tail) != 0 {
		return errors.New("trailing exponent escapes")
	}
	return nil
}

// Compact codebook trial: the top type descriptor is one 15-value
// contiguous exponent interval. All other bit patterns use exact escapes.
func lr51ExpWindow(src []byte) []byte {
	n := len(src) / 2
	var count [256]int
	p := make([]byte, len(src))
	lr51Fields(p, src, 2, false)
	for _, e := range p[:n] {
		count[e]++
	}
	sum := 0
	for i := 0; i < 15; i++ {
		sum += count[i]
	}
	low, best := 0, sum
	for i := 1; i+14 < 256; i++ {
		sum += count[i+14] - count[i-1]
		if sum > best {
			low, best = i, sum
		}
	}
	f := binary.AppendUvarint([]byte{6}, uint64(n))
	f = append(f, byte(low))
	at := len(f)
	f = append(f, make([]byte, (n+1)/2)...)
	f = append(f, p[n:]...)
	for i, q := range p[:n] {
		e := int(q)
		id := 15
		if e >= low && e < low+15 {
			id = e - low
		} else {
			f = append(f, q)
		}
		f[at+i/2] |= byte(id) << (4 * (i % 2))
	}
	return f
}
func lr51UndoWindow(out, p []byte) error {
	n, k := binary.Uvarint(p)
	if k <= 0 || n != uint64(len(out)/2) || len(p) <= k {
		return errors.New("window header")
	}
	lo := p[k]
	start := k + 1
	half := (int(n) + 1) / 2
	end := start + half + int(n)
	if lo > 241 || end > len(p) {
		return errors.New("window frame")
	}
	tail := p[end:]
	for i := 0; i < int(n); i++ {
		x := p[start+i/2] >> (4 * (i % 2)) & 15
		var e byte
		if x == 15 {
			if len(tail) == 0 {
				return io.ErrUnexpectedEOF
			}
			e = tail[0]
			tail = tail[1:]
		} else {
			e = lo + x
		}
		q := p[start+half+i]
		out[2*i], out[2*i+1] = e<<7|q&127, e>>1|q&128
	}
	if len(tail) != 0 {
		return errors.New("trailing window escapes")
	}
	return nil
}

type lr51HuffWork struct {
	b bytes.Buffer
	w *flate.Writer
}

var lr51HuffPool = sync.Pool{New: func() any {
	v := &lr51HuffWork{}
	var e error
	v.w, e = flate.NewWriter(&v.b, flate.HuffmanOnly)
	if e != nil {
		panic(e)
	}
	return v
}}

func lr51ExpH(src []byte) []byte {
	n := len(src) / 2
	p := make([]byte, len(src))
	lr51Fields(p, src, 2, false)
	work := lr51HuffPool.Get().(*lr51HuffWork)
	defer lr51HuffPool.Put(work)
	work.b.Reset()
	work.w.Reset(&work.b)
	if _, e := work.w.Write(p[:n]); e != nil {
		panic(e)
	}
	if e := work.w.Close(); e != nil {
		panic(e)
	}
	l := work.b.Len()
	out := []byte{5}
	out = binary.AppendUvarint(out, uint64(n))
	out = binary.AppendUvarint(out, uint64(l))
	out = append(out, work.b.Bytes()...)
	out = append(out, p[n:]...)
	return out
}
func lr51UndoH(out, frame []byte) error {
	n, j := binary.Uvarint(frame)
	if j <= 0 || n != uint64(len(out)/2) {
		return errors.New("exponent length")
	}
	f := frame[j:]
	l, k := binary.Uvarint(f)
	if k <= 0 || l > uint64(len(f)-k) || uint64(len(f)-k)-l != n {
		return errors.New("exponent frame")
	}
	buf := make([]byte, len(out))
	raw := bytes.NewReader(f[k : k+int(l)])
	r := flate.NewReader(raw)
	defer r.Close()
	if _, e := io.ReadFull(r, buf[:n]); e != nil {
		return e
	}
	var one [1]byte
	if i, e := r.Read(one[:]); i != 0 || e != io.EOF || raw.Len() != 0 {
		return errors.New("exponent stream length")
	}
	copy(buf[n:], f[k+int(l):])
	lr51Fields(out, buf, 2, true)
	return nil
}

func lr51Frame(p []byte, w int, kind string) []byte {
	switch kind {
	case "plain":
		return p
	case "bytes":
		return repMDPlaneChunks(p, w, len(p)/w)
	case "fields":
		out := make([]byte, len(p)+1)
		out[0] = 1
		lr51Fields(out[1:], p, w, false)
		return out
	case "bits":
		out := make([]byte, len(p)+1)
		out[0] = 2
		lr51Bits(out[1:], p, w, false)
		return out
	case "exp-window":
		f := lr51ExpWindow(p)
		if len(f) > maxPackedChunkBytes {
			return append([]byte{4}, repMDPlaneChunks(p, w, len(p)/w)...)
		}
		return f
	case "exp-huff":
		f := lr51ExpH(p)
		if len(f) > maxPackedChunkBytes {
			return append([]byte{4}, repMDPlaneChunks(p, w, len(p)/w)...)
		}
		return f
	case "exp15":
		frame := append([]byte{3}, lr51Exp15(p)...)
		if len(frame) > maxPackedChunkBytes {
			return append([]byte{4}, repMDPlaneChunks(p, w, len(p)/w)...)
		}
		return frame
	default:
		panic(kind)
	}
}
func lr51Undo(out, enc []byte, w int, kind string) error {
	switch kind {
	case "plain":
		if len(out) != len(enc) {
			return io.ErrUnexpectedEOF
		}
		copy(out, enc)
	case "bytes":
		if len(out) != len(enc) {
			return io.ErrUnexpectedEOF
		}
		repMDunplane(out, enc, w)
	case "fields", "bits":
		if len(out)+1 != len(enc) {
			return io.ErrUnexpectedEOF
		}
		if kind == "fields" && enc[0] == 1 {
			lr51Fields(out, enc[1:], w, true)
		} else if kind == "bits" && enc[0] == 2 {
			lr51Bits(out, enc[1:], w, true)
		} else {
			return errors.New("wrong transform")
		}
	case "exp-window":
		if len(enc) > 0 && enc[0] == 4 && len(out)+1 == len(enc) {
			repMDunplane(out, enc[1:], w)
			return nil
		}
		if len(enc) < 1 || enc[0] != 6 {
			return errors.New("wrong window transform")
		}
		return lr51UndoWindow(out, enc[1:])
	case "exp-huff":
		if len(enc) > 0 && enc[0] == 4 && len(out)+1 == len(enc) {
			repMDunplane(out, enc[1:], w)
			return nil
		}
		if len(enc) < 1 || enc[0] != 5 {
			return errors.New("wrong Huffman transform")
		}
		return lr51UndoH(out, enc[1:])
	case "exp15":
		if len(enc) > 0 && enc[0] == 4 && len(out)+1 == len(enc) {
			repMDunplane(out, enc[1:], w)
			return nil
		}
		if len(enc) < 1 || enc[0] != 3 {
			return errors.New("wrong exponent transform")
		}
		return lr51Unexp15(out, enc[1:])
	default:
		return errors.New("unknown transform")
	}
	return nil
}
func TestLR51AllBits(t *testing.T) {
	data := make([]byte, 1<<17)
	for i := 0; i < 65536; i++ {
		binary.LittleEndian.PutUint16(data[i*2:], uint16(i))
	}
	for _, k := range []string{"bytes", "fields", "bits", "exp15", "exp-window", "exp-huff"} {
		d := lr51Frame(data, 2, k)
		p := make([]byte, len(data))
		if e := lr51Undo(p, d, 2, k); e != nil || !bytes.Equal(data, p) {
			t.Fatalf("%s all words: %v", k, e)
		}
		for _, w := range []int{2, 4, 18, 144} {
			if w != 2 && strings.HasPrefix(k, "exp") || w > 4 && k == "fields" {
				continue
			}
			for n := 1; n < 176; n++ {
				x := data[:n*w]
				if e := lr51Undo(p[:len(x)], lr51Frame(x, w, k), w, k); e != nil || !bytes.Equal(x, p[:len(x)]) {
					t.Fatalf("tail %s %d %d: %v", k, w, n, e)
				}
			}
		}
	}
	x := lr51Frame(data, 2, "exp15")
	if e := lr51Undo(make([]byte, len(data)), x[:len(x)-1], 2, "exp15"); e == nil {
		t.Fatal("bad escapes accepted")
	}
}
func lr51Kinds(r lr51Row) []string {
	mode := []string{"plain", "bytes", "bits"}
	if r.dtype == "BF16" || r.dtype == "F32" {
		mode = append(mode, "fields")
	}
	if r.dtype == "BF16" {
		mode = append(mode, "exp15")
	}
	return mode
}
func TestLR51Prices(t *testing.T) {
	rows := lr51Rows(t)
	comp := newPackCompressor()
	recs := []int{32768, 65536, 262144}
	for _, r := range rows {
		for _, wide := range recs {
			for _, kind := range lr51Kinds(r) {
				n0 := (wide - 1) / r.w * r.w
				var packed int64
				var count, raw, transformed int
				h := sha256.New()
				for at := 0; at < len(r.data); at += n0 {
					p := r.data[at:min(at+n0, len(r.data))]
					f := lr51Frame(p, r.w, kind)
					enc, codec := comp.encode(f)
					out, e := decodePackPayloadD(codec, enc, uint32(len(f)), sha256.Sum256(f), nil, nil, true)
					if e != nil {
						t.Fatalf("%s/%s decode: %v", r.name, kind, e)
					}
					orig := make([]byte, len(p))
					if e = lr51Undo(orig, out, r.w, kind); e != nil || !bytes.Equal(orig, p) {
						t.Fatalf("%s/%s undo: %v", r.name, kind, e)
					}
					h.Write(orig)
					packed += int64(len(enc))
					count++
					transformed += len(f)
					if codec == packCodecRaw {
						raw++
					}
				}
				t.Logf("price\t%s\t%s\t%s\t%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%x", r.name, r.family, r.dtype, r.cohort, r.w, wide, kind, len(r.data), transformed, packed, count, raw, h.Sum(nil))
			}
		}
	}
}
func TestLR51ActualPack(t *testing.T) {
	rows := lr51Rows(t)
	families := map[string]bool{}
	for _, r := range rows {
		if r.cohort != "holdout" || strings.HasSuffix(r.family, "-xor") || families[r.family] {
			continue
		}
		families[r.family] = true
		modes := lr51Kinds(r)
		if r.dtype == "BF16" {
			modes = append(modes, "exp-window", "exp-huff")
		}
		for _, kind := range modes {
			root := t.TempDir()
			s := &Store{root: root}
			if e := os.MkdirAll(tierTmpDir(root, tierHot), 0755); e != nil {
				t.Fatal(e)
			}
			b, e := s.newPackBuilder(tierHot, newPackCompressor(), 10)
			if e != nil {
				t.Fatal(e)
			}
			defer b.Abort()
			n0 := (65536 - 1) / r.w * r.w
			var spans [][2]int
			for at := 0; at < len(r.data); at += n0 {
				end := min(at+n0, len(r.data))
				f := lr51Frame(r.data[at:end], r.w, kind)
				b.Add(sha256.Sum256(f), f)
				spans = append(spans, [2]int{at, end})
			}
			path, entries, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			info, _, e := verifyPackFile(path)
			if e != nil {
				t.Fatal(e)
			}
			f, e := openPackScan(path)
			if e != nil {
				t.Fatal(e)
			}
			order := []int{len(spans) - 1, 0, min(2, len(spans)-1)}
			for _, i := range order {
				q := entries[i]
				enc := make([]byte, q.stored)
				if _, e = f.ReadAt(enc, int64(q.off)); e != nil {
					t.Fatal(e)
				}
				d, e := decodePackPayloadD(q.codec, enc, q.logical, q.sha, nil, nil, true)
				if e != nil {
					t.Fatal(e)
				}
				orig := make([]byte, spans[i][1]-spans[i][0])
				if e = lr51Undo(orig, d, r.w, kind); e != nil || !bytes.Equal(orig, r.data[spans[i][0]:spans[i][1]]) {
					t.Fatal("native packed range mismatch", e)
				}
			}
			fi, e := f.Stat()
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
			st, ok := fi.Sys().(*syscall.Stat_t)
			if !ok {
				t.Fatal("need physical stat")
			}
			t.Logf("pack\t%s\t%s\t%s\t%d\t%d\t%d\t%d", r.name, r.dtype, kind, len(r.data), info.size, st.Blocks*512, len(slices.Compact(order)))
		}
	}
}
