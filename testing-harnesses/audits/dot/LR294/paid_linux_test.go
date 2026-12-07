package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type lr293Leaf struct {
	plain, alt []byte
	hot, cold  int
}

func lr293Restore(data []byte) ([]byte, error) {
	var out []byte
	d := new(lr293Decoder)
	for len(data) > 0 {
		if len(data) < 11 {
			return nil, lr293ErrFrame
		}
		n := uint64(binary.LittleEndian.Uint32(data[3:])) + 11
		if n > uint64(len(data)) {
			return nil, lr293ErrFrame
		}
		b, e := d.lr293Decode(data[:n])
		if e != nil {
			return nil, e
		}
		out = append(out, b...)
		data = data[n:]
	}
	return out, nil
}
func lr293Offer(w *lr293Encoder, b []byte) ([]byte, error) {
	var out []byte
	for off := 0; off < len(b); off += lr293MaxItems * 8 {
		p := b[off:min(len(b), off+lr293MaxItems*8)]
		// Freeze the two-decimal representation. Do not try scale 6 or
		// separately select other zlib modes; production pack remains the control.
		f, e := w.lr293Encode(p, 3)
		if e != nil {
			return nil, e
		}
		out = append(out, f...)
	}
	return out, nil
}
func TestLR294PaidPackRate(t *testing.T) {
	dir := os.Getenv("LR294_DATA")
	if dir == "" {
		t.Fatal("frozen corpus required")
	}
	lim := repStructuredParquetLimits()
	for _, label := range []string{"m4-training", "m4-held-out", "noaa-mlo", "har-holdout"} {
		want, e := os.ReadFile(filepath.Join(dir, label+".f64"))
		if e != nil {
			t.Fatal(e)
		}
		leafRoots := map[repPQID]bool{}
		for _, codec := range []string{"none", "snappy"} {
			t.Run(label+"/"+codec, func(t *testing.T) {
				raw, e := os.ReadFile(filepath.Join(dir, label+"-"+codec+".parquet"))
				if e != nil {
					t.Fatal(e)
				}
				stored := map[repPQID][]byte{}
				leafOrder := []repPQID{}
				leaves := map[repPQID]*lr293Leaf{}
				seq := new(bytes.Buffer)
				wire, _, _, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: lim, Target: 4 << 10, ColumnClasses: true}, func(class string, id repPQID, b []byte) error {
					if sha256.Sum256(b) != id {
						return fmt.Errorf("component digest mismatch")
					}
					if old, ok := stored[id]; ok && !bytes.Equal(old, b) {
						return fmt.Errorf("digest closure conflict")
					}
					if _, ok := stored[id]; !ok {
						stored[id] = bytes.Clone(b)
					}
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
				recipe, e := repPQParseRecipe(wire, lim)
				if e != nil {
					t.Fatal(e)
				}
				for _, col := range recipe.Cols {
					if col.Phys != repPQTDouble || !col.HasV {
						t.Fatal("native DOUBLE stream not admitted")
					}
					for _, nr := range col.V.nodes {
						entries, e := repPQparseNode(stored[nr.id], repPQnodeMax*4)
						if e != nil {
							t.Fatal(e)
						}
						for _, entry := range entries {
							b, ok := stored[entry.id]
							if !ok || uint64(len(b)) != 8*entry.items {
								t.Fatal("wrong original leaf geometry")
							}
							seq.Write(b)
							if !leafRoots[entry.id] && codec == "snappy" {
								t.Fatal("different native leaf set for identical values across writers")
							}
							if _, found := leaves[entry.id]; !found {
								leafOrder = append(leafOrder, entry.id)
								leaves[entry.id] = &lr293Leaf{plain: b}
							}
						}
					}
				}
				if codec == "none" {
					for id := range leaves {
						leafRoots[id] = true
					}
				}
				if len(leafRoots) != len(leaves) || !bytes.Equal(seq.Bytes(), want) {
					t.Fatal("different exact original typed values")
				}
				var hot, cold, hotNew, coldNew, changedHot, changedCold, maxLeaf int
				_ = hot
				_ = cold
				_ = hotNew
				_ = coldNew
				_ = changedHot
				_ = changedCold
				h := newPackCompressor()
				coldComp := &packCompressor{native: true, blockLog: 12}
				w := new(lr293Encoder)
				for _, id := range leafOrder {
					l := leaves[id]
					maxLeaf = max(maxLeaf, len(l.plain))
					base, kind := h.encode(l.plain)
					dec, e := decodePackPayload(kind, base, uint32(len(l.plain)), id, nil)
					if e != nil || !bytes.Equal(dec, l.plain) {
						t.Fatalf("hot baseline decode: %v", e)
					}
					l.hot = len(base)
					base, kind = coldComp.encode(l.plain)
					dec, e = decodePackPayload(kind, base, uint32(len(l.plain)), id, nil)
					if e != nil || !bytes.Equal(dec, l.plain) {
						t.Fatalf("cold baseline decode: %v", e)
					}
					l.cold = len(base)
					if !lr294Gate(l.plain) {
						continue
					}
					l.alt, e = lr293Offer(w, l.plain)
					if e != nil {
						t.Fatal(e)
					}
					decoded, e := lr293Restore(l.alt)
					if e != nil || sha256.Sum256(decoded) != id || !bytes.Equal(decoded, l.plain) {
						t.Fatalf("typed exact roundtrip: %v", e)
					}
					hot += l.hot + packRecordBytes
					cold += l.cold + packRecordBytes
					hotNew += min(l.hot, len(l.alt)) + packRecordBytes
					coldNew += min(l.cold, len(l.alt)) + packRecordBytes
					if len(l.alt) < l.hot {
						changedHot++
					}
					if len(l.alt) < l.cold {
						changedCold++
					}
				}
				get := func(id repPQID) ([]byte, error) {
					if l := leaves[id]; l != nil && len(l.alt) > 0 && len(l.alt) < min(l.hot, l.cold) {
						b, e := lr293Restore(l.alt)
						if e != nil {
							return nil, e
						}
						if sha256.Sum256(b) != id {
							return nil, fmt.Errorf("component validation mismatch")
						}
						return b, nil
					}
					if b, ok := stored[id]; ok && sha256.Sum256(b) == id {
						return b, nil
					}
					return nil, fmt.Errorf("native component %x absent", id)
				}
				var got bytes.Buffer
				if e = repPQDecode(&got, wire, get, lim); e != nil || !bytes.Equal(got.Bytes(), raw) {
					t.Fatalf("original whole object replay: %v", e)
				}
				for k := 0; k < 16; k++ {
					n := min(1024, len(raw))
					off := (k * 104729) % (len(raw) - n + 1)
					got.Reset()
					_, e = repPQDecodeRange(&got, wire, get, int64(off), int64(n), lim)
					if e != nil || !bytes.Equal(got.Bytes(), raw[off:off+n]) {
						t.Fatalf("original range replay: %v", e)
					}
				}
				lr294Price(t, label, codec, stored, leaves, wire)
			})
		}
	}
}

func lr294Gate(b []byte) bool {
	n := len(b) / 8
	if n < 32 {
		return false
	}
	count := 0
	for j := range 16 {
		u := binary.LittleEndian.Uint64(b[(j*(n-1)/15)*8:])
		v := math.Float64frombits(u)
		if math.Abs(v) <= float64(1<<53)/100 {
			scaled := math.RoundToEven(v * 100)
			if math.Float64bits(scaled/100) == u {
				count++
			}
		}
	}
	return count >= 14
}

func lr294Price(t *testing.T, label, writer string, all map[repPQID][]byte, leaves map[repPQID]*lr293Leaf, wire []byte) {
	cands := make([]compactCandidate, 0, len(all))
	for id, v := range all {
		cands = append(cands, compactCandidate{sum: id, size: int64(len(v))})
	}
	for i := range cands {
		cands[i].rank = 1
	}
	// Exact hash ordering for deterministic context training.
	slices.SortFunc(cands, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
	read := func(id [32]byte) ([]byte, error) {
		b, ok := all[id]
		if !ok {
			return nil, fmt.Errorf("member absent")
		}
		return b, nil
	}
	hp := newPackCompressor()
	hd := chooseSmallRecordContext(cands, read, hp)
	if hd != nil {
		hp.preset = true
		hp.blk = hd
	}
	cd := selectNativeDict(cands, read, nativeDictMaxBytes)
	cp := &packCompressor{native: true, blockLog: 12, blk: cd}
	h0 := newPackCompressor()
	c0 := &packCompressor{native: true, blockLog: 12}
	mk := func(d *packDict) packDictFunc {
		if d == nil {
			return nil
		}
		return func(id [32]byte) (packDictValue, error) {
			if id != d.sha || sha256.Sum256(d.data) != id {
				return packDictValue{}, fmt.Errorf("invalid paid dictionary")
			}
			v := packDictValue{data: d.data, model: d.model}
			if d.model != nil {
				v.wins = newDictWins(d.data)
			}
			return v, nil
		}
	}
	hpGet, cpGet := mk(hd), mk(cd)
	recipeCost := len(wire) + packFixedBytes
	h0B, c0B, hB, cB, hnew, cnew := recipeCost, recipeCost, recipeCost, recipeCost, recipeCost, recipeCost
	if hd != nil {
		cost := 2*len(hd.data) + len(packDictCopyMagic) + 2*packRecordBytes
		hB += cost
		hnew += cost
	}
	if cd != nil {
		cost := 2*len(cd.stream) + len(nativeDictCopyMagic) + 2*packRecordBytes
		cB += cost
		cnew += cost
	}
	var tries, ch, cc int
	for _, v := range cands {
		b := all[v.sum]
		later := func(enc *packCompressor, d packDictFunc) int {
			x, k := enc.encode(b)
			got, e := decodePackPayloadD(k, x, uint32(len(b)), v.sum, nil, d, true)
			if e != nil || !bytes.Equal(got, b) {
				t.Fatalf("paid original record not exact codec=%d: %v", k, e)
			}
			return len(x) + packRecordBytes
		}
		ph, pc := later(hp, hpGet), later(cp, cpGet)
		hB += ph
		cB += pc
		h0B += later(h0, nil)
		c0B += later(c0, nil)
		h, c := ph, pc
		if l := leaves[v.sum]; l != nil && len(l.alt) > 0 {
			tries++
			k := len(l.alt) + packRecordBytes
			if k <= ph-max(1, len(b)/16) {
				h = k
				ch++
			}
			if k <= pc-max(1, len(b)/16) {
				c = k
				cc++
			}
		}
		hnew += h
		cnew += c
	}
	t.Logf("LR294 family=%s writer=%s leaves=%d attempts=%d valuesPayload=%d packRecords=%d hotIndependent=%d hotPaid=%d hotCandidate=%d hotAccepted=%d hotDict=%t coldIndependent=%d coldPaid=%d coldCandidate=%d coldAccepted=%d coldDict=%t", label, writer, len(leaves), tries, len(wire), len(all), h0B, hB, hnew, ch, hd != nil, c0B, cB, cnew, cc, cd != nil)
}
