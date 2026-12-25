package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"testing"
	"time"
)

// Healthy fixture only: actual framed recipe with exact logical float bytes
// supplied separately, not an on-disk engine format.
func alp1125PredictPacked(vv, positions []byte, w, e, f, bw, count int, base uint64) []byte {
	ex := len(positions) / 2
	isEx := make([]bool, count)
	for j := 0; j < ex; j++ {
		isEx[int(binary.LittleEndian.Uint16(positions[2*j:]))] = true
	}
	guesses := make([]uint64, count)
	fallback := uint64(0)
	has := false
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
		if !has {
			fallback = guesses[i]
			has = true
		}
	}
	dst := make([]byte, (count*bw+7)/8)
	for i, v := range guesses {
		if isEx[i] {
			v = fallback
		}
		delta := v - base
		if w == 4 {
			delta = uint64(uint32(delta))
		}
		if bw < 64 {
			delta &= (uint64(1) << uint(bw)) - 1
		}
		alp1121PutDelta(dst, i, bw, delta)
	}
	return dst
}
func alp1125Base(h []byte, w int) uint64 {
	if w == 4 {
		return uint64(binary.LittleEndian.Uint32(h[4:]))
	}
	return binary.LittleEndian.Uint64(h[4:])
}

func alp1125Build(src, logical []byte, w int) ([]byte, int, error) {
	n := int(binary.LittleEndian.Uint32(src[3:]))
	vs := 1 << src[2]
	nv := (n + vs - 1) / vs
	recipe := append([]byte(nil), src[:7]...)
	nonzero := 0
	for i := 0; i < nv; i++ {
		count := min(vs, n-i*vs)
		off := 7 + int(binary.LittleEndian.Uint32(src[7+4*i:]))
		h := src[off:]
		e, f, bw, ex := int(h[0]), int(h[1]), int(h[4+w]), int(binary.LittleEndian.Uint16(h[2:]))
		hlen := 5 + w
		pbytes := (count*bw + 7) / 8
		positions := h[hlen+pbytes : hlen+pbytes+2*ex]
		vv := logical[i*vs*w : (i*vs+count)*w]
		pred := alp1125PredictPacked(vv, positions, w, e, f, bw, count, alp1125Base(h, w))
		residual := make([]byte, pbytes)
		nz := false
		for j := range residual {
			residual[j] = pred[j] ^ h[hlen+j]
			nz = nz || residual[j] != 0
		}
		recipe = append(recipe, h[:hlen]...)
		recipe = append(recipe, positions...)
		if !nz {
			recipe = append(recipe, 0)
			continue
		}
		nonzero++
		enc, err := alp1121Deflate(residual)
		if err != nil {
			return nil, 0, err
		}
		if len(enc)+binary.MaxVarintLen64 < len(residual) {
			recipe = append(recipe, 2)
			recipe = binary.AppendUvarint(recipe, uint64(len(enc)))
			recipe = append(recipe, enc...)
		} else {
			recipe = append(recipe, 1)
			recipe = append(recipe, residual...)
		}
	}
	return recipe, nonzero, nil
}
func alp1125Read(recipe, logical []byte, w int) ([]byte, error) {
	if len(recipe) < 7 {
		return nil, fmt.Errorf("recipe")
	}
	n := int(binary.LittleEndian.Uint32(recipe[3:]))
	vs := 1 << recipe[2]
	nv := (n + vs - 1) / vs
	out := append([]byte(nil), recipe[:7]...)
	out = append(out, make([]byte, 4*nv)...)
	p := recipe[7:]
	for i := 0; i < nv; i++ {
		count := min(vs, n-i*vs)
		hlen := 5 + w
		if len(p) < hlen {
			return nil, fmt.Errorf("recipe vector")
		}
		h := p[:hlen]
		p = p[hlen:]
		e, f, bw, ex := int(h[0]), int(h[1]), int(h[4+w]), int(binary.LittleEndian.Uint16(h[2:]))
		if len(p) < 2*ex+1 {
			return nil, fmt.Errorf("recipe metadata")
		}
		positions := p[:2*ex]
		mode := p[2*ex]
		p = p[2*ex+1:]
		vv := logical[i*vs*w : (i*vs+count)*w]
		pred := alp1125PredictPacked(vv, positions, w, e, f, bw, count, alp1125Base(h, w))
		var residual []byte
		switch mode {
		case 0:
		case 1:
			if len(p) < len(pred) {
				return nil, fmt.Errorf("raw residual")
			}
			residual = p[:len(pred)]
			p = p[len(pred):]
		case 2:
			ln, k := binary.Uvarint(p)
			if k <= 0 || ln > uint64(len(p)-k) {
				return nil, fmt.Errorf("coded residual")
			}
			rd := flate.NewReader(bytes.NewReader(p[k : k+int(ln)]))
			var err error
			residual, err = io.ReadAll(io.LimitReader(rd, int64(len(pred))+1))
			ce := rd.Close()
			if err != nil || ce != nil || len(residual) != len(pred) {
				return nil, fmt.Errorf("coded residual bytes")
			}
			p = p[k+int(ln):]
		default:
			return nil, fmt.Errorf("recipe mode")
		}
		for j, x := range residual {
			pred[j] ^= x
		}
		binary.LittleEndian.PutUint32(out[7+4*i:], uint32(len(out)-7))
		out = append(out, h...)
		out = append(out, pred...)
		out = append(out, positions...)
		for j := 0; j < ex; j++ {
			ix := int(binary.LittleEndian.Uint16(positions[j*2:]))
			out = append(out, vv[ix*w:(ix+1)*w]...)
		}
	}
	if len(p) != 0 {
		return nil, fmt.Errorf("recipe trailing")
	}
	return out, nil
}

func TestBacklogALPRecipe1125(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_1120_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0" {
		t.Fatal("fixture pin")
	}
	rd := bytes.NewReader(b)
	f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	an := repPQNewAnalyzer(rd, f, repPQLimits{})
	type stats struct {
		orig, recipe, logical, compLogical, nz, pages, vectorCount int
		enc, dec                                                   time.Duration
	}
	a := make([]stats, len(f.Columns))
	for _, rg := range f.RowGroups {
		for j := range rg.Chunks {
			c := &rg.Chunks[j]
			spec := an.spec(c.Col)
			d := &a[c.Col]
			err = f.Pages(rd, c, func(p *repPQPage, _ []byte) error {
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
				at := time.Now()
				recipe, nz, err := alp1125Build(vals, logical, spec.width())
				d.enc += time.Since(at)
				if err != nil {
					return err
				}
				at = time.Now()
				replayed, err := alp1125Read(recipe, logical, spec.width())
				d.dec += time.Since(at)
				if err != nil || !bytes.Equal(replayed, vals) {
					return fmt.Errorf("independent wire reconstruction %v", err)
				}
				compressed, err := alp1121Deflate(logical)
				if err != nil {
					return err
				}
				d.orig += len(vals)
				d.recipe += len(recipe)
				d.logical += len(logical)
				d.compLogical += len(compressed)
				d.nz += nz
				d.pages++
				d.vectorCount += st.vectors
				return nil
			})
			if err != nil {
				t.Fatalf("%s: %v", f.Columns[c.Col].Name, err)
			}
		}
	}
	used := 0
	for i, d := range a {
		if d.pages == 0 {
			continue
		}
		used++
		t.Logf("alprecipe1125 column=%s original_alp_bytes=%d actual_recipe_bytes=%d logical_bytes=%d independent_deflate_logical=%d standalone_total=%d pages=%d vectors=%d nz_vectors=%d encode_ns=%d decode_ns=%d", f.Columns[i].Name, d.orig, d.recipe, d.logical, d.compLogical, d.recipe+d.compLogical, d.pages, d.vectorCount, d.nz, d.enc.Nanoseconds(), d.dec.Nanoseconds())
	}
	if used != 6 {
		t.Fatal("six columns")
	}
}
