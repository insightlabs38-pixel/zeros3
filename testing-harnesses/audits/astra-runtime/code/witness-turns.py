"""Same binary for the two independent choices. Mode bits 1=EI moves,
2=EJ promotion. All four pay for the counters and interval guards.
Count work, including active input comparisons and late arrivals."""
from pathlib import Path
import sys
d,src,moves=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
def copybody(s):
    i=s.index('func scCopy(')
    return s[i:s.index('\n}',i)+2]
x=copybody(s)
y=copybody((moves/'zeros3.go').read_text())
assert x==copybody(Path('zeros3.go').read_text()) and x!=y
sub(x,x+'\n'+y.replace('func scCopy(', 'func testMoves('))
i=s.index('return scCopy(out, d.lits')
s=s[:i]+'if policyBits.Load()&1!=0{'+s[i:s.index('\n',i)].replace('scCopy(','testMoves(')+'}\n'+s[i:]
names='calls busy groups matches transfers late sharedLate checked expanded raw static'.split()
sub('type serialGroup struct {','''var policyBits atomic.Int32
var labWork struct{'''+','.join(names)+''' atomic.Int64}
type serialGroup struct {
    promoted bool''')
sub('type manifestReader struct {','type manifestReader struct {\n lateMatch bool')
i=s.index('func (m *manifestReader) joinSerial()')
j=s.index('func (m *manifestReader) leaveSerial()',i)
x=s[i:j]
y=x.replace('if !s.mu.TryLock() {','m.lateMatch=false; labWork.calls.Add(1);if !s.mu.TryLock(){labWork.busy.Add(1)')
y=y.replace('if m.interest != nil {','if m.interest!=nil&&policyBits.Load()&2!=0{')
y=y.replace('i += a.serialShift','''last:=a.locs[i+n-1]
    labWork.checked.Add(int64(last.off-a.locs[i].off)+int64(last.stored)+a.window.rh)
    i+=a.serialShift''')
y=y.replace('g.readers++','''if g.promoted{m.lateMatch=true;labWork.late.Add(1)}
    labWork.matches.Add(1)
    g.readers++''')
y=y.replace('s.current = m.group','labWork.groups.Add(1);s.current=m.group')
assert 'policyBits' in y and y.count('labWork.')==6
sub(x,y)
sub('g.owner = m.later','''g.owner=m.later
    if g.owner!=nil{g.promoted=true;labWork.transfers.Add(1)}''')
sub('tr.SerialShared.Add(int64(len(r.data)))','''tr.SerialShared.Add(int64(len(r.data)))
    if m.lateMatch{labWork.sharedLate.Add(int64(len(r.data)))}''')
a='func (r *packRunReader) record(w *packRunWindow, sum [32]byte, l packLoc, dst []byte) ([]byte, error) {'
sub(a,a+'''
    if l.codec==packCodecRaw{labWork.raw.Add(int64(l.logical))}else{
      labWork.expanded.Add(int64(l.logical))
      if l.codec==packCodecStatic{labWork.static.Add(int64(l.logical))}
    }''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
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
