from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4244","MA4266").replace("ma4244SerializedRecipe","ma4266SerializedRecipe")
i=s.index("baseAllocs :=")
j=s.index("if _, e := repPQparseRecipeMembers",i)
s=s[:i]+s[j:]
i=s.index("st, e := ma4244StockSplit")
j=s.index("if _, e := repPQparseRecipeMembers",i)
s=s[:i]+s[j:]
x="got, st, e := repSCReadParquetRange(c, q.off, q.n)"
assert s.count(x)==1
s=s.replace(x,'''if q.name=="tail" || q.name=="typed" || q.name=="cross" {
    base:=testing.AllocsPerRun(8,func(){_,e:=repSCparquetParsedRecipe(c);mustOK(t,e)})
    scoped:=testing.AllocsPerRun(8,func(){_,e:=repSCparquetParsedSelect(c,true,q.off,q.off+q.n);mustOK(t,e)})
    if scoped>=base{ t.Fatal("scoped parse did not improve",q.name,base,scoped)}
    eager,e:=repSCparquetParsedRecipe(c);mustOK(t,e)
    limited,e:=repSCparquetParsedSelect(c,true,q.off,q.off+q.n);mustOK(t,e)
    if len(eager.Segs)!=len(limited.Segs) { t.Fatal("segment count drift") }
    for i:=range eager.Segs{
       x,y:=eager.Segs[i],limited.Segs[i]
       if x.Kind==repPQSegData && !(x.Off<q.off+q.n&&x.Off+x.Total>q.off) {
           x.Lay.LvlHdrs,x.Lay.LvlPad,x.Lay.ValHdrs,x.Lay.ValPad=nil,nil,nil,nil
       }
       if !reflect.DeepEqual(x,y){t.Fatalf("scoped parsed segment %d drift",i)}
    }
    var out bytes.Buffer
    _,e=repPQdecodeRange(&out,eager,func(id repPQID)([]byte,error){return c.structuredGet(id)},q.off,q.n,repStructuredParquetLimits())
    mustOK(t,e)
    if !bytes.Equal(out.Bytes(),raw[q.off:q.off+q.n]){t.Fatal("eager control changed")}
    n,_,e:=repSCReadParquetRange(c,q.off,0);mustOK(t,e)
    if len(n)!=0 {t.Fatal("zero range is not empty")}
    t.Logf("MA4266 scoped fixture=%s range=%s eager=%.0f scoped=%.0f",f.File,q.name,base,scoped)
}
'''+x)
b.write_text(s)
