package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

type ma4210Reader struct {
	dir         []byte
	win         [2][]byte
	dirOff      int64
	lastPayload int64
}

func (r *ma4210Reader) ReadAt(dst []byte, off int64) (int, error) {
	n := 0
	for n < len(dst) {
		p := off + int64(n)
		switch {
		case p < 4:
			n += copy(dst[n:], ncNumcore_zMagic[p:])
		case p >= r.dirOff:
			if p-r.dirOff >= int64(len(r.dir)) {
				return n, io.EOF
			}
			n += copy(dst[n:], r.dir[p-r.dirOff:])
		default:
			r.lastPayload = p
			i := p - 4
			w := int64(len(r.win[0]))
			n += copy(dst[n:], r.win[(i/w)%2][i%w:])
		}
	}
	return n, nil
}
func ma4210Virtual(t testing.TB, count, width int64) (*ncNumcoreObject, *ma4210Reader) {
	t.Helper()
	r := &ma4210Reader{dirOff: 4 + count*width}
	r.win[0] = bytes.Repeat([]byte{0x35}, int(width))
	r.win[1] = bytes.Repeat([]byte{0xe9}, int(width))
	o := &ncNumcoreObject{FileLen: count * width, GapSum: ncNumcore_sum16(nil),
		T: []ncNumcoreTDir{{DT: ncNumcoreDRaw, Len: count * width, Win: width, W: make([]ncNumcoreWDir, count)}}}
	sums := [2][16]byte{ncNumcore_sum16(r.win[0]), ncNumcore_sum16(r.win[1])}
	for i := range o.T[0].W {
		o.T[0].W[i] = ncNumcoreWDir{Mode: ncNumcoreMRaw, Coder: ncNumcoreCStore, PLen: width, Sum: sums[i%2]}
	}
	dir := o.marshalDir()
	n := int64(len(dir))
	r.dir = binary.LittleEndian.AppendUint64(dir, uint64(r.dirOff))
	r.dir = binary.LittleEndian.AppendUint64(r.dir, uint64(n))
	r.dir = append(r.dir, ncNumcore_zTrailer...)
	got, e := ncNumcoreOpenObject(r, r.dirOff+int64(len(r.dir)))
	mustOKTB(t, e)
	return got, r
}
func TestMA4210Seek(t *testing.T) {
	ctx := context.Background()
	for _, count := range []int64{1, 63, 64, 65, 193, 65540} {
		width := int64(65)
		if count > 65536 {
			width = 65536
		}
		o, r := ma4210Virtual(t, count, width)
		if len(o.payloadRestarts) != int((count-1)/64) {
			t.Fatalf("bad restart count %d", count)
		}
		for _, k := range []int64{0, 1, 63, 64, 65, 127, 128, 129, count - 1} {
			if k >= count {
				continue
			}
			for _, dial := range []struct{ off, n int64 }{{k * width, 1}, {k*width + width - 1, min(2, (count-k-1)*width+1)}, {k*width + 3, 0}} {
				got, st, e := o.ReadRange(ctx, dial.off, dial.n, nil, ncNumcoreDecOpts{Workers: 1})
				mustOKTB(t, e)
				want := make([]byte, dial.n)
				for j := range want {
					want[j] = r.win[((dial.off+int64(j))/width)%2][0]
				}
				if !bytes.Equal(got, want) {
					t.Fatalf("wrong range count %d: %d+%d", count, dial.off, dial.n)
				}
				if dial.n == 0 && st.Windows != 0 {
					t.Fatal("empty range decoded a window")
				}
			}
			s := ncNumcore_newSession(nil, 1<<20)
			a, b := make([]byte, width), make([]byte, width)
			mustOK(t, s.ma4210StockDecode(ctx, o, 0, 0, k, a))
			oldOff := r.lastPayload
			mustOK(t, s.decodeWindow(ctx, o, 0, 0, k, b))
			if !bytes.Equal(a, b) || oldOff != r.lastPayload || r.lastPayload != 4+k*width {
				t.Fatalf("address drift k=%d old=%d actual=%d", k, oldOff, r.lastPayload)
			}
		}
		if count == 65540 && r.lastPayload <= 1<<32 {
			t.Fatal("missing >4GiB request")
		}
		if _, _, e := o.ReadRange(ctx, o.FileLen, 1, nil, ncNumcoreDecOpts{}); !errors.Is(e, ncNumcoreErrRange7) {
			t.Fatal(e)
		}
		t.Logf("MA4210 exact windows=%d restart_slots=%d max_payload=%d", count, len(o.payloadRestarts), r.dirOff-1)
	}
}
func TestMA4210Gaps(t *testing.T) {
	ctx := context.Background()
	raw := make([]byte, 891)
	for i := range raw {
		raw[i] = byte((i * 5) ^ (i / 17))
	}
	lay := &ncNumcoreLayout{Size: int64(len(raw)), T: []ncNumcoreTensor{
		{Name: "first", Off: 7, Len: 257, DT: ncNumcoreDRaw},
		{Name: "last", Off: 277, Len: 593, DT: ncNumcoreDRaw},
	}}
	var out bytes.Buffer
	_, e := ncNumcoreEncode(ctx, &out, bytes.NewReader(raw), lay, nil, nil, nil, ncNumcoreEncOpts{Window: 7, Workers: 2})
	mustOKTB(t, e)
	o, e := ncNumcoreOpenObject(bytes.NewReader(out.Bytes()), int64(out.Len()))
	mustOKTB(t, e)
	for off := 0; off <= len(raw); off++ {
		for _, n := range []int{0, 1, 7, 19, 65, 128, len(raw) - off} {
			if n > len(raw)-off {
				continue
			}
			b, _, e := o.ReadRange(ctx, int64(off), int64(n), nil, ncNumcoreDecOpts{Workers: 2})
			if e != nil || !bytes.Equal(b, raw[off:off+n]) {
				t.Fatalf("range %d+%d: %v", off, n, e)
			}
		}
	}
	var all bytes.Buffer
	_, e = o.DecodeTo(ctx, &all, nil, ncNumcoreDecOpts{Workers: 2})
	mustOKTB(t, e)
	if !bytes.Equal(all.Bytes(), raw) {
		t.Fatal("sequential decode changed")
	}
	t.Log("MA4210 exact manufactured encoded gaps, variable packed lengths and whole digest")
}
func BenchmarkMA4210Window(b *testing.B) {
	for _, p := range []struct {
		name           string
		windows, first int64
	}{{"small", 64, 0}, {"wide-early", 8193, 0}, {"wide-tail", 8193, 8128}} {
		for _, stock := range []bool{true, false} {
			mode := "bounded"
			if stock {
				mode = "stock"
			}
			b.Run(p.name+"/"+mode, func(b *testing.B) {
				o, _ := ma4210Virtual(b, p.windows, 65)
				s := ncNumcore_newSession(nil, 1<<20)
				ctx := context.Background()
				dst := make([]byte, 65)
				f := s.decodeWindow
				if stock {
					f = s.ma4210StockDecode
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if e := f(ctx, o, 0, 0, p.first+int64(i%64), dst); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
