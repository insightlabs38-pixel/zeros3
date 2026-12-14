from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agSeal(g *agGroup) error')
b=s.index('// agCreate publishes',a)
x=s[a:b]
old='\tfr := agFrame(agSealFrame, agSealPayload(g.ents))'
assert x.count(old)==1
x=x.replace(old,'''	var fr []byte
	if ma2891Fused.Load()&&len(g.ents)<=1<<16{
		fr=ma2891Frame(g.ents)
	}else{
		fr=agFrame(agSealFrame,agSealPayload(g.ents))
	}''',1)
add='''var ma2891Fused atomic.Bool

func ma2891Frame(ents []agEnt)[]byte{
	payload:=agSealVarintLen(uint64(len(ents)))
	for _,e:=range ents{payload+=33+agSealVarintLen(uint64(e.loc.off))+agSealVarintLen(uint64(e.loc.n))}
	b:=make([]byte,0,agFrameOver+payload+agTrailerLen)
	b=append(b,agFrameMagic...)
	b=append(b,agSealFrame)
	b=binary.LittleEndian.AppendUint32(b,uint32(payload))
	b=binary.AppendUvarint(b,uint64(len(ents)))
	for _,e:=range ents{
		b=append(b,e.loc.kind)
		b=append(b,e.sha[:]...)
		b=binary.AppendUvarint(b,uint64(e.loc.off))
		b=binary.AppendUvarint(b,uint64(e.loc.n))
	}
	return binary.LittleEndian.AppendUint32(b,crc32.Checksum(b[4:],castagnoliTable))
}

'''
Path(sys.argv[2]).write_text(s[:a]+add+x+s[b:])
