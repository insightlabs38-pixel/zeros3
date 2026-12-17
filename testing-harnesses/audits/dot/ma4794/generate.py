from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
before="""	t := append(append(j.prevTail[:0:0], j.prevTail...), frames...)
	j.prevTail = t[max(0, len(t)-txnTailBytes):]"""
after="""	// Retain only the authenticated successor's predecessor suffix;
	// do not keep a backing copy of a potentially wide frame group.
	if len(frames) >= txnTailBytes {
		j.prevTail = slices.Clone(frames[len(frames)-txnTailBytes:])
	} else {
		t := append(append(j.prevTail[:0:0], j.prevTail...), frames...)
		j.prevTail = t[max(0, len(t)-txnTailBytes):]
	}"""
assert s.count(before)==1
b.write_text(s.replace(before,after))
