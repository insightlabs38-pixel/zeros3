package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"syscall"
	"testing"
)

func TestLR51Huffman(t *testing.T) { lr51HuffPrice(t, 65536, false) }
func TestLR51HuffOtherGeometry(t *testing.T) {
	for _, n := range []int{32768, 262144} {
		lr51HuffPrice(t, n, true)
	}
}
func lr51HuffPrice(t *testing.T, wide int, heldOnly bool) {
	rows := lr51Rows(t)
	c := newPackCompressor()
	for _, r := range rows {
		if r.dtype != "BF16" || heldOnly && r.cohort != "holdout" {
			continue
		}
		for _, kind := range []string{"bytes", "fields", "exp15", "exp-window", "exp-huff"} {
			n0 := (wide - 1) / r.w * r.w
			var count, raw, encLen, txn int
			h := sha256.New()
			for off := 0; off < len(r.data); off += n0 {
				p := r.data[off:min(off+n0, len(r.data))]
				enc := lr51Frame(p, r.w, kind)
				payload, codec := c.encode(enc)
				d, e := decodePackPayloadD(codec, payload, uint32(len(enc)), sha256.Sum256(enc), nil, nil, true)
				if e != nil {
					t.Fatal(e)
				}
				out := make([]byte, len(p))
				if e = lr51Undo(out, d, r.w, kind); e != nil || !bytes.Equal(p, out) {
					t.Fatalf("%s/%s %v", r.name, kind, e)
				}
				encLen += len(payload)
				txn += len(enc)
				count++
				if codec == packCodecRaw {
					raw++
				}
				h.Write(out)
			}
			t.Logf("price\t%s\t%s\t%s\t%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%x", r.name, r.family, r.dtype, r.cohort, r.w, wide, kind, len(r.data), txn, encLen, count, raw, h.Sum(nil))
		}
	}
}

type lr51RangePack struct {
	file    *packFile
	entries []packEntry
	cut     int
	raw     []byte
	mode    string
	w       int
}

func lr51BuildRange(t testing.TB, r lr51Row, mode string, capBytes int) *lr51RangePack {
	t.Helper()
	dir := t.TempDir()
	s := &Store{root: dir}
	if e := os.MkdirAll(tierTmpDir(dir, tierHot), 0755); e != nil {
		t.Fatal(e)
	}
	b, e := s.newPackBuilder(tierHot, newPackCompressor(), 16)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	n := (capBytes - 1) / r.w * r.w
	for off := 0; off < len(r.data); off += n {
		frame := lr51Frame(r.data[off:min(off+n, len(r.data))], r.w, mode)
		b.Add(sha256.Sum256(frame), frame)
	}
	p, entries, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = verifyPackFile(p); e != nil {
		t.Fatal(e)
	}
	f, e := openPackScan(p)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { f.Close() })
	return &lr51RangePack{file: f, entries: entries, cut: n, raw: r.data, mode: mode, w: r.w}
}
func (q *lr51RangePack) read(dst []byte, off int) (read int, frames int, err error) {
	if off < 0 || len(dst) > len(q.raw)-off {
		return 0, 0, fmt.Errorf("range")
	}
	if len(dst) == 0 {
		return 0, 0, nil
	}
	end := off + len(dst)
	for i := off / q.cut; i*q.cut < end; i++ {
		f := q.entries[i]
		p := make([]byte, f.stored)
		n, e := q.file.ReadAt(p, int64(f.off))
		read += n
		frames++
		if e != nil {
			return read, frames, e
		}
		data, e := decodePackPayloadD(f.codec, p, f.logical, f.sha, nil, nil, true)
		if e != nil {
			return read, frames, e
		}
		lo, hi := i*q.cut, min((i+1)*q.cut, len(q.raw))
		orig := make([]byte, hi-lo)
		if e = lr51Undo(orig, data, q.w, q.mode); e != nil {
			return read, frames, e
		}
		a, z := max(lo, off), min(hi, end)
		copy(dst[a-off:z-off], orig[a-lo:z-lo])
	}
	return read, frames, nil
}

func BenchmarkLR51Ranges(b *testing.B) {
	rows := lr51Rows(b)
	names := map[string]bool{"oa-embedding-holdout": true, "ra-attention0-holdout": true, "qwen-q_proj-holdout": true}
	for _, r := range rows {
		if !names[r.name] {
			continue
		}
		for _, mode := range []string{"bytes", "fields", "exp15", "exp-window", "exp-huff"} {
			for _, scope := range []int{4096, 65536} {
				b.Run(fmt.Sprintf("%s/%s/%d", r.name, mode, scope), func(b *testing.B) {
					q := lr51BuildRange(b, r, mode, 65536)
					fi, e := q.file.Stat()
					if e != nil {
						b.Fatal(e)
					}
					dst := make([]byte, scope)
					var read, frames int64
					count := len(r.data) - len(dst) + 1
					var schedule [32]int
					for i := range schedule {
						schedule[i] = (i*(count-1)/31 + i*1373 + 313) % count
					}
					b.SetBytes(int64(len(dst) * len(schedule)))
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						for _, off := range schedule {
							n, f, e := q.read(dst, off)
							if e != nil || !bytes.Equal(dst, r.data[off:off+len(dst)]) {
								b.Fatal("range differs", e)
							}
							read += int64(n)
							frames += int64(f)
						}
					}
					queries := float64(b.N * len(schedule))
					b.ReportMetric(float64(read)/queries, "source-B/request")
					b.ReportMetric(float64(frames)/queries, "frames/request")
					b.ReportMetric(float64(b.Elapsed().Nanoseconds())/queries, "ns/request")
					b.ReportMetric(float64(fi.Size()), "file-B")
					if x, ok := fi.Sys().(*syscall.Stat_t); ok {
						b.ReportMetric(float64(512*x.Blocks), "alloc-B")
					}
				})
			}
		}
	}
}

func BenchmarkLR51LayoutEncode(b *testing.B) {
	for _, r := range lr51Rows(b) {
		if r.name != "oa-embedding-holdout" {
			continue
		}
		for _, kind := range []string{"bytes", "fields", "exp15", "exp-window", "exp-huff"} {
			b.Run(kind, func(b *testing.B) {
				in := r.data[:65534]
				c := newPackCompressor()
				b.ReportAllocs()
				b.SetBytes(int64(len(in)))
				b.ResetTimer()
				last := 0
				for j := 0; j < b.N; j++ {
					f := lr51Frame(in, 2, kind)
					enc, _ := c.encode(f)
					last = len(enc)
				}
				b.ReportMetric(float64(last), "payload-B")
			})
		}
	}
}

func TestLR51PackFramedEdge(t *testing.T) {
	// All 256 exponent codes occur equally. At the physical size cap, the
	// low-alphabet format must fall back to bounded byte planes, not overflow
	// the record length. Near the end, shape and tail stays exact.
	n := (maxPackedChunkBytes - 1) / 2 * 2
	p := make([]byte, n)
	for i := 0; i < n/2; i++ {
		exp := byte(i)
		p[2*i] = exp<<7 | 37
		p[2*i+1] = exp>>1 | 128
	}
	f := lr51Frame(p, 2, "exp15")
	if len(f) > maxPackedChunkBytes || f[0] != 4 {
		t.Fatal("record overflow")
	}
	out := make([]byte, n)
	if e := lr51Undo(out, f, 2, "exp15"); e != nil || !bytes.Equal(out, p) {
		t.Fatal("wrong fallback")
	}
	h := lr51Frame(p[:65534], 2, "exp-huff")
	out = out[:65534]
	if e := lr51Undo(out, h, 2, "exp-huff"); e != nil || !bytes.Equal(out, p[:65534]) {
		t.Fatal("wrong Huffman stream", e)
	}
	if e := lr51Undo(out, h[:len(h)-1], 2, "exp-huff"); e == nil {
		t.Fatal("accepted truncated frame")
	}
}

func TestLR51HuffPoolParallel(t *testing.T) {
	for i := 0; i < 8; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			in := make([]byte, 8192+i*2)
			for j := range in {
				in[j] = byte(i*31 + j*11 + j/7)
			}
			for k := 0; k < 16; k++ {
				src := in[2*k:]
				fr := lr51Frame(src, 2, "exp-huff")
				out := make([]byte, len(src))
				if e := lr51Undo(out, fr, 2, "exp-huff"); e != nil || !bytes.Equal(out, src) {
					t.Fatalf("parallel encode/decode: %v", e)
				}
			}
		})
	}
}
