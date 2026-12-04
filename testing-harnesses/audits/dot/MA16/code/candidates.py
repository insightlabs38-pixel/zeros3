from pathlib import Path
import difflib,sys
base=Path(sys.argv[1]).read_text()
dest=Path(sys.argv[2]);dest.mkdir(exist_ok=True,parents=True)
def edit(x,a,b):
    assert x.count(a)==1,a
    return x.replace(a,b)
def patch(n,x):
    p=dest/(n+'.patch')
    p.write_text(''.join(difflib.unified_diff(base.splitlines(keepends=True),x.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')))
def scope(x,start,end,a,b):
    i=x.index(start);j=x.index(end,i+len(start))
    return x[:i]+edit(x[i:j],a,b)+x[j:]

x=scope(base,'func (b *packBuilder) Finish(', '// Abort closes', '''	index := make([]byte, len(b.entries)*packIndexEntrySize)
	for i, e := range b.entries {
		putPackIndexEntry(index[i*packIndexEntrySize:], e)
	}
	b.w.Write(index)''','''	// Write consumes a copy before returning; its async consumers see the
	// same bytes, never an alias of this bounded index scratch.
	var scratch [256 * packIndexEntrySize]byte
	var indexCRC uint32
	for batch := range slices.Chunk(b.entries, 256) {
		index := scratch[:len(batch)*packIndexEntrySize]
		for i, e := range batch {
			putPackIndexEntry(index[i*packIndexEntrySize:], e)
		}
		indexCRC = crc32.Update(indexCRC, packCRC, index)
		b.w.Write(index)
	}''')
x=scope(x,'func (b *packBuilder) Finish(', '// Abort closes', 'bodySHA, crc32.Checksum(index, packCRC)', 'bodySHA, indexCRC')
patch('indexstream',x)

x=edit(base,'''	var cur []compactCandidate
	var curBytes int64
	for _, c := range cands {
		cur = append(cur, c)
		curBytes += c.size + packRecordHeaderSize
		if curBytes >= target {
			batches = append(batches, cur)
			cur, curBytes = nil, 0
		}
	}
	switch {
	case len(cur) == 0:
	case curBytes >= min:
		batches = append(batches, cur)
	case len(batches) > 0:
		batches[len(batches)-1] = append(batches[len(batches)-1], cur...)
	default:
		deferred = cur
	}
	return batches, deferred''','''	start := 0
	var curBytes int64
	for i, c := range cands {
		curBytes += c.size + packRecordHeaderSize
		if curBytes >= target {
			batches = append(batches, cands[start:i+1])
			start, curBytes = i+1, 0
		}
	}
	switch {
	case start == len(cands):
	case curBytes >= min:
		batches = append(batches, cands[start:])
	case len(batches) > 0:
		i := len(batches) - 1
		batches[i] = cands[start-len(batches[i]):]
	default:
		deferred = slices.Clone(cands[start:])
	}
	// Each result still owns its records. Copy after the cut decisions
	// instead of growing every batch and then copying a short tail again.
	for i := range batches {
		batches[i] = slices.Clone(batches[i])
	}
	return batches, deferred''')
patch('batchcopies',x)

x=scope(base,'func localityOrder(', '// planPackBatches', '''	for i := range cands {
		cands[i].rank = 0
	}''','''	unique := true
	for i := range cands {
		cands[i].rank = 0
		if i > 0 && cands[i].sum == cands[i-1].sum {
			unique = false
		}
	}''')
x=scope(x,'func localityOrder(', '// planPackBatches', '''	if err := walk(obs); err != nil {
		return 0, err
	}
	slices.SortFunc(cands, func(a, b compactCandidate) int {
		switch''','''	if err := walk(obs); err != nil {
		return 0, err
	}
	if unique && len(cands) >= 256 && uint64(len(cands)) <= math.MaxUint32 {
		// First-reference ranks are unique. Give the still digest-sorted
		// tail consecutive temporary ranks, then permute in place.
		tail := next
		for i := range cands {
			if cands[i].rank == 0 {
				tail++
				cands[i].rank = tail
			}
		}
		for i := range cands {
			for int(cands[i].rank)-1 != i {
				j := int(cands[i].rank) - 1
				cands[i], cands[j] = cands[j], cands[i]
			}
		}
		for i := int(next); i < len(cands); i++ {
			cands[i].rank = 0
		}
		return int(next), nil
	}
	slices.SortFunc(cands, func(a, b compactCandidate) int {
		switch''')
patch('rankpermutation',x)

x=edit(base,'''	prepare := func(lo, hi int) []stagedRecord {
		out := make([]stagedRecord, hi-lo)
		parallelForState(hi-lo, workers, 1, func() *packCompressor {''','''	prepare := func(lo, hi int, out []stagedRecord) []stagedRecord {
		parallelForState(hi-lo, workers, 1, func() *packCompressor {''')
x=edit(x,'''	type window struct {
		lo   int
		recs []stagedRecord
	}
	start := func(lo int) <-chan window {
		ch := make(chan window, 1)
		hi := windowEnd(lo)
		go func() { ch <- window{lo, prepare(lo, hi)} }()
		return ch
	}
	var pending <-chan window
	if len(batch) > 0 {
		pending = start(0)
	}''','''	type window struct {
		lo, slot int
		recs     []stagedRecord
	}
	// Alternate between two owned slots. The next producer never touches
	// records the writer is appending; clear the old slot when drained.
	var records [2][stageWindowRecords]stagedRecord
	start := func(lo, slot int) <-chan window {
		ch := make(chan window, 1)
		hi := windowEnd(lo)
		go func() { ch <- window{lo, slot, prepare(lo, hi, records[slot][:hi-lo])} }()
		return ch
	}
	var pending <-chan window
	if len(batch) > 0 {
		pending = start(0, 0)
	}''')
x=edit(x,'''			pending = start(next)
		}
		for k, r := range w.recs {''','''			pending = start(next, 1-w.slot)
		}
		for k, r := range w.recs {''')
x=scope(x,'func (s *Store) stageRecordsParallel(', '// publishPack verifies', '''				return errMaintStageBudget
			}
		}
	}
	return nil''','''				return errMaintStageBudget
			}
		}
		clear(w.recs)
	}
	return nil''')
patch('windowreuse',x)

x=edit(base,'''	data, payload []byte
	codec         byte
	err           error
}

''','''	payload []byte
	logical int
	codec   byte
	err     error
}

''')
x=edit(x,'''			r.data, r.err = read(batch[lo+k].sum)
			if r.err != nil {
				return
			}
			payload, codec := comp.encode(r.data)''','''			data, err := read(batch[lo+k].sum)
			r.err = err
			r.logical = len(data) // work accounting also counts any bytes returned with an error
			if err != nil {
				return
			}
			payload, codec := comp.encode(data)''')
x=edit(x,'workBytes += int64(len(record.data))','workBytes += int64(record.logical)')
x=edit(x,'b.addEncoded(c.sum, len(r.data), r.payload, r.codec)','b.addEncoded(c.sum, r.logical, r.payload, r.codec)')
patch('windowlogical',x)

x=scope(base,'func (s *Store) compactLive(', '// smallPackPays', '''			_, err := s.computeReachabilityObserved(false, obs)
			return err''','''			// Locality consumes the observer, not the scan's hex maps.
			_, err := s.reachabilityScan(false, obs)
			return err''')
patch('localitymaps',x)
