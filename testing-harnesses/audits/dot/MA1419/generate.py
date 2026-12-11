from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
i=s.index('func (m *segMgr) sealOnce(seg *segment) error {')
a='index := make([]byte, len(seg.entries)*packIndexEntrySize)'
assert s[i:].count(a)==1 and s[:i].count(a)==0
s=s[:i]+s[i:].replace(a,'''// Reserve the footer without hashing it as part of the index.
	indexBytes := len(seg.entries) * packIndexEntrySize
	index := make([]byte, indexBytes, indexBytes+packFooterSize)''',1)
(p/'src/zeros3.go').write_text(s)
