package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"reflect"
	"sort"
)

type repSSIndexed252Stock struct {
	rec    *repSSRecipe
	starts []int64 // starts[i]: table offset of block i; starts[len(Blocks)]: end of the data blocks
	before []int64 // before[i]: records in blocks [0, i)
	groups []int64 // groups[g]: records in groups [0, g); groups[len(Groups)]: every record
}

func repSSIndex252Stock(rec *repSSRecipe) *repSSIndexed252Stock {
	x := &repSSIndexed252Stock{rec: rec, starts: make([]int64, len(rec.Blocks)+1), before: make([]int64, len(rec.Blocks)+1), groups: make([]int64, len(rec.Groups)+1)}
	for i := range rec.Blocks {
		x.starts[i+1] = x.starts[i] + int64(rec.Blocks[i].CSize) + repSStrailerLen
		x.before[i+1] = x.before[i] + int64(rec.Blocks[i].Entries)
	}
	for g, k := range rec.Groups {
		x.groups[g+1] = x.groups[g] + int64(k)
	}
	return x
}

// retained is the memory an indexed recipe keeps: the recipe bytes its block recipes alias, the parsed slices and
// the position tables.
func (x *repSSIndexed252Stock) retained(raw int) int64 {
	r := x.rec
	n := int64(raw) + 1024 + int64(cap(r.Blocks))*int64(reflect.TypeFor[repSSBlockRec]().Size()) + 8*int64(cap(r.Trailers)) +
		4*int64(cap(r.Groups)) + 32*int64(cap(r.Digests)) + 8*int64(len(x.starts)+len(x.before)+len(x.groups))
	for i := range r.Blocks {
		if e := r.Blocks[i].Explicit; e != nil {
			n += 64 + 4*int64(cap(e.Restarts)+cap(e.Shared))
		}
	}
	return n
}

// repSSdecodeIndexed is DecodeRange over an indexed recipe: the first block and the group holding its first
// record are found by binary search, nothing else of the recipe is walked.
func repSSdecodeIndexed252Stock(w io.Writer, x *repSSIndexed252Stock, get repSSGetterAt, off, n int64, lim repSSLimits) (repSSRangeStats, error) {
	var st repSSRangeStats
	lim = lim.norm()
	rec := x.rec
	if off < 0 || off > rec.Size {
		return st, repSSErrLimit
	}
	if n < 0 || n > rec.Size-off {
		n = rec.Size - off
	}
	if n == 0 {
		return st, nil
	}
	end := off + n
	dataEnd := rec.Size - rec.TailLen
	starts := x.starts
	first := sort.Search(len(rec.Blocks), func(i int) bool { return starts[i+1] > off })
	cur := &repSScursor{rec: rec, get: get, lim: lim, S: rec.Form.streams(), st: &st}
	var bw repSSBlockWriter
	var key []byte
	var payload bytes.Buffer
	if rec.Form != repSSFormBlocks && first < len(rec.Blocks) && off < dataEnd && n > 0 {
		r0 := x.before[first]
		// locate the group of record r0 (the first whose records end after it) and skip to it
		g := sort.Search(len(rec.Groups), func(i int) bool { return x.groups[i+1] > r0 })
		acc := x.groups[g]
		if g < len(rec.Groups) {
			if err := cur.load(g); err != nil {
				return st, err
			}
			cur.rix = acc
			for ; acc < r0; acc++ {
				if _, _, _, err := cur.next(); err != nil {
					return st, err
				}
			}
		}
	}
	var written int64
	pos := starts[first]
	lastBlock := -1
	for bi := first; bi < len(rec.Blocks) && pos < end && pos < dataEnd; bi++ {
		bl := &rec.Blocks[bi]
		var raw []byte
		if rec.Form == repSSFormBlocks {
			b, err := get(bi, rec.Digests[bi])
			if err != nil {
				return st, err
			}
			st.Components++
			st.Bytes += int64(len(b))
			if uint64(len(b)) != bl.Decoded {
				return st, repSScorrupt("block %d component has %d bytes, recipe says %d", bi, len(b), bl.Decoded)
			}
			raw = b
		} else {
			bw.Reset()
			r := int(rec.RestartInterval)
			ri := 0
			for i := 0; i < int(bl.Entries); i++ {
				uk, tr, val, err := cur.next()
				if err != nil {
					return st, err
				}
				key = append(append(key[:0], uk...), 0, 0, 0, 0, 0, 0, 0, 0)
				binary.LittleEndian.PutUint64(key[len(uk):], tr)
				restart, shared := false, -1
				if ex := bl.Explicit; ex != nil {
					if ri < len(ex.Restarts) && int(ex.Restarts[ri]) == i {
						restart = true
						ri++
					}
					shared = int(ex.Shared[i])
				} else {
					if r == 0 {
						return st, repSSrecipeErr("restart interval 0")
					}
					restart = i%r == 0
				}
				if err := bw.Add(key, val, restart, shared); err != nil {
					return st, err
				}
			}
			raw = bw.Finish()
		}
		st.Blocks++
		payload.Reset()
		switch bl.Trailer[0] {
		case repSSCompZstd:
			if err := repSSreplayZstdBlock(&payload, bl.Zstd, raw, lim); err != nil {
				return st, err
			}
		case repSSCompLZ4, repSSCompLZ4HC:
			if err := repSSreplayLZ4Block(&payload, bl.LZ4, raw, lim); err != nil {
				return st, err
			}
		case repSSCompNone:
			payload.Write(raw)
		case repSSCompSnappy:
			switch {
			case bl.Pred == repSSPredGo && len(raw) <= repSNMaxPredict:
				payload.Write(repSNEncodeRef(raw))
			case bl.Pred == repSSPredCPP && len(raw) <= repSNMaxPredict:
				payload.Write(repSNEncodeCPP(raw))
			case bl.Pred == repSSPredCPP15 && len(raw) <= repSNMaxPredict:
				payload.Write(repSNEncodeCPP15(raw))
			case bl.Pred != 0:
				return st, repSSrecipeErr("block %d predicted at %d bytes", bi, len(raw))
			default:
				cmds, err := repSSsnappyCmds(bl, int64(len(raw)), lim)
				if err != nil {
					return st, err
				}
				if err := repSNReplay(&payload, raw, cmds); err != nil {
					return st, err
				}
			}
		default:
			return st, repSSrecipeErr("compression type %d", bl.Trailer[0])
		}
		if uint64(payload.Len()) != bl.CSize {
			return st, repSScorrupt("block %d rebuilt to %d bytes, recipe says %d", bi, payload.Len(), bl.CSize)
		}
		payload.Write(bl.Trailer[:])
		b := payload.Bytes()
		lo, hi := max(off, pos)-pos, min(end, pos+int64(len(b)))-pos
		if hi > lo {
			if _, err := w.Write(b[lo:hi]); err != nil {
				return st, err
			}
			written += hi - lo
		}
		pos += int64(len(b))
		lastBlock = bi
	}
	if rec.Form != repSSFormBlocks && lastBlock == len(rec.Blocks)-1 && len(rec.Blocks) > 0 && cur.started {
		// the whole data region was rebuilt: every record of every group must be consumed
		if cur.left != 0 || cur.g != len(rec.Groups)-1 {
			return st, repSScorrupt("%d records left over", cur.left)
		}
		for s := 0; s < cur.S; s++ {
			if len(cur.comp[s]) != 0 {
				return st, repSScorrupt("last group has trailing bytes")
			}
		}
	}
	if end > dataEnd && n > 0 {
		t, err := get(len(rec.Digests)-1, rec.Digests[len(rec.Digests)-1])
		if err != nil {
			return st, err
		}
		st.Components++
		st.Bytes += int64(len(t))
		if int64(len(t)) != rec.TailLen {
			return st, repSScorrupt("tail component has %d bytes, recipe says %d", len(t), rec.TailLen)
		}
		lo := max(off, dataEnd) - dataEnd
		if _, err := w.Write(t[lo : end-dataEnd]); err != nil {
			return st, err
		}
		written += end - dataEnd - lo
	}
	if written != n {
		return st, repSScorrupt("wrote %d of %d bytes", written, n)
	}
	return st, nil
}
