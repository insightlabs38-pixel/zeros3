package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"testing"
)

func m75Make(n int, seed uint64, repeat bool) []byte {
	p := make([]byte, n)
	r := rand.New(rand.NewPCG(seed, 50775))
	if repeat {
		var base [1049]byte
		for i := range base {
			base[i] = byte(r.Uint32())
		}
		for i := range p {
			p[i] = base[i%len(base)]
		}
	} else {
		for i := range p {
			p[i] = byte(r.Uint32())
		}
	}
	return p
}
func m75Okay(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func m75Log(t testing.TB, v any) { b, _ := json.Marshal(v); t.Log(string(b)) }

// Create complete on-wire RAW tensor windows and open their real directory.
// Using the wire helper at the final boundary makes it feasible to exercise
// much wider window tables than the normal opaque encoder chooses.
func m75Wire(t testing.TB, total, width, nt int) (arch, raw []byte, o *ncNumcoreObject) {
	const g1, g2, tail = 53, 17, 7
	m := int64(total*width + (nt-1)*g2 + g1 + tail)
	raw = m75Make(int(m), 5991, false)
	desc := &ncNumcoreObject{FileLen: m, FileSHA: sha256.Sum256(raw)}
	desc.T = make([]ncNumcoreTDir, nt)
	offset := int64(g1)
	gaps := bytes.Clone(raw[:offset])
	remaining := total
	for ti := range desc.T {
		n := remaining / (nt - ti)
		remaining -= n
		d := &desc.T[ti]
		d.DT, d.Off, d.Len, d.Win = ncNumcoreDRaw, offset, int64(n*width), int64(width)
		offset += d.Len
		if ti < nt-1 {
			gaps = append(gaps, raw[offset:offset+g2]...)
			offset += g2
		}
	}
	gaps = append(gaps, raw[offset:]...)
	gz := ncNumcore_deflateBytes(gaps)
	desc.GapLen, desc.GapPLen, desc.GapSum = int64(len(gaps)), int64(len(gz)), ncNumcore_sum16(gaps)
	arch = append([]byte(ncNumcore_zMagic), gz...)
	for ti := range desc.T {
		d := &desc.T[ti]
		for k := int64(0); k*d.Win < d.Len; k++ {
			off, n := d.winBytes(k)
			data := raw[d.Off+off : d.Off+off+n]
			d.W = append(d.W, ncNumcoreWDir{Mode: ncNumcoreMRaw, Coder: ncNumcoreCStore, PLen: n, Sum: ncNumcore_sum16(data)})
			arch = append(arch, data...)
		}
	}
	dir := desc.marshalDir()
	arch = binary.LittleEndian.AppendUint64(append(arch, dir...), uint64(len(arch)))
	arch = binary.LittleEndian.AppendUint64(arch, uint64(len(dir)))
	arch = append(arch, ncNumcore_zTrailer...)
	var e error
	o, e = ncNumcoreOpenObject(bytes.NewReader(arch), int64(len(arch)))
	m75Okay(t, e)
	return
}

type m75Short struct{}

func (m75Short) Write(p []byte) (int, error) {
	if len(p) > 0 {
		return len(p) - 1, nil
	}
	return 0, nil
}
func TestMA75NativeWindowSpan(t *testing.T) {
	arch, raw, o := m75Wire(t, 512, 64, 3)
	ctx := context.Background()
	for _, w := range []int{1, 2, 4, 8} {
		opt := ncNumcoreDecOpts{Workers: w, CacheBytes: 1 << 20}
		var b bytes.Buffer
		stats, e := o.DecodeTo(ctx, &b, nil, opt)
		m75Okay(t, e)
		if !bytes.Equal(b.Bytes(), raw) || stats.Windows != 512 {
			t.Fatalf("whole work mismatch workers=%d %+v", w, stats)
		}
		if _, e = o.DecodeTo(ctx, m75Short{}, nil, opt); e != io.ErrShortWrite {
			t.Fatalf("short write %v", e)
		}
		for _, v := range [][2]int{{0, 0}, {0, 32}, {41, 44}, {53, 64}, {54, 4096}, {2078, 3}, {oInt(o.T[1].Off) - 13, 44}, {len(raw) - 89, 88}, {len(raw), 0}, {len(raw) - 1, 1}, {len(raw) - 128, 128}, {0, len(raw)}} {
			got, st, e := o.ReadRange(ctx, int64(v[0]), int64(v[1]), nil, opt)
			m75Okay(t, e)
			if !bytes.Equal(got, raw[v[0]:v[0]+v[1]]) {
				t.Fatalf("range %v workers %d", v, w)
			}
			m75Log(t, map[string]any{"workers": w, "off": v[0], "len": v[1], "windows": st.Windows, "payload_B": st.PayloadBytes, "base_B": st.RawBaseBytes, "dir_B": st.DirBytes, "out_sha": fmt.Sprintf("%x", sha256.Sum256(got))})
		}
	}
	broken := bytes.Clone(arch)
	broken[o.T[0].pOff+128] ^= 113
	bad, e := ncNumcoreOpenObject(bytes.NewReader(broken), int64(len(broken)))
	m75Okay(t, e)
	got, _, e := bad.ReadRange(ctx, o.T[0].Off+128, 64, nil, ncNumcoreDecOpts{Workers: 2})
	if e != ncNumcoreErrAuth7 || got != nil {
		t.Fatalf("window digest refusal: %v", e)
	}
	ctx2, cancel := context.WithCancel(ctx)
	cancel()
	if _, e := o.DecodeTo(ctx2, io.Discard, nil, ncNumcoreDecOpts{Workers: 4}); e != context.Canceled {
		t.Fatalf("whole canceled: %v", e)
	}
}
func oInt(v int64) int { return int(v) }

func TestMA75GapExact(t *testing.T) {
	for _, width := range []int{265, 4096, 65536, 1 << 20, 4<<20 + 699} {
		for _, periodic := range []bool{false, true} {
			b := m75Make(width, 77751, periodic)
			a := bytes.Clone(b)
			for n := 7; n < width; n += 2413 {
				a[n] ^= 57
			}
			p, ok := ncNumcore_gapDelta(a, b)
			if !ok {
				t.Fatal("gap encoder not exercised")
			}
			got, e := ncNumcore_gapUndelta(p, b, int64(len(a)))
			m75Okay(t, e)
			if !bytes.Equal(got, a) {
				t.Fatal("wrong reconstructed gap")
			}
			m75Log(t, map[string]any{"input_B": width, "periodic": periodic, "record_B": len(p), "record_sha": fmt.Sprintf("%x", sha256.Sum256(p))})
		}
	}
}
func BenchmarkMA75WideRange(b *testing.B) {
	for _, n := range []int{1024, 8192, 32768} {
		_, raw, o := m75Wire(b, n, 64, 1)
		for _, x := range []struct {
			name      string
			off, lead int
		}{{"early", 53, 64}, {"late", 53 + (n-1)*64 + 3, 23}, {"cross", 52 + (n-5)*64, 300}, {"wide", 53 + (n/2)*64 + 1, n * 8}} {
			b.Run(fmt.Sprintf("%d/%s", n, x.name), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(x.lead))
				for b.Loop() {
					got, s, e := o.ReadRange(context.Background(), int64(x.off), int64(x.lead), nil, ncNumcoreDecOpts{Workers: 1, CacheBytes: 1 << 20})
					m75Okay(b, e)
					if s.Windows == 0 || !bytes.Equal(got, raw[x.off:x.off+x.lead]) {
						b.Fatal("bad range")
					}
				}
			})
		}
	}
}
func BenchmarkMA75Whole(b *testing.B) {
	for _, n := range []int{1024, 8192, 32768} {
		for _, w := range []int{1, 4} {
			b.Run(fmt.Sprintf("%d/w%d", n, w), func(b *testing.B) {
				_, raw, o := m75Wire(b, n, 64, 1)
				b.ReportAllocs()
				b.SetBytes(int64(len(raw)))
				for b.Loop() {
					s, e := o.DecodeTo(context.Background(), io.Discard, nil, ncNumcoreDecOpts{Workers: w, CacheBytes: 256 << 10})
					m75Okay(b, e)
					if s.Windows != int64(n) {
						b.Fatal("incorrect whole stats")
					}
				}
			})
		}
	}
}
func BenchmarkMA75Gap(b *testing.B) {
	for _, n := range []int{4096, 65536, 1 << 20} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			a := m75Make(n, 75, false)
			d := bytes.Clone(a)
			for i := 13; i < n; i += 6241 {
				d[i] ^= 1
			}
			b.ReportAllocs()
			b.SetBytes(int64(n))
			for b.Loop() {
				p, ok := ncNumcore_gapDelta(d, a)
				if !ok || len(p) == 0 {
					b.Fatal("gap encoder")
				}
			}
		})
	}
}
