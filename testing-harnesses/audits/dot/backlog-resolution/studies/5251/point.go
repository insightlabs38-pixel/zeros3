package main

import (
	"container/list"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
)

type keyPointNG struct {
	path   string
	off, n int64
}
type cachePointNG struct {
	k      keyPointNG
	b      []byte
	charge int64
}
type pointsNG struct {
	r                                      *readerNG
	exact                                  map[keyPointNG]*list.Element
	order                                  *list.List
	rawCharge, rawPeak, rawCap             int64
	decoded                                map[[3]int64][]byte
	decodedCharge, decodedPeak, decodedCap int64
	encodedOnly, freeze                    bool
	rawHits, decodedHits                   int
}

func newPointsNG(r *readerNG, rawCap, decodedCap int64) *pointsNG {
	r.stats = statsNG{}
	r.cache = map[string]map[uint64]rangeNG{}
	r.cacheCharge = 0
	return &pointsNG{r: r, exact: map[keyPointNG]*list.Element{}, order: list.New(), rawCap: rawCap, decoded: map[[3]int64][]byte{}, decodedCap: decodedCap}
}
func (p *pointsNG) read(path string, off, n int64) ([]byte, error) {
	k := keyPointNG{path, off, n}
	if e := p.exact[k]; e != nil {
		p.rawHits++
		p.order.MoveToFront(e)
		return e.Value.(cachePointNG).b, nil
	}
	b, e := p.r.read(path, off, n)
	if e != nil {
		return nil, e
	}
	cost := n + int64(len(path)) + 96
	if cost > 0 && cost <= p.rawCap && (!p.freeze || cost <= p.rawCap-p.rawCharge) {
		for p.rawCharge > p.rawCap-cost {
			last := p.order.Back()
			v := last.Value.(cachePointNG)
			delete(p.exact, v.k)
			p.rawCharge -= v.charge
			p.order.Remove(last)
		}
		p.exact[k] = p.order.PushFront(cachePointNG{k, b, cost})
		p.rawCharge += cost
		p.rawPeak = max(p.rawPeak, p.rawCharge)
	}
	return b, nil
}
func (p *pointsNG) point(pos [3]int64) ([]byte, error) {
	r := p.r
	var g, local, start, shape [3]int64
	for i := range 3 {
		if pos[i] < 0 || pos[i] >= r.scale.Size[i] {
			return nil, ngErr("point bounds")
		}
		g[i] = pos[i] / r.scale.Chunks[0][i]
		start[i] = g[i] * r.scale.Chunks[0][i]
		local[i] = pos[i] - start[i]
		shape[i] = min(r.scale.Size[i]-start[i], r.scale.Chunks[0][i])
	}
	if r.scale.Sharding != nil && r.scale.Sharding.DataCodec == "gzip" {
		b, ok := p.decoded[g]
		if ok {
			p.decodedHits++
		} else {
			var e error
			if p.encodedOnly {
				path, span, found, er := r.locate(g)
				if er != nil {
					return nil, er
				}
				if !found {
					r.stats.Missing++
					n, er := mulNG(shape[0], shape[1], shape[2], r.elem, r.channels)
					if er != nil || n > r.decodeLimit || n > math.MaxInt {
						return nil, ngErr("missing chunk size")
					}
					b = make([]byte, int(n))
				} else {
					raw, er := p.read(path, span.off, span.n)
					if er != nil {
						return nil, er
					}
					b, er = decodeNG(raw, r.scale.Sharding.DataCodec, r.decodeLimit)
					if er != nil {
						return nil, er
					}
					if r.scale.Encoding == "compressed_segmentation" {
						b, er = rawSegNG(b, shape, r.scale.Block, r.elem, r.decodeLimit)
						if er != nil {
							return nil, er
						}
					}
					n, er := mulNG(shape[0], shape[1], shape[2], r.channels, r.elem)
					if er != nil || int64(len(b)) != n {
						return nil, ngErr("chunk size")
					}
				}
			} else {
				b, shape, e = r.chunk(g)
				if e != nil {
					return nil, e
				}
			}
			cost := int64(len(b)) + 96
			if !p.encodedOnly && cost <= p.decodedCap-p.decodedCharge {
				p.decoded[g] = b
				p.decodedCharge += cost
				p.decodedPeak = max(p.decodedPeak, p.decodedCharge)
			}
		}
		n, e := mulNG(r.elem, r.channels)
		if e != nil || n > math.MaxInt {
			return nil, ngErr("point width")
		}
		out := make([]byte, int(n))
		for c := int64(0); c < r.channels; c++ {
			i := r.elem * (local[0] + shape[0]*(local[1]+shape[1]*(local[2]+shape[2]*c)))
			copy(out[c*r.elem:(c+1)*r.elem], b[i:i+r.elem])
		}
		return out, nil
	}
	var path string
	var s rangeNG
	if r.scale.Sharding != nil {
		var ok bool
		var e error
		path, s, ok, e = r.locate(g)
		if e != nil {
			return nil, e
		}
		if !ok {
			r.stats.Missing++
			return make([]byte, int(r.channels*r.elem)), nil
		}
	} else {
		end := [3]int64{start[0] + shape[0], start[1] + shape[1], start[2] + shape[2]}
		o := r.scale.Offset
		path = r.scale.Key + "/" + fmt.Sprintf("%d-%d_%d-%d_%d-%d", start[0]+o[0], end[0]+o[0], start[1]+o[1], end[1]+o[1], start[2]+o[2], end[2]+o[2])
		size, e := r.src.size(path)
		if errors.Is(e, os.ErrNotExist) {
			r.stats.Missing++
			return make([]byte, int(r.channels*r.elem)), nil
		}
		if e != nil {
			return nil, e
		}
		s = rangeNG{0, size}
	}
	part := func(o, n int64) ([]byte, error) {
		if o < 0 || n < 0 || o > s.n || n > s.n-o {
			return nil, ngErr("point chunk span")
		}
		return p.read(path, s.off+o, n)
	}
	if r.scale.Encoding == "raw" {
		need, e := mulNG(shape[0], shape[1], shape[2], r.channels, r.elem)
		if e != nil || need != s.n {
			return nil, ngErr("raw point chunk size")
		}
		out := make([]byte, int(r.channels*r.elem))
		for c := int64(0); c < r.channels; c++ {
			o := r.elem * (local[0] + shape[0]*(local[1]+shape[1]*(local[2]+shape[2]*c)))
			b, e := part(o, r.elem)
			if e != nil {
				return nil, e
			}
			copy(out[c*r.elem:(c+1)*r.elem], b)
		}
		return out, nil
	}
	h, e := part(0, 4)
	if e != nil || binary.LittleEndian.Uint32(h) != 1 {
		return nil, ngErr("channel header")
	}
	block := r.scale.Block
	var grid, bc, lc [3]int64
	for i := range 3 {
		grid[i] = 1 + (shape[i]-1)/block[i]
		bc[i] = local[i] / block[i]
		lc[i] = local[i] % block[i]
	}
	headers, e := mulNG(grid[0], grid[1], grid[2], 8)
	if e != nil || headers > s.n-4 {
		return nil, ngErr("block grid")
	}
	h, e = part(4+8*(bc[0]+grid[0]*(bc[1]+grid[1]*bc[2])), 8)
	if e != nil {
		return nil, e
	}
	a, b := binary.LittleEndian.Uint32(h), binary.LittleEndian.Uint32(h[4:])
	lut := int64(a&0xffffff) * 4
	width := int64(a >> 24)
	values := int64(b) * 4
	if width != 0 && width != 1 && width != 2 && width != 4 && width != 8 && width != 16 && width != 32 || lut < headers || lut > s.n-4-r.elem {
		return nil, ngErr("block header")
	}
	var idx uint64
	if width > 0 {
		n, e := mulNG(block[0], block[1], block[2], width)
		if e != nil || n > math.MaxInt64-31 || values < headers || values > s.n-4-4*((n+31)/32) {
			return nil, ngErr("block indices")
		}
		bit := width * (lc[0] + block[0]*(lc[1]+block[1]*lc[2]))
		word, e := part(4+values+4*(bit/32), 4)
		if e != nil {
			return nil, e
		}
		idx = (uint64(binary.LittleEndian.Uint32(word)) >> uint(bit%32)) & maskNG(int(width))
	}
	return part(4+lut+int64(idx)*r.elem, r.elem)
}
