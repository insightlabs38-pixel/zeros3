from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k="func (e *rgFeatEntry) encode() []byte {\n\tvar w rgPW"
assert s.count(k)==1
s=s.replace(k,k+"""
	n := len(e.sk) + len(e.feats) + len(e.sparse) + len(e.prices)
	if n >= 32 && n <= 1<<20 {
		// For a bounded entry, a position delta spans at most 33
		// zig-zag bits (five bytes), plus ten for its hash and two
		// for its level. This is a one-pass bound, not a size scan.
		w.b = make([]byte, 0, 24+10*(len(e.sk)+len(e.sparse)+len(e.prices))+17*len(e.feats))
	}""")
Path(sys.argv[2]).write_text(s)
