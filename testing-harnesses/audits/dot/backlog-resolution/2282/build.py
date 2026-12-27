from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='if x, y := streamLine(want), streamLine(got); !bytes.Equal(x, y) {'
b='''// A nil versus non-nil empty result has the same zero entries.
	// Keep full canonical comparison for every non-empty result, and
	// preserve the independent source digest and counts checks above.
	if x, y := streamLine(want), streamLine(got); !(len(want) == 0 && len(got) == 0) && !bytes.Equal(x, y) {'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
