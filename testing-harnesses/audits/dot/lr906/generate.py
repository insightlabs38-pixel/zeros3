from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func scanJournalRange(");j=s.index("\nfunc journalKnownType",i)
v=s[i:j]
q='r := newSectionReader(f, start, end-start, journalReadBuffer)'
assert v.count(q)==1
v=v.replace(q,'''limit:=journalReadBuffer
    if n:=lr906Limit.Load();n>0{limit=int(n)}
    r := newSectionReader(f, start, end-start, limit)''')
q='	offset, lastSeq := start, previous'
assert v.count(q)==1
v=v.replace(q,'''	enabled:=lr906Peek.Load()
    var peeks int64
    defer func(){if peeks!=0{lr906Borrowed.Add(peeks)}}()
	offset, lastSeq := start, previous''')
old='''		var rest []byte
		if keep {
			rest = make([]byte, int(plen)+4)
		} else {
			if cap(scratch) < int(plen)+4 {
				scratch = make([]byte, max(int(plen)+4, 2*cap(scratch)))
			}
			rest = scratch[:int(plen)+4]
		}
		if _, rerr := io.ReadFull(r, rest); rerr != nil {
			return sc, nil, fmt.Errorf("journal: read failed at offset %d: %w", offset+journalHeaderSize, rerr)
		}'''
assert v.count(old)==1
v=v.replace(old,'''        var rest []byte
        need:=int(plen)+4
        borrowed:=enabled&&!keep&&r.Buffered()>=need
        if borrowed{
            // Available without a read; use only until the synchronous callback finishes.
            rest,_=r.Peek(need)
            peeks++
        }else{
            if keep{rest=make([]byte,need)}else{
                if cap(scratch)<need{scratch=make([]byte,max(need,2*cap(scratch)))}
                rest=scratch[:need]
            }
            if _, rerr:=io.ReadFull(r,rest);rerr!=nil{
                return sc,nil,fmt.Errorf("journal: read failed at offset %d: %w",offset+journalHeaderSize,rerr)
            }
        }''')
q='''		n++
		lastSeq = seq'''
assert v.count(q)==1
v=v.replace(q,'''        if borrowed { _,_=r.Discard(need) }
		n++
		lastSeq = seq''')
s=s[:i]+v+s[j:]+"\nvar lr906Peek atomic.Bool\nvar lr906Limit atomic.Int32\nvar lr906Borrowed atomic.Int64\n"
b.write_text(s)
