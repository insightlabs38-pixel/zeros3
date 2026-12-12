from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agSealPayload(');b=s.index('// agReadSeal returns',a)
q=s[a:b]
old='''b := binary.AppendUvarint(nil, uint64(len(ents)))'''
assert q.count(old)==1
q=q.replace('func agSealPayload(ents []agEnt) []byte {', '''func agSealPayload(ents []agEnt) []byte {return ma2154AppendSealPayload(nil,ents)}
func ma2154AppendSealPayload(b []byte,ents []agEnt) []byte {''').replace(old,'b = binary.AppendUvarint(b, uint64(len(ents)))')
p.write_text(s[:a]+q+s[b:]+'''
func ma2154SealBytes(ents []agEnt,at int64,mode int) []byte {
    if mode==0 {
        b:=agFrame(agSealFrame,agSealPayload(ents))
        return append(binary.LittleEndian.AppendUint64(b,uint64(at)),agTrailMagic...)
    }
    width:=func(v uint64) int {return max(1,(bits.Len64(v)+6)/7)}
    n:=0
    if mode&2!=0 {
        n=width(uint64(len(ents)))+33*len(ents)
        for _,e:=range ents {n+=width(uint64(e.loc.off))+width(uint64(e.loc.n))}
    }
    var b []byte
    if mode==3 {
        b=make([]byte,9,agFrameOver+n+agTrailerLen)
        b=ma2154AppendSealPayload(b,ents)
        copy(b,agFrameMagic)
        b[4]=agSealFrame
        binary.LittleEndian.PutUint32(b[5:9],uint32(n))
    } else {
        payload:=ma2154AppendSealPayload(make([]byte,0,n),ents)
        b=make([]byte,0,agFrameOver+len(payload)+agTrailerLen)
        b=append(b,agFrameMagic...)
        b=append(b,agSealFrame)
        b=binary.LittleEndian.AppendUint32(b,uint32(len(payload)))
        b=append(b,payload...)
    }
    b=binary.LittleEndian.AppendUint32(b,crc32.Checksum(b[4:],castagnoliTable))
    return append(binary.LittleEndian.AppendUint64(b,uint64(at)),agTrailMagic...)
}
''')
