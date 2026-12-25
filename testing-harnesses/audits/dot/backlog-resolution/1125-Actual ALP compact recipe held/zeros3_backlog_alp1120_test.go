package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"
)

var alp1120Pos32 = [...]float32{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10}
var alp1120Neg32 = [...]float32{1e0, 1e-1, 1e-2, 1e-3, 1e-4, 1e-5, 1e-6, 1e-7, 1e-8, 1e-9, 1e-10}
var alp1120Pos64 = [...]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18}
var alp1120Neg64 = [...]float64{1e0, 1e-1, 1e-2, 1e-3, 1e-4, 1e-5, 1e-6, 1e-7, 1e-8, 1e-9, 1e-10, 1e-11, 1e-12, 1e-13, 1e-14, 1e-15, 1e-16, 1e-17, 1e-18}

type alp1120Stats struct {
	vectors, exceptions, zeroWidth, allException int
	vectorSizes                                  map[int]int
	bitWidths                                    map[int]int
}

// Test-only semantic oracle for the pinned Apache fixture, not an alternate
// production parser. Keep source ALP framing opaque until exact wire replay is designed.
func alp1120Decode(b []byte, w int, st *alp1120Stats) ([]byte, error) {
	if len(b) < 7 || b[0] != 0 || b[1] != 0 || b[2] < 3 || b[2] > 15 || (w != 4 && w != 8) {
		return nil, fmt.Errorf("unexpected ALP fixture header")
	}
	n := int(int32(binary.LittleEndian.Uint32(b[3:7])))
	if n < 0 || n > repPQMaxPageValues {
		return nil, fmt.Errorf("fixture count %d", n)
	}
	vsize := 1 << b[2]
	nv := (n + vsize - 1) / vsize
	b = b[7:]
	pos := 4 * nv
	if pos > len(b) {
		return nil, fmt.Errorf("short offset array")
	}
	out := make([]byte, n*w)
	for v := 0; v < nv; v++ {
		count := min(vsize, n-v*vsize)
		if int(binary.LittleEndian.Uint32(b[4*v:])) != pos || len(b)-pos < 5+w {
			return nil, fmt.Errorf("offset/vector %d", v)
		}
		h := b[pos:]
		e, f := int(h[0]), int(h[1])
		ex := int(binary.LittleEndian.Uint16(h[2:4]))
		bw := int(h[4+w])
		maxExp := 18
		if w == 4 {
			maxExp = 10
		}
		if f > e || e > maxExp || bw > 8*w || ex > count {
			return nil, fmt.Errorf("fixture vector metadata")
		}
		pbytes := (count*bw + 7) / 8
		total := 5 + w + pbytes + ex*(2+w)
		if total > len(h) {
			return nil, fmt.Errorf("short vector")
		}
		var base uint64
		if w == 4 {
			base = uint64(binary.LittleEndian.Uint32(h[4:]))
		} else {
			base = binary.LittleEndian.Uint64(h[4:])
		}
		packed := h[5+w : 5+w+pbytes]
		dst := out[v*vsize*w : (v*vsize+count)*w]
		for i := 0; i < count; i++ {
			var delta uint64
			for bit := 0; bit < bw; bit++ {
				k := i*bw + bit
				delta |= uint64(packed[k/8]>>uint(k%8)&1) << uint(bit)
			}
			if w == 4 {
				z := float32(int32(uint32(base + delta)))
				z = float32(z * alp1120Pos32[f])
				z = float32(z * alp1120Neg32[e])
				binary.LittleEndian.PutUint32(dst[i*w:], math.Float32bits(z))
			} else {
				z := float64(int64(base + delta))
				z = float64(z * alp1120Pos64[f])
				z = float64(z * alp1120Neg64[e])
				binary.LittleEndian.PutUint64(dst[i*w:], math.Float64bits(z))
			}
		}
		p := h[5+w+pbytes : total]
		seen := make([]bool, count)
		for j := 0; j < ex; j++ {
			ix := int(binary.LittleEndian.Uint16(p[j*2:]))
			if ix >= count || seen[ix] {
				return nil, fmt.Errorf("fixture exception index")
			}
			seen[ix] = true
			copy(dst[ix*w:(ix+1)*w], p[ex*2+j*w:ex*2+(j+1)*w])
		}
		pos += total
		st.vectors++
		st.exceptions += ex
		st.vectorSizes[vsize]++
		st.bitWidths[bw]++
		if bw == 0 {
			st.zeroWidth++
		}
		if ex == count {
			st.allException++
		}
	}
	if pos != len(b) {
		return nil, fmt.Errorf("fixture trailing vector bytes")
	}
	return out, nil
}

func TestBacklogALP1120(t *testing.T) {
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
	if f.NumRows != 9032 || len(f.Columns) != 8 || len(f.RowGroups) != 5 {
		t.Fatalf("fixture metadata: %d %d %d", f.NumRows, len(f.Columns), len(f.RowGroups))
	}
	a := repPQNewAnalyzer(r, f, repPQLimits{})
	type cResult struct {
		defs, vals                                   []byte
		rows, present, pages, wire, body, valueBytes int
		stats                                        alp1120Stats
		opaque                                       int
	}
	rr := make([]cResult, len(f.Columns))
	for i := range rr {
		rr[i].stats.vectorSizes = map[int]int{}
		rr[i].stats.bitWidths = map[int]int{}
	}
	for _, rg := range f.RowGroups {
		for j := range rg.Chunks {
			c := &rg.Chunks[j]
			dst := &rr[c.Col]
			spec := a.spec(c.Col)
			if a.ChunkSupport(c) != "" {
				dst.opaque++
			}
			err := f.Pages(r, c, func(p *repPQPage, _ []byte) error {
				levels, vals, _, err := a.readPage(c, p, spec)
				if err != nil {
					return err
				}
				page := *p
				dst.valueBytes += len(vals)
				if p.Enc == 10 {
					vals, err = alp1120Decode(vals, spec.width(), &dst.stats)
					if err != nil {
						return err
					}
					page.Enc = repPQEncPlain
				} else if p.Enc != repPQEncPlain {
					return fmt.Errorf("unexpected fixture page encoding %d", p.Enc)
				}
				pc, _, err := repPQdecodePage(&page, spec, nil, levels, vals, a.Lim)
				if err != nil {
					return err
				}
				dst.defs = append(dst.defs, pc.defs...)
				dst.vals = append(dst.vals, pc.vals.buf...)
				dst.rows += pc.n
				dst.present += pc.present
				dst.pages++
				dst.wire += int(p.Comp)
				dst.body += int(p.Uncomp)
				return nil
			})
			if err != nil {
				t.Fatalf("row group %d column %s: %v", c.RG, f.Columns[c.Col].Name, err)
			}
		}
	}
	for i, c := range f.Columns {
		d := rr[i]
		oracle := -1
		for j, oc := range f.Columns {
			if oc.Phys == c.Phys && (oc.Name == "float_plain" || oc.Name == "double_plain") {
				oracle = j
				break
			}
		}
		if oracle < 0 || d.rows != 9032 || !bytes.Equal(d.defs, rr[oracle].defs) || !bytes.Equal(d.vals, rr[oracle].vals) || d.present != rr[oracle].present {
			t.Fatalf("bit or level mismatch %s oracle %d", c.Name, oracle)
		}
		if i != oracle && (d.stats.vectors == 0 || d.opaque != len(f.RowGroups)) {
			t.Fatalf("expected native opaque ALP chunk %s", c.Name)
		}
		t.Logf("alp1120 column=%s rows=%d present=%d nulls=%d pages=%d compressed_payload=%d uncompressed_payload=%d value_bytes=%d vectors=%d exceptions=%d zero_width=%d all_exception=%d vector_sizes=%v bit_widths=%v owner_opaque_chunks=%d bits_sha=%x", c.Name, d.rows, d.present, d.rows-d.present, d.pages, d.wire, d.body, d.valueBytes, d.stats.vectors, d.stats.exceptions, d.stats.zeroWidth, d.stats.allException, d.stats.vectorSizes, d.stats.bitWidths, d.opaque, sha256.Sum256(d.vals))
	}
	t.Log("All ALP columns match in-file PLAIN oracle in exact IEEE bits and definition levels; no wire re-encoding or production support claimed.")
}
