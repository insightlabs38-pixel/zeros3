from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func unmarshalAuthRecord(');b=s.index('// ---- store-level state',a)
q=s[a:b]
old='for i := 0; i < ns; i++ {'
assert q.count(old)==1
q=q.replace(old,'''if ma2130Mode.Load()&2!=0 && ns>0 {
    r.Sketch=make([]uint64,0,ns)
 }
 '''+old)
old='for i := 0; i < nb; i++ {'
assert q.count(old)==1
q=q.replace(old,'''if ma2130Mode.Load()&2!=0 && nb>0 {
    r.Bases=make([]xdBaseRef,0,nb)
 }
 '''+old)
s=s[:a]+'var ma2130Mode atomic.Int32\n\n'+q+s[b:]
a=s.index('func (s *Store) authLoad(');b=s.index('// authFiles',a)
q=s[a:b]
old='data, known, err := s.agLoadRecord(sha)'
assert q.count(old)==1
q=q.replace(old,'''var stack [1024]byte
 var scratch []byte
 if ma2130Mode.Load()&1!=0 {scratch=stack[:0]}
 data,known,err:=s.agLoadRecordInto(sha,scratch)''')
q=q.replace('data, known, err = s.agLoadRecord(sha)','data, known, err = s.agLoadRecordInto(sha,scratch)')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) agReadRecord(');b=s.index('// agLive lists',a)
q=s[a:b]
old='func (s *Store) agReadRecord(sha [32]byte, loc agLoc) ([]byte, error) {'
assert q.count(old)==1
q=q.replace(old,old+'''
 return s.agReadRecordInto(sha,loc,nil)
}

func (s *Store) agReadRecordInto(sha [32]byte, loc agLoc, scratch []byte) ([]byte, error) {''')
old='buf := make([]byte, loc.n)'
assert q.count(old)==1
q=q.replace(old,'''buf:=scratch
 if int64(cap(buf))<loc.n {buf=make([]byte,loc.n)} else {buf=buf[:loc.n]}''')
old='func (s *Store) agLoadRecord(sha [32]byte) (data []byte, known bool, err error) {'
assert q.count(old)==1
q=q.replace(old,old+'''
 return s.agLoadRecordInto(sha,nil)
}

func (s *Store) agLoadRecordInto(sha [32]byte,scratch []byte) (data []byte, known bool, err error) {''')
old='data, err = s.agReadRecord(sha, loc)'
assert q.count(old)==1
q=q.replace(old,'data, err = s.agReadRecordInto(sha,loc,scratch)')
p.write_text(s[:a]+q+s[b:])
