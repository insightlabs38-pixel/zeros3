from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func unmarshalAuthRecord(');b=s.index('// ---- store-level state',a);q=s[a:b]
sig='func unmarshalAuthRecord(b []byte) (*authRecord, error) {'
q=q.replace(sig,sig+'''
    return decodeAuthRecord(b,true)
}

// A generation-only query keeps every validation but need not retain the
// decoded sketch, bases and pieces. Representation roots are still parsed.
func decodeAuthRecord(b []byte, detail bool) (*authRecord,error) {''')
old='''for i := 0; i < ns; i++ {
		r.Sketch = append(r.Sketch, binary.LittleEndian.Uint64(body[pos:]))
		pos += 8
	}'''
assert q.count(old)==1
q=q.replace(old,'''if detail {
        for i:=0;i<ns;i++ {
            r.Sketch=append(r.Sketch,binary.LittleEndian.Uint64(body[pos:]))
            pos+=8
        }
    } else {
        pos+=ns*8
    }''')
for v in ('x','p'):
    old=f'copy({v}.SHA[:], body[pos:])'
    assert q.count(old)==1
    q=q.replace(old,f'if detail {{copy({v}.SHA[:],body[pos:])}}')
for f,v in [('Bases','x'),('Pieces','p')]:
    old=f'r.{f} = append(r.{f}, {v})'
    assert q.count(old)==1
    q=q.replace(old,f'if detail {{r.{f}=append(r.{f},{v})}}')
q=q.replace('len(r.Bases)','nb').replace('len(r.Pieces)','np').replace('if np > 1 &&','if detail && np > 1 &&')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) authLoad(sha');b=s.index('// authFiles lists',a);q=s[a:b]
sig='func (s *Store) authLoad(sha [32]byte) (*authRecord, error) {'
q=q.replace(sig,sig+'''
    return s.authLoadRecord(sha,true)
}

func (s *Store) authGeneration(sha [32]byte) (uint64,bool,error) {
    r,err:=s.authLoadRecord(sha,false)
    if err!=nil || r==nil {return 0,false,err}
    return r.Gen,true,nil
}

func (s *Store) authLoadRecord(sha [32]byte, detail bool) (*authRecord,error) {''')
old='r, err := unmarshalAuthRecord(data)'
assert q.count(old)==1
q=q.replace(old,'r, err := decodeAuthRecord(data,detail)')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) authWriteGrouped(');b=s.index('// agDropLegacy unlinks',a);q=s[a:b]
old='cur, err := s.authLoad(rec.SHA)'
assert q.count(old)==1
q=q.replace(old,'''var generation uint64
        var exists bool
        var err error
        if len(rec.Pieces)>=64 && (rec.Form==authFormPin || rec.Form==authFormDelta) {
            generation,exists,err=s.authGeneration(rec.SHA)
        } else {
            var cur *authRecord
            cur,err=s.authLoad(rec.SHA)
            if cur!=nil {generation,exists=cur.Gen,true}
        }''')
old='(cur == nil && rec.Gen != 1) || (cur != nil && rec.Gen != cur.Gen+1)'
assert q.count(old)==1
q=q.replace(old,'(!exists && rec.Gen != 1) || (exists && rec.Gen != generation+1)')
p.write_text(s[:a]+q+s[b:])
