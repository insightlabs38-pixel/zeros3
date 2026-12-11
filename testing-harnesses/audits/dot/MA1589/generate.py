from pathlib import Path
r=Path(__file__).resolve().parent
prev=r.parent/'ma1585'/'generate.py'
exec(compile(prev.read_text(),str(prev),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func readJournalCursorJ1(')
b=s.index('func journalCursorDigest(',a)
t=s[a:b]
x='''	if st := log.st.Load(); st != nil {'''
assert t.count(x)==1
t=t.replace(x,'''	st := log.st.Load()
	var sealedEnd int64
	if st != nil {
		sealedEnd = st.desc.End''')
x='''	blocks, err := journalBlockHashesN(log, end, journalCursorBlock, prior, priorTo)
	if err != nil {'''
assert t.count(x)==1
t=t.replace(x,'''	var blocks, earlier [][32]byte
	storeID, epochText := s.formatSnapshot().StoreID, hex.EncodeToString(epoch[:])
	if previous != nil && previous.Format == "j1" && previous.Block == journalCursorBlock &&
		previous.StoreID == storeID && previous.Epoch == epochText &&
		previous.Sequence <= seq && previous.Group == 0 &&
		journalCursorPairable(previous.Offset, end, journalCursorBlock, sealedEnd, priorTo) {
		blocks, earlier, err = journalCursorTailPair(log, end, previous.Offset, journalCursorBlock, prior, priorTo)
	} else {
		blocks, err = journalBlockHashesN(log, end, journalCursorBlock, prior, priorTo)
	}
	if err != nil {''')
x='''StoreID: s.formatSnapshot().StoreID, Format: "j1", Epoch: hex.EncodeToString(epoch[:])'''
assert t.count(x)==1
t=t.replace(x,'''StoreID: storeID, Format: "j1", Epoch: epochText''')
x='''	pblocks, err := journalBlockHashesN(log, previous.Offset, previous.Block, reuse, previous.Offset/previous.Block*previous.Block)
	if err != nil {
		return out, err
	}'''
assert t.count(x)==1
t=t.replace(x,'''	pblocks := earlier
	if pblocks == nil {
		pblocks, err = journalBlockHashesN(log, previous.Offset, previous.Block, reuse, previous.Offset/previous.Block*previous.Block)
		if err != nil {
			return out, err
		}
	}''')
helper='''// Pair only when the previous proof would reread at least 1 MiB of the
// same unsealed final block, and the current proof cannot reuse it whole.
func journalCursorPairable(prev, end, block, sealedEnd, priorTo int64) bool {
	if block <= 0 || prev <= 0 || prev >= end { return false }
	start := prev / block * block
	return prev-start >= 1<<20 && start == (end-1)/block*block &&
		sealedEnd <= start && priorTo/block <= start/block
}

// journalCursorTailPair takes the earlier SHA digest without resetting it, then
// continues the current digest. Whole blocks are still verified or reused by
// the existing path; the caller still verifies the earlier frame boundary.
func journalCursorTailPair(f io.ReaderAt, end, previous, block int64, prior [][32]byte, priorTo int64) (current, earlier [][32]byte, err error) {
	off := previous/block*block
	current, err = journalBlockHashesN(f, off, block, prior, priorTo)
	if err != nil { return nil, nil, err }
	h := sha256.New()
	buf := make([]byte, min(1<<20, end-off))
	copyRange := func(start, n int64) error {
		got, e := io.CopyBuffer(h, io.NewSectionReader(f, start, n), buf)
		if got != n || e != nil { return cmp.Or(e, io.ErrUnexpectedEOF) }
		return nil
	}
	if err = copyRange(off, previous-off); err != nil { return nil, nil, err }
	var p [32]byte
	h.Sum(p[:0])
	earlier = append(slices.Clone(current), p)
	if err = copyRange(previous, end-previous); err != nil { return nil, nil, err }
	h.Sum(p[:0])
	current = append(current, p)
	return current, earlier, nil
}

'''
p.write_text(s[:a]+t+helper+s[b:])
