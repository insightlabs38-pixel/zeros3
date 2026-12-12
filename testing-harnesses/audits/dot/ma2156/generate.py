from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('data, err := rec.marshal()',s.index('defer s.maintTouch()',s.index('func (s *Store) authPublish(')))
q=s[a:s.index('cur, err := s.authLoad(rec.SHA)',a)]
old='data, err := rec.marshal()'
assert q.count(old)==1
q=q.replace(old,'''var data []byte
    var err error
    framed := ma2156Mode.Load()!=0 && (rec.Form==authFormPin || rec.Form==authFormDelta) && s.agOn()
    if framed {data,err=ma2151Frame(rec,3)} else {data,err=rec.marshal()}''')
old='s.authWriteGrouped(rec, data, recoverCorrupt)'
assert q.count(old)==1
q=q.replace(old,'s.authWriteGrouped(rec, data, recoverCorrupt, framed)')
q+='''if framed {
        data=data[9:len(data)-4]
    }
    '''
s=s[:a]+q+s[s.index('cur, err := s.authLoad(rec.SHA)',a):]
old='func (s *Store) authWriteGrouped(rec *authRecord, data []byte, recoverCorrupt bool) error {'
assert s.count(old)==1
s=s.replace(old,'func (s *Store) authWriteGrouped(rec *authRecord, data []byte, recoverCorrupt, framed bool) error {')
o='err := s.agAppendHooks([][]byte{agFrame(agRecordFrame, data)}, func() error {'
assert s.count(o)==1
s=s.replace(o,'''if !framed {data=agFrame(agRecordFrame,data)}
    err:=s.agAppendHooks([][]byte{data},func()error{''')
p.write_text(s+'\nvar ma2156Mode atomic.Int32\n')
