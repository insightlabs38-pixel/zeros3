package main

type ma1453Memo struct {
	writer                *packCompressor
	m                     map[[32]byte]bool
	legacy, cover, reused int
	n, cursor, mode       int
	byOrdinal             [2 * packDictRecords]uint8
}

func (m *ma1453Memo) mark(h [32]byte, ord int, ok bool) {
	if m.m != nil {
		m.m[h] = ok
	}
	if m.mode == 3 {
		m.byOrdinal[ord] = 1
		if ok {
			m.byOrdinal[ord] = 2
		}
	}
}

func (m *ma1453Memo) compressible(w *packCompressor, h [32]byte, pos int, b []byte) bool {
	if ok, hit := m.m[h]; hit {
		m.reused++
		return ok
	}
	if m.mode == 3 {
		k := min(2*packDictRecords, m.n)
		for m.cursor < k && m.cursor*m.n/k < pos {
			m.cursor++
		}
		if m.cursor < k && m.cursor*m.n/k == pos {
			if v := m.byOrdinal[m.cursor]; v != 0 {
				m.reused++
				return v == 2
			}
		}
	}

	m.cover++
	_, codec := w.encodeIndependent(b[:min(len(b), 8<<10)])
	return codec == packCodecDeflate
}

func ma1453Legacy(batch []compactCandidate, read func([32]byte) ([]byte, error), perf *ma1453Memo, reuse bool) []byte {
	k := min(2*packDictRecords, len(batch))
	recs := make([][]byte, 0, k)
	var probe *packCompressor
	if reuse && perf.writer != nil {
		probe = perf.writer
	} else {
		probe = newPackCompressor()
	}
	if reuse {
		perf.writer = probe
	}
	for i := range k {
		data, err := read(batch[i*len(batch)/k].sum)
		if err != nil || len(data) <= 1<<packBlockMinLog {
			continue
		}
		perf.legacy++
		if _, codec := probe.encodeIndependent(data[:min(len(data), 8<<10)]); codec == packCodecDeflate {
			perf.mark(batch[i*len(batch)/k].sum, i, true)
			recs = append(recs, data)
		} else {
			perf.mark(batch[i*len(batch)/k].sum, i, false)
		}
	}
	if len(recs) > packDictRecords {
		thin := make([][]byte, packDictRecords)
		for i := range thin {
			thin[i] = recs[i*len(recs)/packDictRecords]
		}
		recs = thin
	}
	return trainPackDict(recs)
}

func ma1453Cover(batch []compactCandidate, read func([32]byte) ([]byte, error), total int, perf *ma1453Memo, reuse bool) [][]byte {
	k := min(nativeDictSampleRecords, len(batch))
	var probe *packCompressor
	if reuse && perf.writer != nil {
		probe = perf.writer
	} else {
		probe = newPackCompressor()
	}
	if reuse {
		perf.writer = probe
	}
	var recs [][]byte
	tot := 0
	for i := range k {
		data, err := read(batch[i*len(batch)/k].sum)
		if err != nil || len(data) == 0 {
			continue
		}
		if !perf.compressible(probe, batch[i*len(batch)/k].sum, i*len(batch)/k, data) {
			continue
		}
		if len(data) > nativeDictSamplePer {
			o := (len(data) - nativeDictSamplePer) / 2
			data = data[o : o+nativeDictSamplePer]
		}
		if tot+len(data) > total {
			break
		}
		recs = append(recs, data)
		tot += len(data)
	}
	return recs
}
