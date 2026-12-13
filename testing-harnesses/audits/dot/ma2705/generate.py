from pathlib import Path
import re,sys
root, extracted, comparator, real, out, test, actual =map(Path,sys.argv[1:])
s=root.read_text();e=extracted.read_text();c=comparator.read_text();r=real.read_text()
def grab(t,name):
 a=t.index('func '+name+'('); b=t.index('\n}\n',a)+3
 return t[a:b]
def edit(t,a,b):
 assert t.count(a)==1,a
 return t.replace(a,b)
old=grab(s,'planWholeGroups')
new=edit(grab(e,'reapedWhole'), 'func reapedWhole(', 'func planWholeGroups(')
new=edit(new,'\n\t\tp.heapPeak = max(p.heapPeak, len(far))','')
s=edit(s,old,new)
lo=s.index('// wholePrefetch');s=s[:lo]+grab(c,'(h *wholeFar) pushTyped')+'\n'+grab(c,'(h *wholeFar) popTyped')+'\n'+s[lo:]
out.write_text(s)
a=c.index('func (h *wholeFar) pushTyped(');b=c.index('type ma2698Input',a)
c=c[:a]+c[b:]
a=c.index('"archive/tar"')
c=c[:a]+'"container/heap"\n"math"\n'+c[a:]
c=edit(c,'{"stock", stockWhole}, {"reap", reapedWhole}, {"index", indexedWhole},','{"stock", ma2705StockWhole}, {"reap", planWholeGroups},')
c=c.replace('want := stockWhole(', 'want := ma2705StockWhole(')
c=c.replace('TestMA2698ExactNextUseTraces','TestMA2705ExactNextUseTraces').replace('BenchmarkMA2698NextUsePlan','BenchmarkMA2705NextUsePlan')
c=re.sub(r't.Logf\("MA2698 .*?heap_new=.*?got.heapPeak\)', 't.Logf("MA2705 %s bytes=%d arm=%s reads=%d exact", name, budget, arm.name, len(got.reads))',c)
assert '.heapPeak' not in c
test.write_text(c+'\n'+edit(old,'func planWholeGroups(','func ma2705StockWhole('))
r=edit(r,'func TestLR790RealVerificationSchedules(', 'func TestMA2705ActualVerificationSchedules(')
a=r.index('type lr790Item');b=r.index('func TestMA2705',a);r=r[:a]+r[b:]
r=edit(r,'\n\t"cmp"','')
r=r.replace('\n\t\t\t\tunits := make([]int64, tbl.len())','').replace('\n\t\t\t\t\tunits[i] = 1','')
a=r.index('stock := planWhole(tbl, ms, s.wholeOrder(tbl, ms), budget)')
b=r.index('\n\t\t\t\t\tfor _, v := range arm',a)
r=r[:a]+'''at:=s.wholeOrder(tbl,ms)
					stock := planWhole(tbl, ms, at, budget)
					old := ma2705StockWhole(tbl, ms, wholeGroups(tbl,ms,at),budget,wholeScratch(tbl))
					if !planSame(stock,old){t.Fatal("whole-object verification schedule changed")}
					arm:=[]struct{name string;p *wholePlan}{{"bounded",stock}}'''+r[b:]
assert 'units' not in r and 'lr790Candidate' not in r
actual.write_text(r)
