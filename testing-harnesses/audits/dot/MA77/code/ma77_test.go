package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"testing"
)

func ma77Tensor(t testing.TB, name string, rows, cols int, d ncNumcoreDType) (ncNumcoreBase, []byte) {
	t.Helper()
	raw, rd, _ := ma76Real(t, "smb", "holdout", 0)
	r := ma76Convert(raw, rd, d)
	w := d.Width()
	n := rows * cols
	base := make([]byte, n*w)
	target := make([]byte, n*w)
	noise := rand.New(rand.NewSource(67273))
	for i := range n {
		i2 := i % (len(r) / w)
		b := ncNumcoreLE(r, w, i2)
		ncNumcorePutLE(base, w, i, b)
		f := ncNumcoreToF64(d, b)
		switch name {
		case "affine", "edges":
			f = 1.12*f + 0.0006
		case "scale":
			f = 1.125 * f
		case "rank":
			f += float64((i/cols)%21-10) * float64(i%cols%19-9) * 0.00011
		case "sparse":
			if i%83 == 0 {
				f += 0.004
			}
		case "identical":
		case "noise":
			f += 0.014 * noise.NormFloat64()
		default:
			f += 0.002 * float64((i*79+i/97)%23-11)
		}
		ncNumcorePutLE(target, w, i, ncNumcoreFromF64(d, f))
	}
	if name == "edges" {
		var points []uint32
		switch d {
		case ncNumcoreDF32:
			points = []uint32{0, 0x80000000, 0x7fc12345, 0x7f800000, 0xff800000, 1, 0x8034ffff, 0x7f7fffff}
		case ncNumcoreDF16:
			points = []uint32{0, 0x8000, 0x7f11, 0x7c00, 0xfc00, 1, 0x83ff, 0x7bff}
		case ncNumcoreDBF16:
			points = []uint32{0, 0x8000, 0x7fc1, 0x7f80, 0xff80, 1, 0x803f, 0x7f7f}
		}
		for i, p := range points {
			ncNumcorePutLE(base, w, i, p)
			ncNumcorePutLE(target, w, 11+i, points[len(points)-1-i])
		}
	}
	return ncNumcoreBase{DT: d, Data: base}, target
}
func ma77FHash(xs ...[]float64) [32]byte {
	h := sha256.New()
	var a [8]byte
	for _, x := range xs {
		for _, v := range x {
			binary.LittleEndian.PutUint64(a[:], math.Float64bits(v))
			h.Write(a[:])
		}
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}
func TestMA77NativeFits(t *testing.T) {
	for _, d := range []ncNumcoreDType{ncNumcoreDF16, ncNumcoreDBF16, ncNumcoreDF32} {
		for _, style := range []string{"affine", "scale", "rank", "sparse", "edges", "identical"} {
			const nr, nc = 73, 139
			b, x := ma77Tensor(t, style, nr, nc, d)
			shape := []int64{nr, nc}
			for _, g := range []ncNumcoreGran{ncNumcoreGTensor, ncNumcoreGRow, ncNumcoreGBlock} {
				for _, prec := range []uint8{2, 4} {
					p := ncNumcoreFitAffineRobust(d, shape, g, 34, prec, b, x)
					bw := p.Marshal()
					if len(bw) == 0 {
						t.Fatal(d, style, g, prec)
					}
					fmt.Printf("ma77-exact affine dtype=%v style=%s gran=%d prec=%d bytes=%d hash=%x\n", d, style, g, prec, len(bw), sha256.Sum256(bw))
				}
			}
			if style != "affine" && style != "edges" {
				for _, rank := range []int{1, 5, 16} {
					p := ncNumcoreLowRankFit(d, shape, rank, 4, b, x, 2, 17)
					bw := p.Marshal()
					fmt.Printf("ma77-exact lowrank dtype=%v style=%s rank=%d bytes=%d hash=%x\n", d, style, rank, len(bw), sha256.Sum256(bw))
				}
			}
		}
	}
	rr := rand.New(rand.NewSource(910817))
	for j, geom := range [][3]int{{4, 13, 2}, {32, 257, 8}, {263, 31, 16}, {112, 517, 2}, {131, 97, 17}} {
		m, n, r := geom[0], geom[1], geom[2]
		a := make([]float32, m*n)
		for i := range a {
			if j == 3 && i%57 != 0 {
				continue
			}
			a[i] = float32(rr.NormFloat64())
		}
		for _, iters := range []int{0, 1, 2, 3} {
			u, v := ncNumcore_svdTrunc(a, m, n, r, iters, 14-int64(j))
			if len(u) != m*r || len(v) != n*r {
				t.Fatal(geom, len(u), len(v))
			}
			fmt.Printf("ma77-exact svd shape=%v iters=%d hash=%x\n", geom, iters, ma77FHash(u, v))
		}
	}
}
func ma77CheckCodec(t testing.TB, d ncNumcoreDType, w, p []byte) (a, b []byte) {
	t.Helper()
	a, ok := ncNumcoreFPEEncode(d, w)
	if !ok {
		t.Fatal("native FPE refused", d, len(w))
	}
	n := len(w) / d.Width()
	y, e := ncNumcoreFPEDecode(d, a, n)
	if e != nil || !bytes.Equal(y, w) {
		t.Fatalf("FPE difference %v", e)
	}
	r := ncNumcoreMakeResidual(ncNumcoreRKey, d.Width(), w, p)
	b = ncNumcoreNRCEncode(d, r, p)
	y, e = ncNumcoreNRCDecode(d, b, p, n)
	if e != nil || !bytes.Equal(y, r) {
		t.Fatalf("NRC difference %v n=%d", e, n)
	}
	if !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, d.Width(), y, p), w) {
		t.Fatal("words differ")
	}
	return
}
func TestMA77Codecs(t *testing.T) {
	rr := rand.New(rand.NewSource(141477))
	for _, co := range []string{"smb", "p2"} {
		real, rd, _ := ma76Real(t, co, "holdout", 0)
		for _, d := range []ncNumcoreDType{rd, ncNumcoreDF32} {
			base := ma76Convert(real, rd, d)
			w := d.Width()
			for _, n := range []int{0, 1, 13, 64, 2048, 8192, 32768} {
				p := base[:n*w]
				tgt := append([]byte(nil), p...)
				for i := 0; i < len(tgt); i += 79 {
					tgt[i] ^= 5
				}
				a, b := ma77CheckCodec(t, d, tgt, p)
				fmt.Printf("ma77-exact codec cohort=%s dt=%v n=%d fpe=%d,%x nrc=%d,%x\n", co, d, n, len(a), sha256.Sum256(a), len(b), sha256.Sum256(b))
			}
		}
	}
	for _, d := range []ncNumcoreDType{ncNumcoreDF16, ncNumcoreDBF16, ncNumcoreDF32} {
		for _, n := range []int{7, 63, 163, 997, 65536} {
			w, p := make([]byte, n*d.Width()), make([]byte, n*d.Width())
			rr.Read(w)
			rr.Read(p)
			a, b := ma77CheckCodec(t, d, w, p)
			fmt.Printf("ma77-exact entropy dt=%v n=%d fpe=%d,%x nrc=%d,%x\n", d, n, len(a), sha256.Sum256(a), len(b), sha256.Sum256(b))
		}
	}
}
func ma77Planner(t testing.TB, style string, d ncNumcoreDType, rows, cols int) (*ncNumcore_encoder, *ncNumcore_tplan) {
	t.Helper()
	b, q := ma77Tensor(t, style, rows, cols, d)
	l := ma76Layout(len(q), d, int64(cols))
	base := ncNumcoreRawSource{R: bytes.NewReader(b.Data), L: ma76Layout(len(b.Data), d, int64(cols))}
	e := &ncNumcore_encoder{ctx: context.Background(), tgt: bytes.NewReader(q), lay: l, st: &ncNumcoreEncStats{Picks: []int{-1}}}
	return e, &ncNumcore_tplan{src: base, ref: &ncNumcoreRef{}, win: 8192}
}
func TestMA77StructuredArchive(t *testing.T) {
	for _, d := range []ncNumcoreDType{ncNumcoreDF16, ncNumcoreDF32, ncNumcoreDBF16} {
		for _, kind := range []string{"rank", "scale", "dense"} {
			b, q := ma77Tensor(t, kind, 96, 192, d)
			bl := ma76Layout(len(b.Data), d, 192)
			base := ncNumcoreBaseIn{ID: ncNumcoreID(sha256.Sum256(b.Data)), Len: bl.Size, Src: ncNumcoreRawSource{R: bytes.NewReader(b.Data), L: bl}}
			var out bytes.Buffer
			st, err := ncNumcoreEncode(context.Background(), &out, bytes.NewReader(q), ma76Layout(len(q), d, 192), []ncNumcoreBaseIn{base}, func(int) []ncNumcoreCand { return []ncNumcoreCand{{Slot: 0}} }, nil,
				ncNumcoreEncOpts{Window: 8192, SampleEl: 4096, Structured: true, Workers: 2})
			if err != nil {
				t.Fatal(err)
			}
			fmt.Printf("ma77-exact archive dtype=%v style=%s sha=%x size=%d picks=%v structured=%d modes=%v\n", d, kind, sha256.Sum256(out.Bytes()), out.Len(), st.Picks, st.Structured, st.ModeCount)
		}
	}
}
func BenchmarkMA77Fit(b *testing.B) {
	for _, style := range []string{"scale", "rank", "dense", "identical"} {
		for _, d := range []ncNumcoreDType{ncNumcoreDF32, ncNumcoreDBF16} {
			e, p := ma77Planner(b, style, d, 192, 256)
			tt := &e.lay.T[0]
			b.Run(fmt.Sprintf("structured/%s/%v", style, d), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					x := *p
					if err := e.planStructured(tt, &x, d); err != nil {
						b.Fatal(err)
					}
				}
			})
			base, tgt := ma77Tensor(b, style, 256, 256, d)
			b.Run(fmt.Sprintf("affine/%s/%v", style, d), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if out := ncNumcoreFitAffineRobust(d, []int64{256, 256}, ncNumcoreGTensor, 0, 4, base, tgt); len(out.Coef) != 2 {
						b.Fatal(out)
					}
				}
			})
		}
	}
}

var ma77Sink []byte

func BenchmarkMA77Codecs(b *testing.B) {
	for _, co := range []string{"smb", "p2"} {
		real, d, _ := ma76Real(b, co, "holdout", 0)
		for _, size := range []int{4096, 16384, 65536, 131072} {
			p := real[:size]
			tgt := append([]byte(nil), p...)
			for i := 0; i < len(tgt); i += 51 {
				tgt[i] ^= 0x5e
			}
			res := ncNumcoreMakeResidual(ncNumcoreRKey, d.Width(), tgt, p)
			for _, mode := range []string{"fpe", "nrc", "stock-ctx4-shift"} {
				er, eb := ncNumcoreExps(d, p)
				b.Run(fmt.Sprintf("%s/%d/%s", co, size, mode), func(b *testing.B) {
					b.ReportAllocs()
					b.SetBytes(int64(size))
					for b.Loop() {
						var out []byte
						switch mode {
						case "fpe":
							out, _ = ncNumcoreFPEEncode(d, tgt)
						case "nrc":
							out = ncNumcoreNRCEncode(d, res, p)
						default:
							out = ncNumcore_nrcEncodeCfg(ncNumcore_nrcCfg{true, 4}, d.Width(), res, er, eb, len(er))
						}
						ma77Sink = out
					}
				})
			}
		}
	}
}
