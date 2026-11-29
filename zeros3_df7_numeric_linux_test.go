//go:build linux

package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func df7Mask(bits int) uint32 {
	return 1<<bits - 1
}

// df7CoarseEncode splits the bit-plane cost at a particular mantissa
// boundary. Keep the low bits as literals and predict only the ordered
// prefix. The caller can keep a masked basis without any old low bits.
func df7CoarseEncode(target, base []byte, width, drop int) []byte {
	n := len(target) / width
	value := make([]uint32, n)
	highMask := df7Mask(8*width - drop)
	lowMask := df7Mask(drop)
	for i := range value {
		targetWord := ncNumcoreLE(target, width, i)
		baseWord := ncNumcoreLE(base, width, i)
		t := ncNumcoreKey(targetWord, width) >> drop
		b := ncNumcoreKey(baseWord, width) >> drop
		d := (t - b) & highMask
		// Zigzag at the reduced width of the ordered prefix.
		z := ((d << 1) ^ uint32(-int32(d>>(8*width-drop-1)))) & highMask
		value[i] = (z << drop) | (targetWord & lowMask)
	}
	return gf5Planes(value, width)
}

func df7CoarseDecode(encoded, base []byte, width, drop int) []byte {
	out := make([]byte, len(base))
	lowMask := df7Mask(drop)
	highMask := df7Mask(8*width - drop)
	words := gf5Unplanes(encoded, len(base)/width, width)
	if words == nil {
		return nil
	}
	for i, word := range words {
		b := ncNumcoreKey(ncNumcoreLE(base, width, i), width) >> drop
		z := word >> drop
		d := (z >> 1) ^ uint32(-int32(z&1))
		t := ((b + d) & highMask) << drop
		magnitude := ncNumcoreUnkey(t, width) &^ lowMask
		ncNumcorePutLE(out, width, i, magnitude|(word&lowMask))
	}
	return out
}

func df7Forecast(base, prior []byte, width int, advance, spacing int64) []byte {
	pred := make([]byte, len(base))
	mask := df7Mask(8 * width)
	for i := range len(base) / width {
		a := ncNumcoreKey(ncNumcoreLE(base, width, i), width)
		p := ncNumcoreKey(ncNumcoreLE(prior, width, i), width)
		slope := int64(a) - int64(p)
		forecast := int64(a) + slope*advance/spacing
		clip := min(int64(mask), max(0, forecast))
		ncNumcorePutLE(pred, width, i, ncNumcoreUnkey(uint32(clip), width))
	}
	return pred
}

func TestDF7ExactCoarsePlanes(t *testing.T) {
	rng := rand.New(rand.NewSource(728))
	for _, spec := range []struct{ width, count, frac int }{{2, 65536, 10}, {4, 65537, 23}, {4, 7, 23}} {
		target, base, masked := make([]byte, spec.count*spec.width), make([]byte, spec.count*spec.width), make([]byte, spec.count*spec.width)
		for i := range spec.count {
			v := uint32(i)
			if spec.width == 4 {
				v = rng.Uint32()
			}
			ncNumcorePutLE(target, spec.width, i, v)
			ncNumcorePutLE(base, spec.width, i, rng.Uint32())
		}
		if spec.width == 4 {
			for i, v := range []uint32{0, 0x80000000, 0x7f800000, 0xff800000, 0x7fc00001, 0x7f800003, 0xffc00005} {
				ncNumcorePutLE(target, spec.width, i, v)
			}
		}
		for drop := 0; drop <= spec.frac; drop++ {
			copy(masked, base)
			for i := range spec.count {
				mask := ^df7Mask(drop)
				ncNumcorePutLE(masked, spec.width, i, ncNumcoreLE(masked, spec.width, i)&mask)
			}
			coded := df7CoarseEncode(target, base, spec.width, drop)
			if !bytes.Equal(coded, df7CoarseEncode(target, masked, spec.width, drop)) {
				t.Fatalf("low basis bits affect width %d cutoff %d", spec.width, drop)
			}
			got := df7CoarseDecode(coded, masked, spec.width, drop)
			if !bytes.Equal(got, target) {
				t.Fatalf("bit-plane roundtrip width %d cutoff %d", spec.width, drop)
			}
			if df7CoarseDecode(coded[:len(coded)-1], masked, spec.width, drop) != nil {
				t.Fatal("accepted missing plane data")
			}
		}
	}
}

func df7Step(t *testing.T, key string) int64 {
	t.Helper()
	_, suffix, found := strings.Cut(key, "-step-")
	if !found {
		t.Fatalf("missing step in %q", key)
	}
	v, err := strconv.ParseInt(strings.TrimSuffix(suffix, ".safetensors"), 10, 64)
	mustOK(t, err)
	return v
}

func TestDF7DevelopmentNumericLanes(t *testing.T) {
	root := os.Getenv("ZEROS3_DF7_DEVELOPMENT")
	if root == "" {
		t.Skip("requires the pinned DF7 development samples")
	}
	for lineage, inputs := range df7Histories(t, root, "development") {
		df7NumericLanes(t, lineage, inputs)
	}
}

func df7NumericLanes(t *testing.T, lineage string, inputs []df0Object) {
	t.Helper()
	var layouts []*repSTFile
	for _, sample := range inputs {
		lay, err := repSTParse(bytes.NewReader(sample.raw), int64(len(sample.raw)), repSTOptions{})
		mustOK(t, err)
		layouts = append(layouts, lay)
	}
	for index, sample := range inputs[1:] {
		i := index + 1
		last, prev := inputs[i-1], inputs[max(0, i-2)]
		lay, baseLay, priorLay := layouts[i], layouts[i-1], layouts[max(0, i-2)]
		for _, tensor := range lay.Tensors {
			n := gf5Type(tensor)
			earlier, ok := baseLay.Lookup(tensor.Name)
			prior, okPrior := priorLay.Lookup(tensor.Name)
			if !ok || !okPrior || n.Width == 0 || earlier.DType != tensor.DType || prior.DType != tensor.DType ||
				!slices.Equal(earlier.Shape, tensor.Shape) || !slices.Equal(prior.Shape, tensor.Shape) {
				t.Fatalf("tensor failed exact alignment: %s", tensor.Name)
			}
			cost := make(map[string]int64)
			price := func(mode string, coded []byte) { cost[mode] += packPriceLen(coded) }
			stride := gf5Window
			if row := n.Columns * n.Width; row > 0 && row <= stride {
				stride -= stride % row
			}
			for off := int64(0); off < tensor.End-tensor.Begin; off += int64(stride) {
				length := min(int64(stride), tensor.End-tensor.Begin-off)
				at := lay.DataStart + tensor.Begin + off
				b := baseLay.DataStart + earlier.Begin + off
				p := priorLay.DataStart + prior.Begin + off
				raw, basis, priorBits := sample.raw[at:at+length], last.raw[b:b+length], prev.raw[p:p+length]
				price("direct", raw)
				if code, good := ncNumcoreFPEEncode(gf5FPEType(n), raw); good {
					want, err := ncNumcoreFPEDecode(gf5FPEType(n), code, len(raw)/n.Width)
					mustOK(t, err)
					if !bytes.Equal(want, raw) {
						t.Fatal("FPE exactness failed")
					}
					price("fpe", code)
				} else {
					price("fpe", raw)
				}
				for mode, label := range []string{"xor", "integer", "fields", "topology", "step-unaware", "sparse"} {
					if mode == 3 && n.Columns == 0 || mode == 4 && i < 2 {
						continue
					}
					coded := gf5Encode(byte(mode+1), n, raw, basis, priorBits)
					want, err := gf5Decode(byte(mode+1), n, coded, basis, priorBits, len(raw))
					mustOK(t, err)
					if !bytes.Equal(want, raw) {
						t.Fatalf("%s exactness failed for %s", label, tensor.Name)
					}
					price(label, coded)
				}
				for _, drop := range []int{n.Mantissa / 2, n.Mantissa * 3 / 4, n.Mantissa} {
					price(fmt.Sprintf("coarse-%d", drop), df7CoarseEncode(raw, basis, n.Width, drop))
				}
				coder := func(label string, pred []byte) {
					residual := ncNumcoreMakeResidual(ncNumcoreRKey, n.Width, raw, pred)
					code := ncNumcoreNRCEncode(gf5FPEType(n), residual, pred)
					valid, err := ncNumcoreNRCDecode(gf5FPEType(n), code, pred, len(raw)/n.Width)
					mustOK(t, err)
					if !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, n.Width, valid, pred), raw) {
						t.Fatalf("%s failed exactness", label)
					}
					price(label, code)
				}
				coder("native-nrc", basis)
				if i >= 2 {
					advance, spacing := df7Step(t, sample.key)-df7Step(t, last.key), df7Step(t, last.key)-df7Step(t, prev.key)
					pred := df7Forecast(basis, priorBits, n.Width, advance, spacing)
					coder("step-aware", pred)
				}
			}
			df0Log(t, "DF7NUMERIC", map[string]any{"lineage": lineage, "key": sample.key, "tensor": tensor.Name,
				"bytes": tensor.End - tensor.Begin, "dtype": tensor.DType, "packed_payload_costs": cost})
		}
	}
}
