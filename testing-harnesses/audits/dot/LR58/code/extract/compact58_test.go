package main

// compactBlock58 preserves the native recipe's discriminants. Do not charge
// every block for empty fields of other compression codecs.
func lr58CompactEncode(out []byte, b repSSBlockRec, form repSSForm) []byte {
	out = lr58Var(out, b.CSize)
	out = append(out, b.Trailer[:]...)
	if form == repSSFormBlocks {
		out = lr58Var(out, b.Decoded)
	} else {
		v := uint64(b.Entries) << 1
		if b.Explicit != nil {
			v++
		}
		out = lr58Var(out, v)
		if b.Explicit != nil {
			out = lr58Var(out, uint64(len(b.Explicit.Restarts)))
			var prev uint32
			for _, x := range b.Explicit.Restarts {
				out = lr58Var(out, uint64(x-prev))
				prev = x
			}
			for _, x := range b.Explicit.Shared {
				out = lr58Var(out, uint64(x))
			}
		}
	}
	switch b.Trailer[0] {
	case repSSCompNone:
	case repSSCompSnappy:
		if b.Pred != 0 {
			out = lr58Var(out, uint64(b.Pred-1))
		} else {
			out = lr58Var(out, uint64(len(b.Cmds))+3)
			out = append(out, b.Cmds...)
		}
	case repSSCompZstd:
		out = lr58Blob(out, b.Zstd)
	case repSSCompLZ4, repSSCompLZ4HC:
		out = lr58Blob(out, b.LZ4)
	default:
		panic("native compression kind")
	}
	return out
}

func (r *lr58R) compact(l repSSLimits, form repSSForm) (repSSBlockRec, error) {
	var b repSSBlockRec
	b.CSize = r.u()
	copy(b.Trailer[:], r.take(repSStrailerLen))
	if b.CSize > uint64(l.MaxBlockBytes) {
		return b, lr58Bad
	}
	if form == repSSFormBlocks {
		b.Decoded = r.u()
		if b.Decoded > uint64(l.MaxDecoded) {
			return b, lr58Bad
		}
	} else {
		v := r.u()
		if v>>1 > uint64(l.MaxEntries) {
			return b, lr58Bad
		}
		b.Entries = uint32(v >> 1)
		if v&1 != 0 {
			n := r.u()
			if n > uint64(len(r.p)) || n > uint64(b.Entries)+1 {
				return b, lr58Bad
			}
			e := &repSSExplicit{Restarts: make([]uint32, n)}
			var prev uint64
			for i := range e.Restarts {
				k := r.u()
				if k > uint64(b.Entries)-prev {
					return b, lr58Bad
				}
				prev += k
				e.Restarts[i] = uint32(prev)
			}
			if uint64(b.Entries) > uint64(len(r.p)) {
				return b, lr58Bad
			}
			e.Shared = make([]uint32, b.Entries)
			for i := range e.Shared {
				k := r.u()
				if k > uint64(l.MaxRecordBytes) {
					return b, lr58Bad
				}
				e.Shared[i] = uint32(k)
			}
			b.Explicit = e
		}
	}
	switch b.Trailer[0] {
	case repSSCompNone:
	case repSSCompSnappy:
		z := r.u()
		if z < 3 {
			b.Pred = uint8(z) + 1
		} else {
			b.Cmds = r.take(z - 3)
		}
	case repSSCompZstd:
		b.Zstd = r.take(r.u())
	case repSSCompLZ4, repSSCompLZ4HC:
		b.LZ4 = r.take(r.u())
	default:
		return b, lr58Bad
	}
	if r.bad {
		return b, lr58Bad
	}
	return b, nil
}
