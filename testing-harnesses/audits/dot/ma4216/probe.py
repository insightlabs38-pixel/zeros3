from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4204","MA4216")
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
s=s.replace('"sync/atomic"','"reflect"\n"sync"')
s=s.replace('var ma4176FooterWidth atomic.Int32','').replace('defer ma4176FooterWidth.Store(0)','').replace('ma4176FooterWidth.Store(width)','')
one('[]int32{0, -8, -32, -64}', '[]int32{0}')
one('c, e := env.open(root.Rep)\n\t\t\t\t\t\tmustOK(t, e)','''c, e := env.open(root.Rep)
    mustOK(t,e)
    if q.name=="tail"{
      wire,e:=ma4216StockRecipe(c)
      mustOK(t,e)
      old,e:=repPQParseRecipe(wire,repStructuredParquetLimits())
      mustOK(t,e)
      parsed,e:=repSCparquetParsedRecipe(c)
      mustOK(t,e)
      if !reflect.DeepEqual(old,parsed){t.Fatal("parsed structure drift")}
      baseAllocs:=testing.AllocsPerRun(12,func(){
        w,e:=ma4216StockRecipe(c)
        mustOK(t,e)
        _,e=repPQParseRecipe(w,repStructuredParquetLimits())
        mustOK(t,e)
      })
      directAllocs:=testing.AllocsPerRun(12,func(){_,e:=repSCparquetParsedRecipe(c);mustOK(t,e)})
      if directAllocs>=baseAllocs{t.Fatal("split adapter not cheaper",baseAllocs,directAllocs)}
      t.Logf("MA4216 parse allocs stock=%.0f split=%.0f",baseAllocs,directAllocs)
      if _,e:=repPQparseRecipeMembers(c.Rep.Recipe,c.Rep.Members[:len(c.Rep.Members)-1],true,repStructuredParquetLimits());e==nil{
          t.Fatal("inconsistent structured-member count accepted")
      }
      extra:=append(bytes.Clone(c.Rep.Recipe),1)
      if _,e:=repPQparseRecipeMembers(extra,c.Rep.Members,true,repStructuredParquetLimits());e==nil{
          t.Fatal("unexpected head trailer accepted")
      }
    }''')
one('regular, blocks, files := ma4118Footprint(t, d)', """
     var readers sync.WaitGroup
     for j:=0;j<12;j++ {
         readers.Add(1)
         go func(j int){
             defer readers.Done()
             off,n:=len(raw)-4096,4096
             if j%2==0 {off,n=int(pageOff),int(pageLen)}
             if got:=signed(f.File,off,n);!bytes.Equal(got,raw[off:off+n]){
                 t.Errorf("concurrent signed range %d differed",j)
             }
         }(j)
     }
     readers.Wait()
     regular, blocks, files := ma4118Footprint(t, d)""")
b.write_text(s)
