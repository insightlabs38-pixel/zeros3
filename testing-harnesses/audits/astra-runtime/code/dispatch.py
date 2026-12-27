"""Same binary and fixed workloads for diagnosing drift. These are dispatch
policies inside CA. They share all metadata, counters, allocator and pool
paths. Use original fresh-process arms for qualification and footprint."""
from pathlib import Path
import sys
d=Path(sys.argv[1])
src=d/'zeros3.go'
s=src.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('type packTrace struct {','''var dispatchMode atomic.Value
func init(){dispatchMode.Store("BR")}
func dispatchPolicy() string{return dispatchMode.Load().(string)}
type packTrace struct {
    expanded atomic.Int64
    rolled atomic.Int64''')
sub('if r.decoded += int(l.logical);','''if r.trace!=nil && l.codec!=packCodecRaw{r.trace.expanded.Add(int64(l.logical))}
    if r.decoded += int(l.logical);''')
# CB allows the spare worker of a single active stream to finish
# a trailing run instead of waiting two groups in. CW charges all
# complete outputs. Both use the existing worker/byte fallback.
sub('type pipeTask struct {','type pipeTask struct {\n solo bool')
sub('if n > 2*maxPackedChunkBytes && t.startRoll(pr) {','''policy:=dispatchPolicy()
    trailing:=policy=="CB" && t.worker && t.solo && !t.front.Load() && authLongBusy.Load()==0
    if n>2*maxPackedChunkBytes && policy!="CW" && !trailing && t.startRoll(pr){''')
sub('t.stage(pr)','''t.solo=p.s.pipeStreams.Load()==1
    if dispatchPolicy()=="BR"{t.data,t.errs=pr.read(t.sums,t.locs)}else{t.stage(pr)}''')
sub('if t.worker && !t.front.Load() {','if dispatchPolicy()=="CA" && t.worker && !t.front.Load() {')
sub('if t.paired && t.tryCohort(wire) {','''policy:=dispatchPolicy()
    join:=policy=="BX" && pr.stream!=nil && pr.stream.pipeStreams.Load()>1 || policy=="CA" && t.paired
    if join && t.tryCohort(wire){''')
sub('b, _ := rollPairs.Get().(*rollPair)','''if pr.trace!=nil{pr.trace.rolled.Add(1)}
    b, _ := rollPairs.Get().(*rollPair)''')
src.write_text(s)
src=d/'lab.go'
s=src.read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''ticks:=func()(total,steal int64){
  q,e:=os.ReadFile("/proc/stat")
  if e!=nil{t.Fatal(e)}
  f:=strings.Fields(strings.SplitN(string(q),"\\n",2)[0])
  for i:=1;i<=8;i++{
    v,e:=strconv.ParseInt(f[i],10,64)
    if e!=nil{t.Fatal(e)}
    total+=v
    if i==8{steal=v}
  }
  return
}
for i,arg:=range strings.Fields(os.Getenv("CASES")){
 mode,spec,ok:=strings.Cut(arg,":")
 if !ok || !slices.Contains([]string{"BR","BV","BX","CA","CB","CW"},mode){t.Fatal(arg)}
 dispatchMode.Store(mode)
 fmt.Printf("block=%d position=%d arm=%s\\n",i/4,i%4,mode)
 n0,s0:=ticks()
 e0,runs0:=tr.expanded.Load(),tr.rolled.Load()''')
sub('after := current()', '''after := current()
 n1,s1:=ticks()
 fmt.Printf("ticks=%d steal=%d expanded=%d roll=%d\\n",n1-n0,s1-s0,tr.expanded.Load()-e0,tr.rolled.Load()-runs0)
 if packPrepared.Load()!=0{t.Fatal("prepared balance")}''')
src.write_text(s)
