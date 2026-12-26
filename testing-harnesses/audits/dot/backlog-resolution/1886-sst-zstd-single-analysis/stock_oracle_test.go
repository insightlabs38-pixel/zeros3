package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
)

func stockSSEncode1886(r io.ReaderAt, size int64, opt repSSOptions, emit repSSEmit) ([]byte, repSSSizes, repSSStats, error) {
	lim := opt.Limits.norm()
	var st repSSStats
	var retained int64
	t, err := repSSOpen(r, size, lim)
	if err != nil {
		return nil, repSSSizes{}, st, err
	}
	if err := t.Reject(); err != nil {
		return nil, repSSSizes{}, st, err
	}
	if opt.Form > repSSmaxForm {
		return nil, repSSSizes{}, st, repSSunsupported("form %d", opt.Form)
	}
	st.Footer = t.Footer
	rec := &repSSRecipe{Form: opt.Form, Size: size, TailLen: size - t.DataEnd}
	if rec.TailLen > lim.MaxTail {
		return nil, repSSSizes{}, st, repSSErrLimit
	}
	logical := opt.Form != repSSFormBlocks
	if logical {
		ri, err := repSSrestartInterval(r, size, t, lim)
		if err != nil {
			return nil, repSSSizes{}, st, err
		}
		rec.RestartInterval = uint32(ri)
		st.RestartInterval = ri
	}
	lz4an := &hcLz4z3Analyzer{GiveUp: 16} // one producer profile per table
	gb := &repSSgroupBuilder{form: opt.Form, emit: emit, rec: rec, st: &st}
	var (
		keys  []byte
		koff  []int
		vals  [][]byte
		bw    repSSBlockWriter
		check bytes.Buffer
	)
	for _, h := range t.Blocks {
		rb, err := repSSReadBlock(r, size, h, t.Footer.Checksum, true, lim)
		if err != nil {
			return nil, repSSSizes{}, st, err
		}
		var dec []byte
		var cmds []repSNCmd
		bl := repSSBlockRec{CSize: h.Size, Trailer: rb.Trailer}
		if rb.Comp() == repSSCompLZ4 || rb.Comp() == repSSCompLZ4HC { // decode and recipe in one pass
			dec, bl.LZ4, err = repSSanalyzeLZ4Block(rb.Payload, lim, lz4an)
			if err == nil {
				st.LZ4Kinds[repSSlz4Kind(bl.LZ4)]++
			}
		} else {
			dec, cmds, err = repSSDecodeBlock(rb, lim)
		}
		if err != nil {
			return nil, repSSSizes{}, st, err
		}
		st.Blocks++
		st.CompBlocks[rb.Comp()&7]++
		st.DataBytes += int64(h.Size) + repSStrailerLen
		st.DecodedBytes += int64(len(dec))
		if rb.Comp() == repSSCompZstd {
			_, bl.Zstd, err = repSSanalyzeZstdBlock(rb.Payload, lim)
			if err != nil {
				return nil, repSSSizes{}, st, err
			}
		}
		if rb.Comp() == repSSCompSnappy {
			st.SnappyCmds += int64(len(cmds))
			if !opt.NoPredict && len(dec) <= repSNMaxPredict {
				for p, f := range [...]func([]byte) []byte{repSSPredGo: repSNEncodeRef, repSSPredCPP: repSNEncodeCPP, repSSPredCPP15: repSNEncodeCPP15} {
					if f != nil && bytes.Equal(f(dec), rb.Payload) {
						bl.Pred = uint8(p)
						break
					}
				}
			}
			switch {
			case bl.Pred != 0:
			default:
				bl.Cmds = repSNMarshal(cmds)
				check.Reset()
				if err := repSNReplay(&check, dec, cmds); err != nil || !bytes.Equal(check.Bytes(), rb.Payload) {
					return nil, repSSSizes{}, st, repSSunsupported("snappy replay of block at %d is not exact", h.Off)
				}
			}
			st.PredBlocks[bl.Pred]++
		}
		if !logical {
			bl.Decoded = uint64(len(dec))
			id := sha256.Sum256(dec)
			if err := emit("block", id, dec); err != nil {
				return nil, repSSSizes{}, st, err
			}
			st.Components++
			st.ComponentsBytes += int64(len(dec))
			rec.Digests = append(rec.Digests, id)
			if err := repSSRetainBlock(&retained, &bl, lim.MaxRecipe); err != nil {
				return nil, repSSSizes{}, st, err
			}
			rec.Blocks = append(rec.Blocks, bl)
			continue
		}
		keys, koff, vals = keys[:0], koff[:0], vals[:0]
		lay, err := repSSWalkBlock(dec, lim, func(_ int, key, val []byte) error {
			if len(key) < 8 {
				return repSSunsupported("key of %d bytes has no internal-key trailer", len(key))
			}
			koff = append(koff, len(keys))
			keys, err = repStructuredAppendKey(keys, key, lim.MaxDecoded)
			if err != nil {
				return err
			}
			vals = append(vals, val)
			return nil
		})
		if err != nil {
			return nil, repSSSizes{}, st, err
		}
		if st.Records+int64(lay.Entries) > 2<<20 {
			return nil, repSSSizes{}, st, repSSErrLimit
		}

		koff = append(koff, len(keys))
		keyAt := func(i int) []byte { return keys[koff[i]:koff[i+1]] }
		bl.Entries = uint32(lay.Entries)
		derived := lay.derivesFrom(int(rec.RestartInterval), keyAt)
		if derived {
			bw.Reset()
			for i := 0; i < lay.Entries; i++ {
				if bw.Add(keyAt(i), vals[i], i%int(rec.RestartInterval) == 0, -1) != nil {
					derived = false
					break
				}
			}
			derived = derived && bytes.Equal(bw.Finish(), dec)
		}
		if !derived {
			ex := &repSSExplicit{}
			for _, x := range lay.RestartIdx {
				ex.Restarts = append(ex.Restarts, uint32(x))
			}
			for _, x := range lay.Shared {
				ex.Shared = append(ex.Shared, uint32(x))
			}
			bw.Reset()
			ri := 0
			for i := 0; i < lay.Entries; i++ {
				isR := ri < len(lay.RestartIdx) && lay.RestartIdx[ri] == i
				if isR {
					ri++
				}
				if bw.Add(keyAt(i), vals[i], isR, lay.Shared[i]) != nil {
					return nil, repSSSizes{}, st, repSSunsupported("block at %d cannot be rebuilt", h.Off)
				}
			}
			if !bytes.Equal(bw.Finish(), dec) {
				return nil, repSSSizes{}, st, repSSunsupported("block at %d is not canonically encoded", h.Off)
			}
			bl.Explicit = ex
			st.ExplicitBlocks++
		}
		for i := 0; i < lay.Entries; i++ {
			k := keyAt(i)
			uk, tr := k[:len(k)-8], binary.LittleEndian.Uint64(k[len(k)-8:])
			gb.add(uk, tr, vals[i])
			st.Records++
			st.KeyBytes += int64(len(uk))
			st.ValueBytes += int64(len(vals[i]))
			st.TrailerBytes += 8
			if opt.Cutter != nil && opt.Cutter.Cut(uk, len(vals[i])) {
				if err := gb.close(); err != nil {
					return nil, repSSSizes{}, st, err
				}
			}
		}
		if opt.Cutter == nil {
			if err := gb.close(); err != nil {
				return nil, repSSSizes{}, st, err
			}
		}
		if err := repSSRetainBlock(&retained, &bl, lim.MaxRecipe); err != nil {
			return nil, repSSSizes{}, st, err
		}
		rec.Blocks = append(rec.Blocks, bl)
	}
	if err := gb.close(); err != nil {
		return nil, repSSSizes{}, st, err
	}
	tail := make([]byte, rec.TailLen)
	if err := repSSreadFull(r, tail, t.DataEnd); err != nil {
		return nil, repSSSizes{}, st, err
	}
	id := sha256.Sum256(tail)
	if err := emit("tail", id, tail); err != nil {
		return nil, repSSSizes{}, st, err
	}
	st.Components++
	st.ComponentsBytes += int64(len(tail))
	st.TailBytes = int64(len(tail))
	rec.Digests = append(rec.Digests, id)
	b, sz := rec.Marshal()
	if _, err := repSSParseRecipe(b, lim); err != nil {
		return nil, repSSSizes{}, st, err
	}
	return b, sz, st, nil
}
