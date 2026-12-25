package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type pq288Mini struct {
	width int
	pad   []uint64
}
type pq288Block struct {
	min   int64
	minis []pq288Mini
}
type pq288Layout struct {
	per, block, minis, count int
	blocks                   []pq288Block
}

func pq288Decode(data []byte, count, width int) ([]int64, pq288Layout, error) {
	var l pq288Layout
	p := data
	uv := func() (uint64, error) {
		v, n := binary.Uvarint(p)
		if n <= 0 {
			return 0, fmt.Errorf("uvarint")
		}
		p = p[n:]
		return v, nil
	}
	sv := func() (int64, error) {
		v, n := binary.Varint(p)
		if n <= 0 {
			return 0, fmt.Errorf("varint")
		}
		p = p[n:]
		return v, nil
	}
	block, e := uv()
	if e != nil || block == 0 || block > 65536 || block%128 != 0 {
		return nil, l, fmt.Errorf("block")
	}
	minis, e := uv()
	if e != nil || minis == 0 || minis > block || block%minis != 0 || (block/minis)%32 != 0 {
		return nil, l, fmt.Errorf("minis")
	}
	n, e := uv()
	if e != nil || n != uint64(count) || count < 1 || count > 1<<20 {
		return nil, l, fmt.Errorf("count")
	}
	first, e := sv()
	if e != nil {
		return nil, l, e
	}
	l = pq288Layout{per: int(block / minis), block: int(block), minis: int(minis), count: count}
	v := []int64{first}
	for len(v) < count {
		mind, e := sv()
		if e != nil || len(p) < l.minis {
			return nil, l, fmt.Errorf("min delta")
		}
		b := pq288Block{min: mind}
		widths := bytes.Clone(p[:l.minis])
		p = p[l.minis:]
		for _, w := range widths {
			if int(w) > width {
				return nil, l, fmt.Errorf("width")
			}
			ln := l.per * int(w) / 8
			if ln > len(p) {
				return nil, l, fmt.Errorf("block bytes")
			}
			packed := p[:ln]
			p = p[ln:]
			m := pq288Mini{width: int(w)}
			for j := 0; j < l.per; j++ {
				var x uint64
				for bit := 0; bit < int(w); bit++ {
					at := j*int(w) + bit
					x |= uint64((packed[at/8]>>uint(at%8))&1) << uint(bit)
				}
				if len(v) == count {
					m.pad = append(m.pad, x)
					continue
				}
				x += uint64(mind) + uint64(v[len(v)-1])
				if width == 32 {
					v = append(v, int64(int32(x)))
				} else {
					v = append(v, int64(x))
				}
			}
			b.minis = append(b.minis, m)
		}
		l.blocks = append(l.blocks, b)
	}
	if len(p) != 0 {
		return nil, l, fmt.Errorf("trailing DBP bytes %d", len(p))
	}
	return v, l, nil
}
func pq288Encode(v []int64, l pq288Layout, width int) ([]byte, error) {
	if len(v) != l.count {
		return nil, fmt.Errorf("count")
	}
	out := binary.AppendUvarint(nil, uint64(l.block))
	out = binary.AppendUvarint(out, uint64(l.minis))
	out = binary.AppendUvarint(out, uint64(l.count))
	out = binary.AppendVarint(out, v[0])
	i := 1
	for _, b := range l.blocks {
		out = binary.AppendVarint(out, b.min)
		for _, m := range b.minis {
			out = append(out, byte(m.width))
		}
		for _, m := range b.minis {
			packed := make([]byte, l.per*m.width/8)
			pad := 0
			for j := 0; j < l.per; j++ {
				var x uint64
				if i < len(v) {
					x = uint64(v[i]) - uint64(v[i-1]) - uint64(b.min)
					if width == 32 {
						x = uint64(uint32(x))
					}
					i++
				} else {
					if pad >= len(m.pad) {
						return nil, fmt.Errorf("padding")
					}
					x = m.pad[pad]
					pad++
				}
				if m.width < 64 && x>>uint(m.width) != 0 {
					return nil, fmt.Errorf("delta fit")
				}
				for bit := 0; bit < m.width; bit++ {
					at := j*m.width + bit
					packed[at/8] |= byte(x>>uint(bit)&1) << uint(at%8)
				}
			}
			if pad != len(m.pad) {
				return nil, fmt.Errorf("trailing padding")
			}
			out = append(out, packed...)
		}
	}
	if i != len(v) {
		return nil, fmt.Errorf("unused values")
	}
	return out, nil
}
func pq288Recipe(l pq288Layout) []byte {
	out := binary.AppendUvarint(nil, uint64(l.block))
	out = binary.AppendUvarint(out, uint64(l.minis))
	for _, b := range l.blocks {
		out = binary.AppendVarint(out, b.min)
		for _, m := range b.minis {
			out = append(out, byte(m.width))
			out = binary.AppendUvarint(out, uint64(len(m.pad)))
			for _, x := range m.pad {
				out = binary.AppendUvarint(out, x)
			}
		}
	}
	return out
}

type pq288Price struct {
	seen                 map[[32]byte]bool
	logical, price, refs int64
}

func (p *pq288Price) add(data []byte) {
	p.refs += 32 + int64(len(binary.AppendUvarint(nil, uint64(len(data)))))
	h := sha256.Sum256(data)
	if !p.seen[h] {
		p.seen[h] = true
		p.logical += int64(len(data))
		p.price += packPriceLen(data) + packRecordBytes
	}
}
func TestBacklogPQ288DeltaBinaryV2(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_288_ROOT")
	for _, family := range []string{"Apache_2k", "HDFS_2k", "Linux_2k"} {
		t.Run(family, func(t *testing.T) {
			totals := map[string]*[2]pq288Price{}
			for _, codec := range []string{"NONE", "snappy", "zstd"} {
				raw, e := os.ReadFile(filepath.Join(root, family+"-"+codec+".parquet"))
				if e != nil {
					t.Fatal(e)
				}
				r := bytes.NewReader(raw)
				f, e := repPQOpen(r, int64(len(raw)), repPQLimits{})
				if e != nil {
					t.Fatal(e)
				}
				a := repPQNewAnalyzer(r, f, repPQLimits{})
				rebuild := bytes.Clone(raw)
				valuesByCol := map[string][]byte{}
				pages := 0
				for _, rg := range f.RowGroups {
					for _, c := range rg.Chunks {
						col := f.Columns[c.Col]
						width := 0
						if col.Phys == repPQTInt32 {
							width = 32
						} else if col.Phys == repPQTInt64 {
							width = 64
						} else {
							t.Fatal("numeric type", col.Phys)
						}
						if totals[col.Name] == nil {
							totals[col.Name] = &[2]pq288Price{{seen: map[[32]byte]bool{}}, {seen: map[[32]byte]bool{}}}
						}
						pprice := totals[col.Name]
						e = f.Pages(r, &c, func(pg *repPQPage, hdr []byte) error {
							if pg.Type != repPQPageDataV2 || pg.Enc != repPQEncDeltaBin || pg.RepLen != 0 || pg.DefLen != 0 || pg.NumNulls != 0 {
								return fmt.Errorf("actual producer did not write flat DBP v2")
							}
							body, comp, e := a.PageBody(&c, pg)
							if e != nil {
								return e
							}
							vals, lay, e := pq288Decode(body, int(pg.NumValues), width)
							if e != nil {
								return e
							}
							back, e := pq288Encode(vals, lay, width)
							if e != nil || !bytes.Equal(back, body) {
								return fmt.Errorf("exact DBP values: %v", e)
							}
							payload, e := a.PagePayload(pg, back, comp)
							if e != nil {
								return e
							}
							old, e := repPQReadPayload(r, pg)
							if e != nil || !bytes.Equal(payload, old) {
								return fmt.Errorf("exact native codec %v", e)
							}
							copy(rebuild[pg.PayloadOff():pg.End()], payload)
							var plain []byte
							for _, v := range vals {
								if width == 32 {
									plain = binary.LittleEndian.AppendUint32(plain, uint32(v))
								} else {
									plain = binary.LittleEndian.AppendUint64(plain, uint64(v))
								}
							}
							valuesByCol[col.Name] = append(valuesByCol[col.Name], plain...)
							// Charge separately the logical values, exact layout and the original
							// codec recipe as a conservative JSON representation of native fields.
							code, e := json.Marshal(comp)
							if e != nil {
								return e
							}
							pprice[0].add(old)
							pprice[1].add(plain)
							pprice[1].add(pq288Recipe(lay))
							pprice[1].add(code)
							pages++
							return nil
						})
						if e != nil {
							t.Fatal(codec, col.Name, e)
						}
					}
				}
				if pages == 0 || !bytes.Equal(rebuild, raw) || sha256.Sum256(rebuild) != sha256.Sum256(raw) {
					t.Fatal("exact full Parquet file")
				}
				for name, vals := range valuesByCol {
					want, e := os.ReadFile(filepath.Join(root, family+"-"+name+".raw"))
					if e != nil || !bytes.Equal(vals, want) {
						t.Fatal("independent Arrow semantic values", name, e)
					}
				}
				t.Logf("family=%s codec=%s actual_dbp_pages=%d bytes=%d", family, codec, pages, len(raw))
			}
			for _, name := range []string{"seq", "length", "signed_hash", "signed_hash32"} {
				v := totals[name]
				if v == nil {
					t.Fatal("missing column")
				}
				t.Logf("family=%s col=%s original_raw=%d alternative_raw=%d original_estimate_plus_refs=%d alternative_estimate_plus_refs=%d original_components=%d alternative_components=%d", family, name, v[0].logical, v[1].logical, v[0].price+v[0].refs, v[1].price+v[1].refs, len(v[0].seen), len(v[1].seen))
			}
		})
	}
}
