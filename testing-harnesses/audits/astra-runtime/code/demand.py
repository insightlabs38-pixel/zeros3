"""Generate a separate lab-only diagnostic from the exact stripe workload.
No changes to engine source. Dormant duplicate plans only change interest.
They never start a worker, request bytes or count as pipelined clients."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('func TestAstraLab(', 'func TestAstraDemand(')
a='for _, spec := range strings.Fields(os.Getenv("CASES")) {'
assert s.count(a)==1
s=s.replace(a,'''if os.Getenv("APART")!="1" || pipeWorkers!=2 {t.Fatal("expected disjoint, two workers")}
    _,sm,err:=l.s.headServed("b","exe")
    if err!=nil{t.Fatal(err)}
    for _,arm:=range []string{"warm","natural","forced","forced","natural","forced","natural","natural","forced"} {
        spec:="exe/4481/3/174"
        if arm=="warm"{spec="exe/4481/3/33"}''')
a='// Model a single costly prior completion, outside the measured'
assert s.count(a)==1
s=s.replace(a,'''var parked []*manifestReader
        used:=map[int]bool{}
        for j:=0;j<c;j++ {
            lo:=int64(313+j*(size+(512<<10)))
            r:=l.s.newServedReader(sm,byteRange{lo,lo+int64(size)-1})
            sum:=sm.sum(r.idx)
            key:=int(sum[0])%len(l.s.runInterest)
            if used[key]{t.Fatal("fixture collision",key)}
            used[key]=true
            if arm=="forced"{r.watchRun()}
            parked=append(parked,r)
        }
        fmt.Printf("probe=%s buckets=%d streams=%d\\n",arm,len(used),pipeStreamLimit)
        '''+a)
a='slices.Sort(first)'
assert s.count(a)==1
s=s.replace(a,'''for _,r:=range parked{r.close()}
        settled:=func()bool{
            if l.s.pipeStreams.Load()!=0{return false}
            for i:=range l.s.runInterest{if l.s.runInterest[i].Load()!=0{return false}}
            return true
        }
        limit:=time.Now().Add(time.Second)
        for !settled()&&time.Now().Before(limit){runtime.Gosched()}
        if !settled(){t.Fatal("unclosed readers")}
        for i:=range l.s.runInterest{if l.s.runInterest[i].Load()!=0{t.Fatal("unclosed interest")}}
        '''+a)
Path(sys.argv[2]).write_text(s)
