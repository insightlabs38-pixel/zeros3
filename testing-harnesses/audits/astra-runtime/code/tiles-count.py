"""BWI. Instrument actual fills, complete loan clearing, growth and nested
physical reads. Compile both schedules into the same diagnostic. Keep all
timing and RSS comparisons on the untouched engines."""
from pathlib import Path
import sys
d=Path(sys.argv[1])
p=d/'zeros3.go'
s=p.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='visits changes freshB clearsB fills bytesB resizes checkoutB slackB front ahead forwardB spareB reuse shortfall'.split()
sub('// demandTile plans', '''var planMode=os.Getenv("TILE_PLAN")
var tiles struct { '''+', '.join(names)+''' atomic.Int64 }
// demandTile plans''')
sub('want = demandTile(left, ceiling, old, authLongBudget-authLongHeld.Load(), readers)', '''tiles.visits.Add(1)
 if planMode=="BW" {
  planned:=demandTile(left, ceiling, old, authLongBudget-authLongHeld.Load(), readers)
  if min(planned,left)!=min(want,left){tiles.changes.Add(1)}
  want=planned
 }''')
a=s.index('func (p *authScratch) borrow(')
b=s.index('// put takes sole ownership',a)
x=s[a:b]
assert x.count('clear(b)')==1 and x.count('return make([]byte, n)')==1
sub(x,x.replace('clear(b)','tiles.clearsB.Add(int64(len(b)));clear(b)').replace('return make([]byte, n)','tiles.freshB.Add(n);return make([]byte, n)'))
sub('if n > old && !r.coverWindows(n, peer) {','if n > old && !r.coverWindows(n, peer) {tiles.shortfall.Add(1)')
sub('*buf = r.x.pool.output(r, n, peer)','''*buf = r.x.pool.output(r, n, peer)
 tiles.resizes.Add(1)
 tiles.checkoutB.Add(int64(len(*buf)))
 tiles.slackB.Add(int64(len(*buf))-n)
 }else{tiles.reuse.Add(1)''')
sub('r.win = want\n\treturn int(n)','''if ahead {tiles.ahead.Add(1); tiles.spareB.Add(n)}else{tiles.front.Add(1);tiles.forwardB.Add(n)}
 r.win=want
 return int(n)''')
sub('func (r *authObjReader) fill(buf []byte, off int64) error {','''func (r *authObjReader) fill(buf []byte, off int64) error {
 if r.x!=nil {tiles.fills.Add(1);tiles.bytesB.Add(int64(len(buf)))}''')
p.write_text(s)
p=d/'zeros3_astra_lab_test.go'
s=p.read_text()
sub('before := current()', '''if planMode!="BR" && planMode!="BW"{t.Fatal("TILE_PLAN")}
 readTiles:=func()[]int64{return []int64{'''+','.join('tiles.'+k+'.Load()' for k in names)+'''}}
 initial:=readTiles()
 before := current()''')
sub('after := current()', '''after := current()
 if authLongHeld.Load()!=0 || authLongBusy.Load()!=0{t.Fatal("live reconstruction")}
 fmt.Printf("tile=%s policy=%s",spec,planMode)
 for i,k:=range strings.Fields("'''+' '.join(names)+'''"){fmt.Printf(" %s=%d",k,readTiles()[i]-initial[i])}
 fmt.Println()''')
p.write_text(s)
