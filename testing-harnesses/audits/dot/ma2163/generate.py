from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func unmarshalAuthRecord(');b=s.index('// ---- store-level state',a);q=s[a:b]
stock=q.replace('func unmarshalAuthRecord(', 'func ma2163StockDecode(',1)
sig='func unmarshalAuthRecord(b []byte) (*authRecord, error) {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
    return decodeAuthRecord(b,true,false)
}
func decodeAuthRecord(b []byte, detail, prealloc bool) (*authRecord,error) {''')
o='''for i := 0; i < ns; i++ {
		r.Sketch = append(r.Sketch, binary.LittleEndian.Uint64(body[pos:]))
		pos += 8
	}'''
assert q.count(o)==1
q=q.replace(o,'''if detail {
        for i:=0;i<ns;i++ {
            r.Sketch=append(r.Sketch,binary.LittleEndian.Uint64(body[pos:]))
            pos+=8
        }
    } else {
        pos+=ns*8
    }''')
for g in ('x','p'):
    o=f'copy({g}.SHA[:], body[pos:])'
    assert q.count(o)==1
    q=q.replace(o,f'if detail {{copy({g}.SHA[:],body[pos:])}}')
for field,var in [('Bases','x'),('Pieces','p')]:
    o=f'r.{field} = append(r.{field}, {var})'
    assert q.count(o)==1
    q=q.replace(o,f'if detail {{r.{field}=append(r.{field},{var})}}')
q=q.replace('len(r.Bases)', 'nb').replace('len(r.Pieces)', 'np')
old='var psum int64'
assert q.count(old)==1
q=q.replace(old,"if detail && prealloc && np>1 && np<=uint64(agTargetBytes)/33 {r.Pieces=make([]authPiece,0,np)}\n    var psum int64")
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) authLoad(sha');b=s.index('// authFiles lists',a);q=s[a:b]
stockLoad=q.replace('func (s *Store) authLoad(', 'func (s *Store) ma2163StockLoad(',1).replace('unmarshalAuthRecord(data)','ma2163StockDecode(data)')
sig='func (s *Store) authLoad(sha [32]byte) (*authRecord, error) {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
    return s.authLoadRecord(sha,true,false)
}
func (s *Store) authLoadRecord(sha [32]byte, detail, prealloc bool) (*authRecord,error) {''')
o='r, err := unmarshalAuthRecord(data)'
assert q.count(o)==1
q=q.replace(o,'r, err := decodeAuthRecord(data,detail,prealloc)')
p.write_text(s[:a]+q+s[b:]+stock+stockLoad)
