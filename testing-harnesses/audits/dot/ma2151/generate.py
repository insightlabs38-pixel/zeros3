from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *authRecord) marshal()');b=s.index('func unmarshalAuthRecord(',a)
q=s[a:b].replace('func (r *authRecord) marshal()', 'func (r *authRecord) ma2151Marshal(prefix int, reserve bool)')
old='b := append([]byte(authMagic), authRecVersion, r.Form, r.Depth)'
assert q.count(old)==1
q=q.replace(old,'''var b []byte
    if prefix!=0 || reserve {
        n:=prefix+7
        if reserve {
            width:=func(v uint64) int {return max(1,(bits.Len64(v)+6)/7)}
            n=prefix+45+width(uint64(r.Size))+width(r.Gen)+len(r.Sketch)*8+width(uint64(len(r.Pieces)))
            for _,x:=range r.Bases {n+=32+width(uint64(x.Size))}
            for _,x:=range r.Pieces {n+=32+width(uint64(x.Len))}
        }
        if prefix!=0 {n+=4}
        b=make([]byte,prefix,n)
        b=append(b,authMagic...)
        b=append(b,authRecVersion,r.Form,r.Depth)
    } else {
        b=append([]byte(authMagic),authRecVersion,r.Form,r.Depth)
    }''')
q=q.replace('crc32.Checksum(b, castagnoliTable)','crc32.Checksum(b[prefix:], castagnoliTable)')
p.write_text(s[:b]+q+s[b:]+'''
func ma2151Frame(r *authRecord, arm int) ([]byte,error) {
    prefix:=0
    if arm&1!=0 {prefix=9}
    b,err:=r.ma2151Marshal(prefix,arm&2!=0)
    if err!=nil{return nil,err}
    if prefix==0 {return agFrame(agRecordFrame,b),nil}
    copy(b,agFrameMagic)
    b[4]=agRecordFrame
    binary.LittleEndian.PutUint32(b[5:9],uint32(len(b)-9))
    return binary.LittleEndian.AppendUint32(b,crc32.Checksum(b[4:],castagnoliTable)),nil
}
''')
