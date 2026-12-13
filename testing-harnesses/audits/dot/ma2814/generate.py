from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (m *segMgr) sealOnce(')
b=s.index('\n}\n',a)+3
f=s[a:b]
o='''	index := make([]byte, len(seg.entries)*packIndexEntrySize)'''
n='''	indexBytes := len(seg.entries)*packIndexEntrySize
	index := make([]byte,indexBytes,indexBytes+packFooterSize)'''
assert f.count(o)==1 and f.count('tail := append(index, ft[:]...)')==1
Path(dst).write_text(s[:a]+f.replace(o,n)+s[b:])
