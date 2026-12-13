from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
portable=Path(sys.argv[2]).read_text()
start=portable.index('func varWidth(')
helper=portable[start:].replace('varWidth','ma2756VarWidth').replace('fusedSeal','ma2756Seal')
a=s.index('func (s *Store) agSeal(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''	x.mu.RLock()
	fr := agFrame(agSealFrame, agSealPayload(g.ents))
	x.mu.RUnlock()
	at := g.end
	if g.size > g.end && len(g.damaged) > 0 {
		at = g.size // never overwrite bytes after a damaged region: they may hold valid frames
	}
	b := binary.LittleEndian.AppendUint64(fr, uint64(at))
	b = append(b, agTrailMagic...)'''
y='''	x.mu.RLock()
	at := g.end
	if g.size > g.end && len(g.damaged) > 0 {
		at = g.size // never overwrite bytes after a damaged region: they may hold valid frames
	}
	var b []byte
	if ma2756Fused {
		b = ma2756Seal(g.ents, uint64(at))
	} else {
		fr := agFrame(agSealFrame, agSealPayload(g.ents))
		b = binary.LittleEndian.AppendUint64(fr, uint64(at))
		b = append(b, agTrailMagic...)
	}
	x.mu.RUnlock()'''
assert v.count(x)==1
v=v.replace(x,y)
i=s.rindex('// agSeal appends',0,a)
s=s[:i]+'''var ma2756Fused = os.Getenv("MA2756_ARM")=="fused"

'''+helper+'\n'+s[i:a]+v+s[b:]
Path(sys.argv[3]).write_text(s)
