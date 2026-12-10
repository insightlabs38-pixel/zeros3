from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func ncNumcore_nrcEncodeCfg(');b=s.index('\n}\n',a)+3
r=s[a:b].replace('ncNumcore_nrcEncodeCfg(', 'ma1055Cfg(',1)
for o in ('\tctxAt := make([]uint8, n)\n','\t\tctxAt[i] = uint8(x)\n'):
 assert r.count(o)==1
 r=r.replace(o,'',1)
r=r.replace('tabs[ctxAt[i]]','tabs[ncNumcore_nrcCtx(c,er[i])]',1)
a=s.index('func ncNumcoreNRCDecode(');b=s.index('\n}\n',a)+3
d=s[a:b].replace('ncNumcoreNRCDecode(', 'ma1055Decode(',1)
start=d.index('\t\tt, err := ncNumcore_newTab(f)')
end=d.index('\n\t}',start)
# The same normalized counts and layout; avoid constructing a second table
# only to turn it into the decoder's final flat entries.
d=d[:start]+'''        slot:=0
        for sy,n:=range f {
         if slot+int(n)>ncNumcore_ransM{return nil,ncNumcoreErrCorrupt}
         for bias:=range int(n) {
          flat[i][slot+bias]=uint32(n)<<19 | uint32(bias)<<7 | uint32(sy)
         }
         slot+=int(n)
        }
        if slot==0 {
         for k:=range flat[i] {flat[i][k]=uint32(k)<<7}
        } else if slot!=ncNumcore_ransM {
         return nil,ncNumcoreErrCorrupt
        }'''+d[end:]
(p/'src'/'ma1055_variants_test.go').write_text('package main\nimport "encoding/binary"\n'+r+'\n'+d)
r=(p.parent/'lr403/receipt_test.go').read_text()
a=r.index('type lr403Entry');b=r.index('func lr403Ctx',a)
(p/'src'/'ma1055_checkpoint_test.go').write_text('package main\nimport("testing";"bytes";"os";"encoding/binary";"encoding/json";"fmt";"sort")\n'+r[a:b]+'''
func ma1055Real(t testing.TB)([]byte,[]byte){
 // Use a common F16 tensor with identical relative intervals in two real
 // checkpoint versions, and keep the experiment bounded to one window.
 t.Helper()
 a,b:=lr403Load(t.(*testing.T),100000),lr403Load(t.(*testing.T),101000)
 var keys []string
 for k,v:=range b.rows {if v.DType=="F16"&&v==a.rows[k]&&v.DataOffsets[1]-v.DataOffsets[0]>=128<<10 {keys=append(keys,k)}}
 sort.Strings(keys);if len(keys)==0{t.Fatal("no aligned real tensor")}
 v:=b.rows[keys[0]]
 x:=a.base+v.DataOffsets[0];y:=b.base+v.DataOffsets[0]
 if bytes.Equal(a.raw[x:x+128<<10],b.raw[y:y+128<<10]){t.Fatal("empty real variation")}
 return a.raw[x:x+128<<10],b.raw[y:y+128<<10]
}
'''.replace('t.(*testing.T)','t'))
f=p/'src'/'ma1055_checkpoint_test.go'
x=f.read_text().replace('func lr403Load(t *testing.T,','func lr403Load(t testing.TB,')
f.write_text(x)
