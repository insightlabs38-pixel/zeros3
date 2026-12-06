from pathlib import Path
s=Path('base/zeros3.go').read_text()
a=s.index('func scanJournalRange(')
b=s.index('func journalKnownType(',a)
phase=s[a:b]
orig='r := bufio.NewReaderSize(io.NewSectionReader(f, start, end-start), journalReadBuffer)'
cap='''remaining := end - start
	buffer := int(min(int64(journalReadBuffer), max(int64(journalHeaderSize), remaining)))
	r := bufio.NewReaderSize(io.NewSectionReader(f, start, remaining), buffer)'''
assert phase.count(orig)==1
qq=phase.replace(orig,cap)
Path('cap-only/zeros3.go').write_text(s[:a]+qq+s[b:])
q=qq.replace('''		var rest []byte
		if keep {''','''		var rest []byte
		borrow := !keep && int(plen)+4 <= r.Size()
		if borrow {
			var rerr error
			rest, rerr = r.Peek(int(plen)+4)
			if rerr != nil {
				if rerr == io.EOF && len(rest) != 0 {
					rerr = io.ErrUnexpectedEOF
				}
				return sc, nil, fmt.Errorf("journal: read failed at offset %d: %w", offset+journalHeaderSize, rerr)
			}
		} else if keep {''',1)
q=q.replace('''		if _, rerr := io.ReadFull(r, rest); rerr != nil {
			return sc, nil, fmt.Errorf("journal: read failed at offset %d: %w", offset+journalHeaderSize, rerr)
		}''','''		if !borrow {
			if _, rerr := io.ReadFull(r, rest); rerr != nil {
				return sc, nil, fmt.Errorf("journal: read failed at offset %d: %w", offset+journalHeaderSize, rerr)
			}
		}''',1)
q=q.replace('''		n++
		lastSeq = seq''','''		if borrow {
			r.Discard(len(rest))
		}
		n++
		lastSeq = seq''',1)
assert q.count('if borrow {')==2
Path('borrow/zeros3.go').write_text(s[:a]+q+s[b:])
a=s.index('func (s *Store) writeSealSegment(')
orig='r := bufio.NewReaderSize(io.NewSectionReader(src, start, limit-start), journalReadBuffer)'
x='''remaining := limit - start
	buffer := int(min(int64(journalReadBuffer), max(int64(journalHeaderSize), remaining)))
	r := bufio.NewReaderSize(io.NewSectionReader(src, start, remaining), buffer)'''
assert s[a:].count(orig)==1
Path('bounded-seal/zeros3.go').write_text(s[:a]+s[a:].replace(orig,x,1))
