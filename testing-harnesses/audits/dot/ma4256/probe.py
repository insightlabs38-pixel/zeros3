from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func TestMA4244ParquetFooterComponents")
s=s[:i]+s[i:].replace("TestMA4244ParquetFooterComponents","TestMA4256ParserReplay",1)
s=s.replace('"sync"','"runtime"\n"time"\n"sort"')
s=s.replace('"reflect"','"reflect"')
s=s.replace("_, blank, _ := ma4118Footprint(t, d)","")
s=s.replace("var pageOff, pageLen int64","var pageLen int64").replace("pageOff, pageLen = s.Off, min(4096, s.Total)","pageLen = min(4096, s.Total)")
lo=s.index("signed := gf2SignedReader")
hi=s.index("\n\t\t\t\t})",lo)
replacement='''
    before,e:=ma4244StockSplit(c.Rep.Recipe,c.Rep.Members,true,repStructuredParquetLimits())
    mustOK(t,e)
    after,e:=repPQparseRecipeMembers(c.Rep.Recipe,c.Rep.Members,true,repStructuredParquetLimits())
    mustOK(t,e)
    if !reflect.DeepEqual(before,after){t.Fatal("direct parsed structure differs")}
    counts:=map[int]int{}
    total:=0
    for _,s:=range after.Segs{
        if s.Lay.LvlExpl {counts[len(s.Lay.LvlPad)]++;total+=len(s.Lay.LvlPad)}
        if s.Lay.ValExpl {counts[len(s.Lay.ValPad)]++;total+=len(s.Lay.ValPad)}
    }
    sizes:=make([]int,0,len(counts))
    for sz:=range counts {sizes=append(sizes,sz)}
    sort.Ints(sizes)
    for _,sz:=range sizes {t.Logf("MA4256 pads fixture=%s width=%d count=%d per_slice=%d",f.File,width,counts[sz],sz)}
    t.Logf("MA4256 pad-total fixture=%s width=%d values=%d",f.File,width,total)
    limit:=12
    for round:=range 8{
       for arm:=range 2{
          v:=(arm+round)%2
          fn:=ma4244StockSplit
          if v==1{fn=repPQparseRecipeMembers}
          runtime.GC()
          var before,after runtime.MemStats
          runtime.ReadMemStats(&before)
          cpu0:=ma4256CPU(t)
          t0:=time.Now()
          var result *repPQRecipe
          for range limit{
             var e error
             result,e=fn(c.Rep.Recipe,c.Rep.Members,true,repStructuredParquetLimits())
             if e!=nil {t.Fatal(e)}
          }
          elapsed:=time.Since(t0)
          cpu:=ma4256CPU(t)-cpu0
          runtime.ReadMemStats(&after)
          if result==nil||result.Size!=c.Rep.Size{t.Fatal("wrong parse size")}
          runtime.KeepAlive(result)
          t.Logf("MA4256 parser fixture=%s width=%d round=%d arm=%d iterations=%d alloc_b=%d alloc_n=%d cpu_ns=%d ns=%d",f.File,width,round,v,limit,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,cpu,elapsed.Nanoseconds())
       }
    }
'''
s=s[:lo]+replacement+s[hi:]
s=s.replace('t.Logf("MA4244 exact: %s whole, typed page and footer via native signed range", f.File)','t.Logf("MA4256 exact: %s same parsed recipe",f.File)')
s+='''
func ma4256CPU(t *testing.T)int64{
    t.Helper()
    var t0 syscall.Rusage
    mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&t0))
    return t0.Utime.Nano()+t0.Stime.Nano()
}
'''
b.write_text(s)
