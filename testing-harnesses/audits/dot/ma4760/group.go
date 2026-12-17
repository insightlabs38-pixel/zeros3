// remoteRawCarryReader serves one physically contiguous, cold raw,
// exclusively staged batch from a sealed remote source. The entire
// batch is either eligible or unchanged; regular lookups remain the
// source of truth after any mismatch or read failure.
func (s *Store) remoteRawCarryReader(batch []compactCandidate, fallback func([32]byte) ([]byte, error)) func([32]byte) ([]byte, error) {
	const maxRange = 128 << 10
	if len(batch) < 2 {
		return fallback
	}
	type item struct {
		entry packEntry
		lo, hi int64
	}
	st := s.packSnap()
	itemAt := func(c compactCandidate) (item, *remoteBody, bool) {
		var small [4]packLoc
		locs := st.appendLocs(small[:0], c.sum)
		if len(locs) != 1 {
			return item{}, nil, false
		}
		l := locs[0]
		p := st.packs[l.pack]
		if l.tier != tierCold || l.codec != packCodecRaw || p.open || int64(l.stored) != c.size || st.isGone(uint32(l.pack)) {
			return item{}, nil, false
		}
		src := remoteBodyAt(p.path)
		if src == nil || s.chunkRetired(c.sum) {
			return item{}, nil, false
		}
		if _, err := os.Lstat(s.chunkPath(c.sum)); !errors.Is(err, fs.ErrNotExist) {
			return item{}, nil, false // maintain the standard loose-copy priority
		}
		e := st.locEntry(c.sum, l)
		lo, hi := int64(e.off)-e.recHdr(), int64(e.off)+int64(e.stored)
		if lo < packHeaderSize || hi > src.side.IndexOffset || hi-lo > maxRange {
			return item{}, nil, false
		}
		return item{e, src.side.Offset + lo, src.side.Offset + hi}, src, true
	}
	first, body, ok := itemAt(batch[0])
	if !ok {
		return fallback
	}
	want := make([]item, len(batch))
	want[0] = first
	canGroup := false
	for i := 1; i < len(batch); i++ {
		r, src, ok := itemAt(batch[i])
		if !ok || src != body || r.lo != want[i-1].hi {
			return fallback
		}
		if r.hi-want[i-1].lo <= maxRange {
			canGroup = true
		}
		want[i] = r
	}
	if !canGroup {
		return fallback
	}
	var at, end int
	var base int64
	var buf []byte
	return func(sum [32]byte) ([]byte, error) {
		if at >= len(want) || want[at].entry.sha != sum || s.packSnap() != st || s.chunkRetired(sum) {
			at = len(want)
			return fallback(sum)
		}
		if at == end {
			end = at + 1
			base = want[at].lo
			for end < len(want) && want[end].hi-base <= maxRange {
				end++
			}
			n := want[end-1].hi - base
			buf = slices.Grow(buf[:0], int(n))[:n]
			rs, err := remoteStoreFor(body.root)
			if err == nil {
				err = rs.readAt(body.side.Key, body.side.ObjectSize, buf, base, false)
			}
			if err != nil {
				at = len(want)
				return fallback(sum)
			}
			for _, r := range want[at:end] {
				got := buf[r.lo-base : r.hi-base]
				e := r.entry
				if !packRecordHeaderOK(got, e) || sha256.Sum256(got[e.recHdr():]) != e.sha {
					at = len(want)
					return fallback(sum)
				}
			}
		}
		r := want[at]
		at++
		return buf[r.lo+r.entry.recHdr()-base : r.hi-base], nil
	}
}
