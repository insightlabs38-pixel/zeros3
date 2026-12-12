from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *authRecord) marshal()');b=s.index('func unmarshalAuthRecord(',a)
q=s[a:b]
decl='func (r *authRecord) marshal() ([]byte, error) {'
assert q.count(decl)==1
q=q.replace(decl,decl+'''
    return r.marshalRecord(0)
}

// reserve is zero for an ordinary record and nine for a grouped frame.
func (r *authRecord) marshalRecord(reserve int) ([]byte, error) {''')
old='b := append([]byte(authMagic), authRecVersion, r.Form, r.Depth)'
assert q.count(old)==1
q=q.replace(old,'''var b []byte
    if reserve != 0 {
        width := func(v uint64) int { return max(1,(bits.Len64(v)+6)/7) }
        n := reserve + 49 + width(uint64(r.Size)) + width(r.Gen) + 8*len(r.Sketch) + width(uint64(len(r.Pieces)))
        for _, x := range r.Bases { n += 32 + width(uint64(x.Size)) }
        for _, x := range r.Pieces { n += 32 + width(uint64(x.Len)) }
        b=make([]byte,reserve,n)
        b=append(b,authMagic...)
        b=append(b,authRecVersion,r.Form,r.Depth)
    } else {
        b=append([]byte(authMagic),authRecVersion,r.Form,r.Depth)
    }''')
q=q.replace('crc32.Checksum(b, castagnoliTable)','crc32.Checksum(b[reserve:], castagnoliTable)')
q+='''func (r *authRecord) marshalGrouped() ([]byte,error) {
    b,err:=r.marshalRecord(9)
    if err!=nil{return nil,err}
    copy(b,agFrameMagic)
    b[4]=agRecordFrame
    binary.LittleEndian.PutUint32(b[5:9],uint32(len(b)-9))
    return binary.LittleEndian.AppendUint32(b,crc32.Checksum(b[4:],castagnoliTable)),nil
}

'''
s=s[:a]+q+s[b:]
a=s.index('data, err := rec.marshal()',s.index('defer s.maintTouch()',s.index('func (s *Store) authPublish(')))
b=s.index('cur, err := s.authLoad(rec.SHA)',a)
q=s[a:b]
q=q.replace('data, err := rec.marshal()', '''var data []byte
    var err error
    framed := len(rec.Pieces)>=64 && (rec.Form==authFormPin || rec.Form==authFormDelta) && s.agOn()
    if framed {
        data,err=rec.marshalGrouped()
    } else {
        data,err=rec.marshal()
    }''')
q=q.replace('s.authWriteGrouped(rec, data, recoverCorrupt)','s.authWriteGrouped(rec,data,recoverCorrupt,framed)')
q+='''if framed {
        // Drop framing if the publication still uses the legacy path.
        data=data[9:len(data)-4]
    }
    '''
s=s[:a]+q+s[b:]
old='func (s *Store) authWriteGrouped(rec *authRecord, data []byte, recoverCorrupt bool) error {'
assert s.count(old)==1
s=s.replace(old,'func (s *Store) authWriteGrouped(rec *authRecord, data []byte, recoverCorrupt, framed bool) error {')
o='err := s.agAppendHooks([][]byte{agFrame(agRecordFrame, data)}, func() error {'
assert s.count(o)==1
s=s.replace(o,'''if !framed { data=agFrame(agRecordFrame,data) }
    err:=s.agAppendHooks([][]byte{data},func()error{''')
p.write_text(s)
