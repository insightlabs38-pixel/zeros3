from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index("func scanJournalRange(")
end=s.index("\nfunc journalKnownType",start)
v=s[start:end]
q='''		var rest []byte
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
assert v.count(q)==1
v=v.replace(q,'''		var rest []byte
		need := int(plen) + 4
		borrowed := !keep && apply == nil && r.Buffered() >= need
		if borrowed {
			// CRC/sequence only; a callback must still receive isolated scratch.
			rest, _ = r.Peek(need)
		} else {
			if keep {
				rest = make([]byte, need)
			} else {
				if cap(scratch) < need {
					scratch = make([]byte, max(need, 2*cap(scratch)))
				}
				rest = scratch[:need]
			}
			if _, rerr := io.ReadFull(r, rest); rerr != nil {
				return sc, nil, fmt.Errorf("journal: read failed at offset %d: %w", offset+journalHeaderSize, rerr)
			}
		}''')
q='''		n++
		lastSeq = seq'''
assert v.count(q)==1
v=v.replace(q,'''		if borrowed {
			_, _ = r.Discard(need)
		}
		n++
		lastSeq = seq''')
b.write_text(s[:start]+v+s[end:])
