from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='older map[[32]byte][]uint64 // groups holding superseded frames of a content (with multiplicity)'
assert s.count(k)==1
s=s.replace(k,'older map[[32]byte][]uint64 // groups holding superseded frames; adjacent duplicates are omitted',1)
k='\t\t\tx.older[e.sha] = append(x.older[e.sha], prev.seq)'
assert s.count(k)==1
s=s.replace(k,'''			// Compaction only tests group membership and removes a whole
			// group's entries. Repeated frames in the same group still
			// subtract their own live bytes above, but need one entry.
			older := x.older[e.sha]
			if len(older) == 0 || older[len(older)-1] != prev.seq {
				x.older[e.sha] = append(older, prev.seq)
			}''',1)
Path(sys.argv[2]).write_text(s)
