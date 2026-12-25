package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"testing"
)

type alp1121Amounts struct{ pages, vectors, lanes, mismatch, exceptionMismatch, meta, originalPacked, compressedResidual, allOriginal, exceptionBytes int }

// This computes an intentionally expensive exact rational inverse predictor.
// It may guess a different integer than the original encoder chose. The
// difference is preserved as a separate XOR residual, never discarded.
func alp1121Predict(v float64, exp, w int) uint64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	x := new(big.Rat).SetFloat64(v)
	p := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exp)), nil)
	x.Mul(x, new(big.Rat).SetInt(p))
	a := new(big.Int).Abs(x.Num())
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(a, x.Denom(), r)
	twice := new(big.Int).Lsh(r, 1)
	cmp := twice.Cmp(x.Denom())
	if cmp > 0 || (cmp == 0 && q.Bit(0) == 1) {
		q.Add(q, big.NewInt(1))
	}
	if x.Sign() < 0 {
		q.Neg(q)
	}
	if !q.IsInt64() {
		return 0
	}
	i := q.Int64()
	if w == 4 {
		if i < math.MinInt32 || i > math.MaxInt32 {
			return 0
		}
		return uint64(uint32(i))
	}
	return uint64(i)
}

func alp1121DeltaAt(b []byte, i, width int) uint64 {
	var v uint64
	for j := 0; j < width; j++ {
		k := i*width + j
		v |= uint64(b[k/8]>>uint(k%8)&1) << uint(j)
	}
	return v
}
func alp1121PutDelta(b []byte, i, width int, v uint64) {
	for j := 0; j < width; j++ {
		k := i*width + j
		b[k/8] |= byte(v>>uint(j)&1) << uint(k%8)
	}
}
func alp1121Deflate(b []byte) ([]byte, error) {
	var out bytes.Buffer
	z, err := flate.NewWriter(&out, flate.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err = z.Write(b); err != nil {
		return nil, err
	}
	if err = z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// The input has already been decoded by the pinned valid-fixture reference.
// Reconstruct ALP payload exactly from logical floats, structural metadata and
// compressed packed-bit residual. This does not re-encode the outer Zstd frame.
func alp1121Replay(src, logical []byte, w int, a *alp1121Amounts) error {
	n := int(binary.LittleEndian.Uint32(src[3:7]))
	vsize := 1 << src[2]
	nv := (n + vsize - 1) / vsize
	out := append([]byte(nil), src[:7+4*nv]...)
	a.pages++
	a.meta += len(out)
	a.allOriginal += len(src)
	for vi := 0; vi < nv; vi++ {
		count := min(vsize, n-vi*vsize)
		at := 7 + int(binary.LittleEndian.Uint32(src[7+4*vi:]))
		h := src[at:]
		e, f, ex, bw := int(h[0]), int(h[1]), int(binary.LittleEndian.Uint16(h[2:])), int(h[4+w])
		head := 5 + w
		packedN := (count*bw + 7) / 8
		packed := h[head : head+packedN]
		positions := h[head+packedN : head+packedN+2*ex]
		var base uint64
		if w == 4 {
			base = uint64(binary.LittleEndian.Uint32(h[4:]))
		} else {
			base = binary.LittleEndian.Uint64(h[4:])
		}
		a.vectors++
		a.lanes += count
		a.meta += head + 2*ex
		a.originalPacked += packedN
		a.exceptionBytes += ex * w
		isEx := make([]bool, count)
		for j := 0; j < ex; j++ {
			isEx[int(binary.LittleEndian.Uint16(positions[2*j:]))] = true
		}
		vv := logical[vi*vsize*w : (vi*vsize+count)*w]
		guesses := make([]uint64, count)
		fallback := uint64(0)
		hasFallback := false
		for i := 0; i < count; i++ {
			if isEx[i] {
				continue
			}
			var v float64
			if w == 4 {
				v = float64(math.Float32frombits(binary.LittleEndian.Uint32(vv[i*w:])))
			} else {
				v = math.Float64frombits(binary.LittleEndian.Uint64(vv[i*w:]))
			}
			guesses[i] = alp1121Predict(v, e-f, w)
			if !hasFallback {
				fallback = guesses[i]
				hasFallback = true
			}
		}
		prediction := make([]byte, packedN)
		for i, v := range guesses {
			if isEx[i] {
				v = fallback
			}
			delta := v - base
			if w == 4 {
				delta = uint64(uint32(delta))
			}
			// Truncation is only a predictor; the actual bits are recovered via XOR.
			if bw < 64 {
				delta &= (uint64(1) << uint(bw)) - 1
			}
			if delta != alp1121DeltaAt(packed, i, bw) {
				a.mismatch++
				if isEx[i] {
					a.exceptionMismatch++
				}
			}
			alp1121PutDelta(prediction, i, bw, delta)
		}
		residual := make([]byte, packedN)
		for i := range residual {
			residual[i] = packed[i] ^ prediction[i]
		}
		enc, err := alp1121Deflate(residual)
		if err != nil {
			return err
		}
		a.compressedResidual += len(enc)
		dec := flate.NewReader(bytes.NewReader(enc))
		raw, err := io.ReadAll(dec)
		closeErr := dec.Close()
		if err != nil || closeErr != nil || len(raw) != len(prediction) {
			return fmt.Errorf("residual replay")
		}
		for i := range raw {
			prediction[i] ^= raw[i]
		}
		out = append(out, h[:head]...)
		out = append(out, prediction...)
		out = append(out, positions...)
		for j := 0; j < ex; j++ {
			i := int(binary.LittleEndian.Uint16(positions[2*j:]))
			out = append(out, vv[i*w:(i+1)*w]...)
		}
	}
	if !bytes.Equal(out, src) {
		return fmt.Errorf("ALP wire differs")
	}
	return nil
}

func TestBacklogALPReplay1121(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_1120_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0" {
		t.Fatal("fixture pin")
	}
	r := bytes.NewReader(b)
	f, err := repPQOpen(r, int64(len(b)), repPQLimits{})
	if err != nil {
		t.Fatal(err)
	}
	an := repPQNewAnalyzer(r, f, repPQLimits{})
	a := make([]alp1121Amounts, len(f.Columns))
	for _, rg := range f.RowGroups {
		for j := range rg.Chunks {
			c := &rg.Chunks[j]
			spec := an.spec(c.Col)
			err = f.Pages(r, c, func(p *repPQPage, _ []byte) error {
				if p.Enc != 10 {
					return nil
				}
				_, vals, _, err := an.readPage(c, p, spec)
				if err != nil {
					return err
				}
				st := alp1120Stats{vectorSizes: map[int]int{}, bitWidths: map[int]int{}}
				logical, err := alp1120Decode(vals, spec.width(), &st)
				if err != nil {
					return err
				}
				return alp1121Replay(vals, logical, spec.width(), &a[c.Col])
			})
			if err != nil {
				t.Fatalf("%s: %v", f.Columns[c.Col].Name, err)
			}
		}
	}
	used := 0
	for i, x := range a {
		if x.pages == 0 {
			continue
		}
		used++
		t.Logf("alpreplay1121 column=%s pages=%d vectors=%d lanes=%d delta_mismatch=%d exception_delta_mismatch=%d original_alp=%d structure=%d original_packed=%d compressed_residual=%d logical_exception_bytes=%d incremental_recipe_lower_bound=%d", f.Columns[i].Name, x.pages, x.vectors, x.lanes, x.mismatch, x.exceptionMismatch, x.allOriginal, x.meta, x.originalPacked, x.compressedResidual, x.exceptionBytes, x.meta+x.compressedResidual)
	}
	if used != 6 {
		t.Fatalf("expected six ALP columns, got %d", used)
	}
	t.Log("All ALP page value streams exactly reconstructed. Residual estimate excludes its own length framing, logical value storage and compressed outer-Zstd recipes; not a native storage claim.")
}
