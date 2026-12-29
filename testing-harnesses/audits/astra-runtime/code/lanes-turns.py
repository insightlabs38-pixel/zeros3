from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)

# Keep the ready CRC, hit and tail paths. 0 CW, 1 serialized on
# this object after the first page, 2 DD under observed competition.
a='func (r *packPrefixReader) readyPrefix() []byte {'
i=s.index(a)
j=s.index('b := r.head',i)
s=s[:i]+'''var hotTurn struct{
    mode atomic.Int32
    busy,admitted,wait,pages,hitBytes,resumed,now,peak atomic.Int64
}
'''+a+'''
    g:=&hotTurn
    if p:=r.chain; p!=nil && r.offset!=0 {
        m:=g.mode.Load()
        if m==1 || m==2 && p.crowded(r.s.fg.n.Load(),runtime.GOMAXPROCS(0)){
            g.admitted.Add(1)
            if !p.ready.TryLock(){
                g.busy.Add(1)
                start:=time.Now()
                p.ready.Lock()
                g.wait.Add(int64(time.Since(start)))
            }
            defer p.ready.Unlock()
        }
    }
    n:=g.now.Add(1)
    for old:=g.peak.Load();old<n;old=g.peak.Load(){if g.peak.CompareAndSwap(old,n){break}}
    defer g.now.Add(-1)
    g.pages.Add(1)
    '''+s[j:]
edit('slot.seen = idx + 1','hotTurn.resumed.Add(servedPart);slot.seen=idx+1')
edit('r.hashPart(b[lo:hi])','g.hitBytes.Add(hi-lo);r.hashPart(b[lo:hi])')
(out/'zeros3.go').write_text(s)
s=(out/'lab.go').read_text()
edit('"runtime"','"runtime"\n"runtime/metrics"')
edit('func TestAstraLab(','''// Runtime samples are process-wide and include signed clients. Report
// counts in the actual runtime bins. Never infer absolute wait time
// for a specific request or goroutine class from this histogram.
func hotSamples() *metrics.Float64Histogram{
    sample:=[]metrics.Sample{{Name:"/sched/latencies:seconds"}}
    metrics.Read(sample)
    return sample[0].Value.Float64Histogram()
}

func TestAstraLab(''')
edit('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,target:=range strings.Fields(os.Getenv("CASES")){
    for order,perm:=range []string{"012","120","201","210","102","021"}{
        w:=l.s.win.Load()
        if w.collecting.Load()!=0 {t.Fatal("unsettled collector")}
        l.s.win.Store(newWinCache(w.budget))
        for turn,mode:=range "0"+perm{
            spec:=target
            if turn==0{spec="exe/0/1/4"}
            g:=&hotTurn
            g.mode.Store(int32(mode-'0'))
            g.wait.Store(0);g.admitted.Store(0);g.busy.Store(0);g.peak.Store(0)
            g.resumed.Store(0);g.pages.Store(0);g.hitBytes.Store(0)
            tr.PrefixJoined.Store(0)
            fmt.Printf("order=%d turn=%d mode=%c spec=%s\\n",order,turn,mode,spec)''')
edit('u0, _ := cpu()', 'hist0:=hotSamples()\nu0, _ := cpu()')
i=s.rindex('active.Wait()')+len('active.Wait()')
s=s[:i]+'''
    hist1:=hotSamples()
    var samplesAll,slow,verySlow uint64
    for k,v:=range hist1.Counts{
        d:=v-hist0.Counts[k]
        samplesAll+=d
        if hist1.Buckets[k]>=0.001{slow+=d}
        if hist1.Buckets[k]>=0.010{verySlow+=d}
    }
    if g.now.Load()!=0 || l.s.win.Load().collecting.Load()!=0{t.Fatal("hot work pending")}
    fmt.Printf("hot joined=%d bytes=%d resumed=%d pages=%d admitted=%d queued=%d waitNS=%d peak=%d samplesAll=%d ge1ms=%d ge10ms=%d\\n",
        tr.PrefixJoined.Load(),g.hitBytes.Load(),g.resumed.Load(),g.pages.Load(),g.admitted.Load(),g.busy.Load(),g.wait.Load(),g.peak.Load(),samplesAll,slow,verySlow)
''' +s[i:]
(out/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
