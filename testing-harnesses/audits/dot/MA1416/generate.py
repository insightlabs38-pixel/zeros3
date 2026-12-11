from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
i=s.index('func (m *segMgr) sealOnce(seg *segment) error {')
old='index := make([]byte, len(seg.entries)*packIndexEntrySize)'
assert s[i:].count(old)==1 and s[:i].count(old)==0
new="""indexBytes := len(seg.entries)*packIndexEntrySize
    capacity := indexBytes
    if ma1416SealTail.Load() { capacity += packFooterSize }
    index := make([]byte, indexBytes, capacity)"""
s=s[:i]+'var ma1416SealTail atomic.Bool\n\n'+s[i:].replace(old,new,1)
(p/'src/zeros3.go').write_text(s)
