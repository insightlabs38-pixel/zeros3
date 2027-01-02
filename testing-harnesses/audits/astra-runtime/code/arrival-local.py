"""Same build for all policies. Reader-owned counters, published on
close only. 0/3 bypass, 1 anticipatory pages without an extra input,
2 full arrival. Trace selection is fixed per process."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
keys='closed runs lent owner joins absent carry prior early available private first reused capacity input'.split()
sub('type manifestReader struct {','''var arrivalMode atomic.Int32
var finishedRuns struct{'''+','.join(keys)+''' atomic.Int64}
type manifestReader struct {
    meter struct{'''+','.join(keys)+''' int64}
    extraInput bool''')
sub('r.announce()','''if mode:=arrivalMode.Load();mode==1||mode==2{
    r.announce()
    r.extraInput=mode==2
}''')
sub('if m.hasPeer() && m.m != nil && m.rng.start == 0','if m.extraInput && m.hasPeer() && m.m != nil && m.rng.start == 0')
sub('g.owner = &p.view','m.meter.carry++;m.meter.input+=n;p.view.isPrior=true;g.owner=&p.view')
sub('extraInput bool','extraInput,isPrior bool')
sub('g.readers++','m.meter.joins++;if a.isPrior{m.meter.prior++};g.readers++')
sub('s.current = m.group','s.current=m.group;m.meter.owner++')
sub('m.group.openPages(m, 0, len(m.locs))','m.meter.early++;m.group.openPages(m,0,len(m.locs))')
sub('m.joinSerial()','''m.joinSerial()
 m.meter.runs++
 if m.pr.loan!=nil{m.meter.lent++}
 if m.group==nil{m.meter.absent++}
 if m.group!=nil&&m.group.plan.Load()!=nil{m.meter.available++}''')
sub('p.buf, _ = serialBuffers.Get().(*serialBuffer)','m.meter.capacity+=int64(size);p.buf,_=serialBuffers.Get().(*serialBuffer)')
sub('r.data = dst','m.meter.first+=int64(len(dst));r.data=dst')
sub('tr.SerialShared.Add(int64(len(r.data)))','tr.SerialShared.Add(int64(len(r.data)))')
sub('if r.data != nil {\n\t\t\t\t\tif tr := m.pr.trace;', 'if r.data!=nil{m.meter.reused+=int64(len(r.data));if tr:=m.pr.trace;')
sub('return m.pr.verified(&m.window, k, sum, l, dst)','m.meter.private+=int64(l.logical);return m.pr.verified(&m.window,k,sum,l,dst)')
sub('m.interest.Add(-1)','m.meter.closed++\n'+'\n'.join(f'finishedRuns.{k}.Add(m.meter.{k})' for k in keys)+'\n m.interest.Add(-1)')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
 for block,perm:=range []string{"0132","1203","2310","3021","2310","3021","0132","1203"}{
  for turn,mode:=range perm{
   arrivalMode.Store(int32(mode-'0'))
   '''+'\n'.join('finishedRuns.'+k+'.Store(0)' for k in keys)+'''
   fmt.Printf("block=%d turn=%d mode=%c spec=%s\\n",block,turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.serialRuns{
        for j:=range l.s.serialRuns[i].intents{if l.s.serialRuns[i].intents[j].Load()!=nil{t.Fatal("cursor")}}
        if l.s.serialRuns[i].current!=nil{t.Fatal("run directory")}
    }
    fmt.Printf("reader '''+' '.join(k+'=%d' for k in keys)+'\\n",'+','.join('finishedRuns.'+k+'.Load()' for k in keys)+')')
(d/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
