package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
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
func TestLR293NativeLeafRate(t *testing.T) {
	dir := os.Getenv("LR293_DATA")
	if dir == "" {
		t.Fatal("frozen corpus required")
	}
	lim := repStructuredParquetLimits()
	for _, label := range []string{"m4-training", "m4-held-out", "noaa-mlo"} {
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
					if l := leaves[id]; l != nil && len(l.alt) < min(l.hot, l.cold) {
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
				t.Logf("LR293 family=%s writer=%s inputSHA=%x valuesSHA=%x leaves=%d components=%d maxLeaf=%d hot=%d hotCandidate=%d eligibleHot=%d cold=%d coldCandidate=%d eligibleCold=%d nonleafWire=%d", label, codec, sha256.Sum256(raw), sha256.Sum256(want), len(leaves), len(stored), maxLeaf, hot, hotNew, changedHot, cold, coldNew, changedCold, len(wire))
			})
		}
	}
}
