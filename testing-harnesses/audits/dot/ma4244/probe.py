from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4216","MA4244").replace("ma4216StockRecipe","ma4244SerializedRecipe")
i=s.index("baseAllocs :=")
j=s.index("if directAllocs >= baseAllocs",i)
s=s[:i]+'''st, e:=ma4244StockSplit(c.Rep.Recipe,c.Rep.Members,true,repStructuredParquetLimits())
    mustOK(t,e)
    if !reflect.DeepEqual(st,parsed){t.Fatal("layout reserve changed parse")}
    baseAllocs:=testing.AllocsPerRun(12,func(){
        _,e:=ma4244StockSplit(c.Rep.Recipe,c.Rep.Members,true,repStructuredParquetLimits());mustOK(t,e)
    })
    directAllocs:=testing.AllocsPerRun(12,func(){
        _,e:=repPQparseRecipeMembers(c.Rep.Recipe,c.Rep.Members,true,repStructuredParquetLimits());mustOK(t,e)
    })
'''+s[j:]
s=s.replace("split adapter not cheaper","bounded explicit padding did not reduce allocation calls")
b.write_text(s)
