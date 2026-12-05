package main

// Prototype only. Production would need a trusted authority to bind the two
// digests. A digest stored alongside untrusted bytes is not an authenticity proof.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type lr52Dir struct {
	b      []byte
	offset int
	n      int
	mode   byte // 0: fixed end + kind. 1: bounded partitioned varints.
}

const lr52Header = 53
const lr52Batch = 128

var lr52ErrDirectory = errors.New("invalid or unbound local directory")

func lr52MakeDir(sp []repPQSpan, size int64, source [32]byte, mode byte) []byte {
	b := append([]byte("Z3PXDIR1"), mode)
	b = append(b, source[:]...)
	b = binary.LittleEndian.AppendUint64(b, uint64(size))
	b = binary.LittleEndian.AppendUint32(b, uint32(len(sp)))
	if mode == 0 {
		for _, s := range sp {
			b = binary.LittleEndian.AppendUint64(b, uint64(s.Off+s.Len)<<2|uint64(s.Kind))
		}
	} else {
		at := len(b)
		b = append(b, make([]byte, 12*((len(sp)+lr52Batch-1)/lr52Batch))...)
		for i, s := range sp {
			if i%lr52Batch == 0 {
				binary.LittleEndian.PutUint64(b[at:], uint64(s.Off))
				binary.LittleEndian.PutUint32(b[at+8:], uint32(len(b)))
				at += 12
			}
			b = binary.AppendUvarint(b, uint64(s.Len)<<2|uint64(s.Kind))
		}
	}
	return b
}
func lr52OpenDir(b []byte, authority, source [32]byte) (lr52Dir, error) {
	fail := lr52ErrDirectory
	if len(b) < lr52Header || len(b) > 32<<20 || sha256.Sum256(b) != authority || string(b[:8]) != "Z3PXDIR1" || b[8] > 1 || !bytes.Equal(b[9:41], source[:]) {
		return lr52Dir{}, fail
	}
	size := binary.LittleEndian.Uint64(b[41:])
	count := binary.LittleEndian.Uint32(b[49:])
	if count < 2 || count > (1<<22) || size < 12 || size >= 1<<61 {
		return lr52Dir{}, fail
	}
	n := int(count)
	d := lr52Dir{b, lr52Header, n, b[8]}
	var end uint64
	if d.mode == 0 {
		if n != (len(b)-lr52Header)/8 || (len(b)-lr52Header)%8 != 0 {
			return lr52Dir{}, fail
		}
		for i := 0; i < n; i++ {
			v := binary.LittleEndian.Uint64(b[lr52Header+8*i:])
			next := v >> 2
			if next <= end || next > size || !lr52kind(v&3, i, n, next) {
				return lr52Dir{}, fail
			}
			end = next
		}
	} else {
		nd := (n + lr52Batch - 1) / lr52Batch
		d.offset += 12 * nd
		if d.offset >= len(b) {
			return lr52Dir{}, fail
		}
		at := d.offset
		for i := 0; i < n; i++ {
			if i%lr52Batch == 0 {
				p := lr52Header + (i/lr52Batch)*12
				if binary.LittleEndian.Uint64(b[p:]) != end || binary.LittleEndian.Uint32(b[p+8:]) != uint32(at) {
					return lr52Dir{}, fail
				}
			}
			v, k := binary.Uvarint(b[at:])
			if k <= 0 || v>>2 == 0 || v>>2 > size-end || !lr52kind(v&3, i, n, end+(v>>2)) {
				return lr52Dir{}, fail
			}
			at += k
			end += v >> 2
		}
		if at != len(b) {
			return lr52Dir{}, fail
		}
	}
	if end != size {
		return lr52Dir{}, fail
	}
	return d, nil
}
func lr52kind(kind uint64, i, n int, end uint64) bool {
	switch i {
	case 0:
		return kind == uint64(repPQSpanMagic) && end == 4
	case n - 1:
		return kind == uint64(repPQSpanFooter)
	default:
		return kind == uint64(repPQSpanChunk) || kind == uint64(repPQSpanGap)
	}
}
func (d lr52Dir) find(pos uint64) (uint64, uint64, byte) {
	if d.mode == 0 {
		i := sort.Search(d.n, func(i int) bool { return binary.LittleEndian.Uint64(d.b[lr52Header+8*i:])>>2 > pos })
		if i == d.n {
			return 0, 0, 0
		}
		var start uint64
		if i > 0 {
			start = binary.LittleEndian.Uint64(d.b[lr52Header+8*(i-1):]) >> 2
		}
		v := binary.LittleEndian.Uint64(d.b[lr52Header+8*i:])
		return start, v >> 2, byte(v & 3)
	}
	startAt := func(i int) uint64 { return binary.LittleEndian.Uint64(d.b[lr52Header+12*i:]) }
	i := sort.Search((d.n+lr52Batch-1)/lr52Batch, func(i int) bool { return startAt(i) > pos }) - 1
	if i < 0 {
		return 0, 0, 0
	}
	start := startAt(i)
	at := int(binary.LittleEndian.Uint32(d.b[lr52Header+12*i+8:]))
	for j := i * lr52Batch; j < min(d.n, (i+1)*lr52Batch); j++ {
		v, k := binary.Uvarint(d.b[at:])
		next := start + (v >> 2)
		if pos < next {
			return start, next, byte(v & 3)
		}
		at += k
		start = next
	}
	return 0, 0, 0
}
func lr52DirectorySource(t testing.TB, p string) ([]repPQSpan, int64, [32]byte) {
	t.Helper()
	rd, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	st, e := rd.Stat()
	if e != nil {
		t.Fatal(e)
	}
	f, e := repPQOpen(rd, st.Size(), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	native, e := f.Spans()
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	if _, e = io.Copy(h, rd); e != nil {
		t.Fatal(e)
	}
	var source [32]byte
	copy(source[:], h.Sum(nil))
	return native, st.Size(), source
}
func TestLR52Directory(t *testing.T) {
	for _, p := range lr52Assets(t) {
		spans, size, root := lr52DirectorySource(t, p)
		for m := byte(0); m < 2; m++ {
			b := lr52MakeDir(spans, size, root, m)
			expected := sha256.Sum256(b)
			d, e := lr52OpenDir(b, expected, root)
			if e != nil {
				t.Fatal(e)
			}
			for _, sp := range spans {
				for _, pos := range []int64{sp.Off, sp.Off + sp.Len - 1} {
					a, z, k := d.find(uint64(pos))
					if a != uint64(sp.Off) || z != uint64(sp.Off+sp.Len) || k != byte(sp.Kind) {
						t.Fatal("nonexact physical selection", p, m, pos)
					}
				}
			}
			changed := bytes.Clone(b)
			changed[len(changed)-1] ^= 1
			if _, e := lr52OpenDir(changed, expected, root); e == nil {
				t.Fatal("bad receipt accepted")
			}
			wrong := root
			wrong[31] ^= 1
			if _, e := lr52OpenDir(b, expected, wrong); e == nil {
				t.Fatal("different object accepted")
			}
			short := b[:len(b)-1]
			if _, e := lr52OpenDir(short, sha256.Sum256(short), root); e == nil {
				t.Fatal("truncated local directory accepted")
			}
			t.Logf("dir %s mode=%d bytes=%d spans=%d exact_edges=%d", filepath.Base(p), m, len(b), len(spans), 2*len(spans))
		}
	}
}

var lr52DirectorySink uint64

func BenchmarkLR52Directory(b *testing.B) {
	for _, name := range []string{"dd_zstd.parquet", "nyc-yellow-2024-02.parquet", "arrow-1024w-256rg-1idx-snappy.parquet"} {
		p := filepath.Join(os.Getenv("LR52_ASSETS"), name)
		sp, size, root := lr52DirectorySource(b, p)
		offs := make([]uint64, 1024)
		for j := range offs {
			offs[j] = (uint64(j) * 0x9e3779b97f4a7c15) % uint64(size)
		}
		b.Run(name+"/native-find", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				o := offs[i&1023]
				j := sort.Search(len(sp), func(i int) bool { return uint64(sp[i].Off+sp[i].Len) > o })
				if j >= len(sp) {
					b.Fatal("coverage")
				}
				z := sp[j]
				lr52DirectorySink ^= uint64(z.Off^(z.Off+z.Len)) + uint64(z.Kind)
			}
		})
		for m := byte(0); m < 2; m++ {
			bytes := lr52MakeDir(sp, size, root, m)
			id := sha256.Sum256(bytes)
			d, e := lr52OpenDir(bytes, id, root)
			if e != nil {
				b.Fatal(e)
			}
			label := string(rune('0' + m))
			b.Run(name+"/"+label+"/verify", func(b *testing.B) {
				b.ReportAllocs()
				b.ReportMetric(float64(len(bytes)), "directory-B")
				for i := 0; i < b.N; i++ {
					if _, e := lr52OpenDir(bytes, id, root); e != nil {
						b.Fatal(e)
					}
				}
			})
			b.Run(name+"/"+label+"/find", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					a, z, k := d.find(offs[i&1023])
					if z == 0 {
						b.Fatal("coverage")
					}
					lr52DirectorySink ^= (a ^ z) + uint64(k)
				}
			})
		}
	}
}
