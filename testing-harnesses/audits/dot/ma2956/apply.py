from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index('func (s *Store) ma2955AppendPull('),s.index('// agWrite')
w=s[a:b]
w='var ma2956Direct atomic.Bool\n\n'+w
old="""	pending, err := next()"""
new="""	direct := ma2956Direct.Load()
	frameSize := func(p []byte) int64 {
		if direct { return int64(len(p)) + agFrameOver }
		return int64(len(p))
	}
	pending, err := next()"""
assert w.count(old)==1
w=w.replace(old,new,1)
w=w.replace('off+int64(len(pending)) <= agTargetBytes','off+frameSize(pending) <= agTargetBytes')
old="""			kind, p, n, ok := agParse(pending)
			if !ok {
				return errAG
			}
			ents = append(ents, agEnt{agFrameSHA(kind, p), agLoc{g.seq, off, n, kind}})
			buf = append(buf, pending...)
			off += n"""
new="""			if direct {
				start:=len(buf)
				buf=append(buf,agFrameMagic...)
				buf=append(buf,agRecordFrame)
				buf=binary.LittleEndian.AppendUint32(buf,uint32(len(pending)))
				buf=append(buf,pending...)
				buf=binary.LittleEndian.AppendUint32(buf,crc32.Checksum(buf[start+4:],castagnoliTable))
				n:=int64(len(buf)-start)
				ents=append(ents,agEnt{agFrameSHA(agRecordFrame,pending),agLoc{g.seq,off,n,agRecordFrame}})
				off+=n
			}else{
				kind,p,n,ok:=agParse(pending)
				if !ok {return errAG}
				ents=append(ents,agEnt{agFrameSHA(kind,p),agLoc{g.seq,off,n,kind}})
				buf=append(buf,pending...)
				off+=n
			}"""
assert w.count(old)==1
w=w.replace(old,new,1)
s=s[:a]+w+s[b:]
old='return agFrame(agRecordFrame, data), nil'
# Only the byte-verified pull callback is eligible.
a,b=s.index('func (s *Store) agRegroupLocked('),s.index('// agUngroup writes')
w=s[a:b]
assert w.count(old)==1
w=w.replace(old,"if ma2956Direct.Load() {return data,nil}\n\t\t\t\t"+old,1)
Path(sys.argv[2]).write_text(s[:a]+w+s[b:])
