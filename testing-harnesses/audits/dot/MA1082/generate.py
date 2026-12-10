from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1081/src/zeros3.go').read_text()
a=s.index('type repPQdecoder struct {')
s=s[:a]+s[a:].replace('type repPQdecoder struct {','type repPQdecoder struct {\n ma1082Owned bool',1)
o='''			r.add(rec)
			// Fixed-width non-boolean values need only a length check.'''
n='''            if d.ma1082Owned && r.n==0 {
                if extra:=(len(cs.v.grp)-cs.v.gp)/r.fixed;extra>=k-1 {
                    start:=cs.v.gp-r.fixed
                    end:=start+k*r.fixed
                    r.buf=cs.v.grp[start:end:end]
                    r.n=k
                    cs.v.gp=end
                    cs.vnext+=uint64(k)
                    ma1082Borrowed.Add(1)
                    ma1082Avoided.Add(int64(len(r.buf)))
                    return r,nil
                }
            }
'''+o
assert s.count(o)==1
s=s.replace(o,n,1)
o='''func repPQdecodeRange(w io.Writer, rec *repPQRecipe, get repPQGetter, off, n int64, lim repPQLimits) (repPQRangeStats, error) {'''
assert s.count(o)==1
s=s.replace(o,o+'''
    return repPQdecodeRangeOwned(w,rec,get,off,n,lim,false)
}
func repPQdecodeRangeOwned(w io.Writer, rec *repPQRecipe, get repPQGetter, off,n int64,lim repPQLimits,owned bool) (repPQRangeStats,error){
''',1)
o='d := repPQnewDecoder(rec, get, lim)'
assert s.count(o)==1
s=s.replace(o,o+'\n d.ma1082Owned=owned&&ma1082Mode.Load()&1!=0',1)
a=s.index('func (repSCparquetDecoder) Decode(')
b=s.index('// Port source: zeros3-z3/repz3/kinds/sst.go',a)
q=s[a:b]
for target in ('Decode','DecodeRange'):
 if target=='Decode':
  o='return repPQDecode(c.W, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, repStructuredParquetLimits())'
  n='''r,e:=repPQParseRecipe(rec,repStructuredParquetLimits());if e!=nil{return e}
 _,e=repPQdecodeRangeOwned(c.W,r,c.structuredGet,0,r.Size,repStructuredParquetLimits(),true);return e'''
 else:
  o='return repPQDecodeRange(w, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredParquetLimits())'
  n='''r,e:=repPQParseRecipe(rec,repStructuredParquetLimits());if e!=nil{return repPQRangeStats{},e}
 return repPQdecodeRangeOwned(w,r,c.structuredGet,off,n,repStructuredParquetLimits(),true)'''
 assert q.count(o)==1
 q=q.replace(o,n,1)
s=s[:a]+q+s[b:]
(p/'src'/'zeros3.go').write_text(s)
