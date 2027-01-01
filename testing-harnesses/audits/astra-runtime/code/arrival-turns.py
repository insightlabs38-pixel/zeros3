"""0 and 3 CF policy, 1 keep predecessor only with a live approach,
2 additionally serve the first request using lazy shared pages.
No pack trace. Count shared work at the successful return and also
measure actual page capacity and never-joined early plans."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
names='calls busy groups matches checked expanded raw static carries charge late lateBytes reuse opened wasted pageBytes earlyBytes unusedBytes'.split()
sub('type serialGroup struct {','''var policyBits atomic.Int32
var labWork struct{'''+','.join(names)+''' atomic.Int64}
type serialGroup struct {''')
sub('type manifestReader struct {','type manifestReader struct {\n lagged,priorView bool')
sub('if m.hasPeer() && m.m != nil && m.rng.start == 0','if (policyBits.Load()==1||policyBits.Load()==2)&&m.hasPeer() && m.m != nil && m.rng.start == 0')
sub('g.owner = &p.view','p.view.priorView=true;g.owner=&p.view;labWork.carries.Add(1);labWork.charge.Add(n)')
sub('r.announce()', 'if v:=policyBits.Load();v==1||v==2{r.announce()}')
sub('if !partial && m.expected() {','if !partial&&policyBits.Load()==2&&m.expected(){labWork.opened.Add(1);m.group.early=true')
sub('type serialGroup struct {','type serialGroup struct {\n early,joined bool')
sub('g.readers++','g.joined=true;g.readers++')
sub('p.buf, _ = serialBuffers.Get().(*serialBuffer)','labWork.pageBytes.Add(int64(size));if g.early{labWork.earlyBytes.Add(int64(size))};p.buf,_=serialBuffers.Get().(*serialBuffer)')
sub('if r.data != nil {\n\t\t\t\t\tif tr := m.pr.trace;', '''if r.data!=nil{
    labWork.reuse.Add(int64(len(r.data)))
    if m.lagged{labWork.lateBytes.Add(int64(len(r.data)))}
    if tr:=m.pr.trace;''')
sub('if plan := g.plan.Load(); plan != nil {\n\t\tfor i := range plan.pages {','''if plan:=g.plan.Load();plan!=nil{
    if g.early&&!g.joined{labWork.wasted.Add(1)}
    for i:=range plan.pages{''')
sub('serialBuffers.Put(b)','if g.early&&!g.joined{labWork.unusedBytes.Add(int64(cap(b)))};serialBuffers.Put(b)')
i=s.index('func (m *manifestReader) joinSerial()')
j=s.index('type serialPrior struct ',i)
x=s[i:j]
y=x.replace('if !s.mu.TryLock() {','m.lagged=false;labWork.calls.Add(1);if !s.mu.TryLock(){labWork.busy.Add(1)')
y=y.replace('g.readers++','''last:=a.locs[i+n-1]
    labWork.checked.Add(int64(last.off-a.locs[i].off)+int64(last.stored)+a.window.rh)
    if a.priorView{m.lagged=true;labWork.late.Add(1)}
    labWork.matches.Add(1)
    g.readers++''')
y=y.replace('s.current = m.group','labWork.groups.Add(1);s.current=m.group')
assert y.count('labWork.')==7
sub(x,y)
a='func (r *packRunReader) record(w *packRunWindow, sum [32]byte, l packLoc, dst []byte) ([]byte, error) {'
sub(a,a+'''
    if l.codec==packCodecRaw{labWork.raw.Add(int64(l.logical))}else{
      labWork.expanded.Add(int64(l.logical))
      if l.codec==packCodecStatic{labWork.static.Add(int64(l.logical))}
    }''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for i := j; i < n; i += c {','''if os.Getenv("LAG_START")!=""{time.Sleep(time.Duration(j)*11*time.Millisecond)}
                for i:=j;i<n;i+=c{''')
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
 for block,perm:=range []string{"0132","1203","2310","3021","2310","3021","0132","1203"}{
  for turn,mode:=range perm{
   policyBits.Store(int32(mode-'0'))
   '''+'\n'.join('labWork.'+k+'.Store(0)' for k in names)+'''
   fmt.Printf("block=%d turn=%d mode=%c spec=%s\\n",block,turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.rangeRuns{
        for j:=range l.s.serialRuns[i].intents{if l.s.serialRuns[i].intents[j].Load()!=nil{t.Fatal("outstanding cursor")}}
        if l.s.rangeRuns[i].current!=nil || l.s.serialRuns[i].current!=nil {t.Fatal("unreleased directory")}
    }
    fmt.Printf("work '''+' '.join(k+'=%d' for k in names)+'\\n",'+','.join('labWork.'+k+'.Load()' for k in names)+')')
(d/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
