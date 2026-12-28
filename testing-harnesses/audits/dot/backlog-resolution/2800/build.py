from pathlib import Path
s=Path('/tmp/zs-base235/zeros3.go').read_text()
a=s.index('func (e *rgFeatEntry) encode()')
b=s.index('\nfunc rgSizeKey',a)
x=s[a:b]
x=x.replace('func (e *rgFeatEntry) encode()', 'func (e *rgFeatEntry) fixed2800()',1)
x=x.replace('w.u(x)','w.b = binary.LittleEndian.AppendUint64(w.b, x)')
x=x.replace('w.u(f.h)','w.b = binary.LittleEndian.AppendUint64(w.b, f.h)')
x=x.replace('func decodeRGFeatEntry(', 'func decodeRGFeatFixed2800(',1)
x=x.replace('e.sk = make([]uint64, r.n(1))','e.sk = make([]uint64, r.n(8))')
x=x.replace('e.sk[k] = r.u()', 'e.sk[k] = rgFixedRead2800(&r)')
x=x.replace('e.feats = make([]rsFeat, r.n(3))','e.feats = make([]rsFeat, r.n(10))')
x=x.replace('h := r.u()', 'h := rgFixedRead2800(&r)')
x=x.replace('if n := r.n(1); n > 0 || e.hasSp', 'if n := r.n(8); n > 0 || e.hasSp')
x=x.replace('e.sparse[k] = r.u()', 'e.sparse[k] = rgFixedRead2800(&r)')
helper='''func rgFixedRead2800(r *rgPR) uint64 {
 if len(r.b)<8 { r.bad=true; r.b=nil; return 0 }
 v:=binary.LittleEndian.Uint64(r.b);r.b=r.b[8:];return v
}
'''
Path("studies/2800/stock_oracle_test.go").write_text('package main\nimport("encoding/binary";"math")\n'+helper+x)
