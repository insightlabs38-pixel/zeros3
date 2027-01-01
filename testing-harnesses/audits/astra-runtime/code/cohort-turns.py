"""Two copies per policy. Modes 0,3 single group. 1,2 independent
regions. All readers retain full wire validation and byte admission.
Count actual shared bytes and multi-owner matches separately."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
names='calls busy groups matches checked expanded raw static additional older full inspected'.split()
sub('type serialGroup struct {','''var policyBits atomic.Int32
var labWork struct{'''+','.join(names)+''' atomic.Int64}
type serialGroup struct {''')
sub('n++\n\t\ta := g.owner.locs','n++;labWork.inspected.Add(1);a:=g.owner.locs')
sub('return best, best != nil || n < limit','''if best==nil&&n>=limit{labWork.full.Add(1)}
    return best,best!=nil||n<limit''')
i=s.index('func (m *manifestReader) joinSerial()')
j=s.index('func (m *manifestReader) leaveSerial()',i)
x=s[i:j]
y=x.replace('if !s.mu.TryLock() {','labWork.calls.Add(1);if !s.mu.TryLock(){labWork.busy.Add(1)')
y=y.replace('if partial && g != nil {','if partial&&g!=nil&&(policyBits.Load()==1||policyBits.Load()==2){')
y=y.replace('g.readers++','''last:=a.locs[i+n-1]
    labWork.checked.Add(int64(last.off-a.locs[i].off)+int64(last.stored)+a.window.rh)
    if g!=s.current{labWork.older.Add(1)}
    labWork.matches.Add(1)
    g.readers++''')
y=y.replace('s.current = m.group','labWork.groups.Add(1);if s.current!=nil{labWork.additional.Add(1)};s.current=m.group')
assert 'policyBits' in y and y.count('labWork.')==7
sub(x,y)
a='func (r *packRunReader) record(w *packRunWindow, sum [32]byte, l packLoc, dst []byte) ([]byte, error) {'
sub(a,a+'''
    if l.codec==packCodecRaw{labWork.raw.Add(int64(l.logical))}else{
      labWork.expanded.Add(int64(l.logical))
      if l.codec==packCodecStatic{labWork.static.Add(int64(l.logical))}
    }''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('if striped && (size <= 0 || size*c > len(body)) {','''div:=c
    if os.Getenv("PAIRED")!=""{
      if !striped||c%2!=0{t.Fatal("need pairs")}
      div=c/2
    }
    if striped && (size<=0||div==0||size>len(body)/div){''')
sub('width := len(body) / c','width:=len(body)/div')
sub('lo = j*width + lo%(width-size+1)','lo = (j%div)*width + lo%(width-size+1)')
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
 for block,perm:=range []string{"0132","1203","2310","3021","2310","3021","0132","1203"}{
  for turn,mode:=range perm{
   policyBits.Store(int32(mode-'0'))
   '''+'\n'.join('labWork.'+k+'.Store(0)' for k in names)+'''
   fmt.Printf("block=%d turn=%d mode=%c spec=%s\\n",block,turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.rangeRuns{
        if l.s.rangeRuns[i].current!=nil || l.s.serialRuns[i].current!=nil {t.Fatal("unreleased directory")}
    }
    fmt.Printf("work '''+' '.join(k+'=%d' for k in names)+'\\n",'+','.join('labWork.'+k+'.Load()' for k in names)+')')
(d/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
