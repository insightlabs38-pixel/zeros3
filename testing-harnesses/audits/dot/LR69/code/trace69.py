"""Instrument a disposable native CLR decoder with reference and build receipts."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
needle="take := func(all []repCLSlot, allBlobs bool, keep func(*repCLSlot) bool) error {"
assert s.count(needle)==1
s=s.replace(needle,'''phase69 := 0
	'''+needle+'''
		phase69++''',1)
needle="pos[s.Stream] = rest"
assert s.count(needle)>=1
i=s.index("phase69 := 0")
j=s.index(needle,i)+len(needle)
s=s[:j]+'''
			if lr69Observe != nil { lr69Observe(c, s, allBlobs, phase69) }'''+s[j:]
needle="return repIXBuildClassIndex(handles, ids, k, true)"
assert s.count(needle)==1
s=s.replace(needle,'''if lr69Build != nil {
		start := time.Now()
		x := repIXBuildClassIndex(handles, ids, k, true)
		lr69Build(x, time.Since(start).Nanoseconds())
		return x
	}
	'''+needle,1)
dst.write_text(s)
