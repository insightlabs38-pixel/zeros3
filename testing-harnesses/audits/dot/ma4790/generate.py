"""Produce a test-only independently selectable successor-tail variant."""
from pathlib import Path
import sys
a, b = map(Path, sys.argv[1:])
s = a.read_text()
q = """	t := append(append(j.prevTail[:0:0], j.prevTail...), frames...)
	j.prevTail = t[max(0, len(t)-txnTailBytes):]"""
assert s.count(q) == 1
s = s.replace(q, """	if detachedTailMA4790 && len(frames) >= txnTailBytes {
		j.prevTail = slices.Clone(frames[len(frames)-txnTailBytes:])
	} else {
		t := append(append(j.prevTail[:0:0], j.prevTail...), frames...)
		j.prevTail = t[max(0, len(t)-txnTailBytes):]
	}""")
s += "\nvar detachedTailMA4790 bool\n"
b.write_text(s)
