package main
import("bufio";"context";"encoding/binary";"io")
func decodeZstdStreamStock3621(ctx context.Context, r io.Reader, w io.Writer, want int64, opt repZSLimits) (res zstdStreamDecodeStats, err error) {
	if ctx == nil || r == nil || w == nil {
		return res, repZScorrupt("invalid streaming decoder source")
	}
	if e := ctx.Err(); e != nil {
		return res, e
	}
	lim := opt.fill()
	if want < 0 || want > lim.MaxTotalDecoded {
		return res, repZSlimit("expected decoded size")
	}
	br := bufio.NewReaderSize(zstdDecodeContextReader{ctx, r}, 64<<10)
	var compressed, lits []byte
	var hist repZShistory
	read := func(p []byte) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		n, e := io.ReadFull(br, p)
		res.Consumed += int64(n)
		if e == io.EOF || e == io.ErrUnexpectedEOF {
			return repZScorrupt("truncated stream")
		}
		return e
	}
	for {
		if e := ctx.Err(); e != nil {
			return res, e
		}
		var magic [4]byte
		n, e := io.ReadFull(br, magic[:])
		res.Consumed += int64(n)
		if e == io.EOF {
			if res.Frames == 0 || res.Decoded != want {
				return res, repZScorrupt("stream size")
			}
			return res, nil
		}
		if e == io.ErrUnexpectedEOF {
			return res, repZScorrupt("truncated magic")
		}
		if e != nil {
			return res, e
		}
		if res.Frames >= lim.MaxFrames {
			return res, repZSlimit("frame count")
		}
		res.Frames++
		m := binary.LittleEndian.Uint32(magic[:])
		if m&repZSmagicSkipM == repZSmagicSkip {
			var sz [4]byte
			if e = read(sz[:]); e != nil {
				return res, e
			}
			n := int64(binary.LittleEndian.Uint32(sz[:]))
			if n > lim.MaxSkippable {
				return res, repZSlimit("skippable bytes")
			}
			k, e := io.CopyN(io.Discard, br, n)
			res.Consumed += k
			if e != nil {
				if ctx.Err() != nil {
					return res, ctx.Err()
				}
				return res, repZScorrupt("truncated skippable frame")
			}
			continue
		}
		if m != repZSmagicStd {
			return res, repZScorrupt("unsupported frame magic")
		}
		var header [32]byte
		if e = read(header[:1]); e != nil {
			return res, e
		}
		hn := repZSfhdLen(header[0])
		if hn < 1 || hn > len(header) {
			return res, repZScorrupt("header length")
		}
		if e = read(header[1:hn]); e != nil {
			return res, e
		}
		fh, e := repZSparseFrameHeader(header[:hn], lim)
		if e != nil {
			return res, e
		}
		if fh.hasFCS && fh.fcs > uint64(want-res.Decoded) {
			return res, repZScorrupt("declared content size exceeds expected")
		}
		hist.buf = hist.buf[:0]
		hist.window = fh.window
		hist.total = 0
		hist.shortFrame = 0
		if fh.hasFCS && fh.fcs <= uint64(lim.MaxFrameDecoded) {
			hist.shortFrame = int64(fh.fcs)
		}
		var st repZScodingState
		recent := [3]uint32{1, 4, 8}
		sum := repZSnewXXH64()
		bmax := fh.blockMax()
		var frame int64
		for last := false; !last; {
			if res.Blocks >= lim.MaxBlocks {
				return res, repZSlimit("block count")
			}
			res.Blocks++
			var h [3]byte
			if e = read(h[:]); e != nil {
				return res, e
			}
			v := uint32(h[0]) | uint32(h[1])<<8 | uint32(h[2])<<16
			typ, size := repZSBlockType(v>>1&3), int(v>>3)
			last = v&1 != 0
			if typ == 3 || size > bmax {
				return res, repZScorrupt("block geometry")
			}
			clen := size
			if typ == repZSBlockRLE {
				clen = 1
			}
			compressed = repZSfitBuf(compressed, clen)
			if e = read(compressed); e != nil {
				return res, e
			}
			hist.reserve(bmax)
			start := len(hist.buf)
			switch typ {
			case repZSBlockRaw:
				hist.buf = append(hist.buf, compressed...)
			case repZSBlockRLE:
				for i := 0; i < size; i++ {
					hist.buf = append(hist.buf, compressed[0])
				}
			default:
				x, e := repZSscanBlock(&st, compressed, bmax)
				if e != nil {
					return res, e
				}
				l, e := repZSdecodeLiterals(&x.lit, lits)
				if e != nil {
					return res, e
				}
				if x.lit.mode != repZSlitRaw {
					lits = l
				}
				var trip []repZSseqRec
				if x.seq.n > 0 {
					trip, _, e = repZSdecodeSeqs(&x.seq)
					if e != nil {
						return res, e
					}
				}
				if e = hist.exec(trip, l, &recent, bmax); e != nil {
					return res, e
				}
			}
			out := hist.buf[start:]
			n := int64(len(out))
			frame += n
			if n > want-res.Decoded || frame > lim.MaxFrameDecoded || fh.hasFCS && uint64(frame) > fh.fcs {
				return res, repZScorrupt("decoded size")
			}
			total := res.Decoded + n
			if total > repZSratioSlack && (total-repZSratioSlack-1)/lim.MaxRatio >= res.Consumed {
				return res, repZSlimit("expansion ratio")
			}
			sum.write(out)
			if e := ctx.Err(); e != nil {
				return res, e
			}
			k, e := w.Write(out)
			if e != nil {
				return res, e
			}
			if k != len(out) {
				return res, io.ErrShortWrite
			}
			res.Decoded = total
			hist.total += n
			res.HistoryCap = max(res.HistoryCap, cap(hist.buf))
		}
		if fh.hasFCS && uint64(frame) != fh.fcs {
			return res, repZScorrupt("frame content size")
		}
		if fh.checksum {
			var c [4]byte
			if e = read(c[:]); e != nil {
				return res, e
			}
			if binary.LittleEndian.Uint32(c[:]) != uint32(sum.sum()) {
				return res, repZScorrupt("frame checksum")
			}
		}
	}
}
