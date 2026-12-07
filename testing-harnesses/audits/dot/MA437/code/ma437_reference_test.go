package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"sort"
)

func ma437Reference(w io.Writer, rec *repSSRecipe, get repSSGetter, off, n int64, lim repSSLimits) (repSSRangeStats, error) {
	var st repSSRangeStats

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
	// physical offsets of the blocks
	starts := make([]int64, len(rec.Blocks)+1)
	for i := range rec.Blocks {
		starts[i+1] = starts[i] + int64(rec.Blocks[i].CSize) + repSStrailerLen
	}
	first := sort.Search(len(rec.Blocks), func(i int) bool { return starts[i+1] > off })
	cur := &repSScursor{rec: rec, get: get, lim: lim, S: rec.Form.streams(), st: &st}
	var bw repSSBlockWriter
	var key []byte
	var payload bytes.Buffer
	if rec.Form != repSSFormBlocks && first < len(rec.Blocks) && off < dataEnd && n > 0 {
		var r0 int64
		for i := 0; i < first; i++ {
			r0 += int64(rec.Blocks[i].Entries)
		}
		// locate the group of record r0 and skip to it
		var acc int64
		g := 0
		for g < len(rec.Groups) && acc+int64(rec.Groups[g]) <= r0 {
			acc += int64(rec.Groups[g])
			g++
		}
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
			b, err := get(rec.Digests[bi])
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
		t, err := get(rec.Digests[len(rec.Digests)-1])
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
