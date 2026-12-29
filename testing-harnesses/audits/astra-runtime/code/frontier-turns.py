"""Disable cursor movement to hold every page through last close.
Both modes use the same plan layout and reserve actual page capacities.
A reduced headroom control limits only admissions to the shared pool.
The time integral counts leases, excluding pool retention after release."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='activePages peakPages releases earlyDrops leaseUS expanded'.split()
sub('type serialSlot struct {','''var labAdvance atomic.Bool
var labLimit atomic.Int64
var '''+','.join(names)+''' atomic.Int64
type serialSlot struct {''')
sub('type serialPages struct {','type serialPages struct {\n labClosed atomic.Bool')
sub('type serialPage struct {','type serialPage struct {\n since time.Time')
sub('m.advanceSerial(i - m.runStart)','if labAdvance.Load(){m.advanceSerial(i-m.runStart)}')
sub('if reserveBudget(&authLongHeld, int64(size), authLongBudget-pair) {','''if reserveBudget(&authLongHeld, int64(size), min(labLimit.Load(),authLongBudget-pair)) {
    p.since=time.Now()
    n:=activePages.Add(1)
    for old:=peakPages.Load();n>old;old=peakPages.Load(){if peakPages.CompareAndSwap(old,n){break}}''')
sub('page.buf = nil','''if !p.labClosed.Load(){earlyDrops.Add(1)}
    releases.Add(1)
    activePages.Add(-1)
    leaseUS.Add(time.Since(page.since).Microseconds())
    page.buf=nil''')
sub('g.readers--\n\tp := g.plan.Load()', '''g.readers--
    p:=g.plan.Load()
    if p!=nil && g.readers==0{p.labClosed.Store(true)}''')
a='func (r *packRunReader) record(w *packRunWindow, sum [32]byte, l packLoc, dst []byte) ([]byte, error) {'
sub(a,a+'\n if l.codec!=packCodecRaw {expanded.Add(int64(l.logical))}')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''labLimit.Store(authLongBudget)
if os.Getenv("TIGHT_PAGES")!=""{labLimit.Store(8<<20)}
fmt.Printf("pageB=%d capB=%d\\n",maxPackedChunkBytes,labLimit.Load())
for _, spec := range strings.Fields(os.Getenv("CASES")) {
    for turn,mode:=range "01011010010110" {
        labAdvance.Store(mode=='1')
        if activePages.Load()!=0{t.Fatal("outstanding page")}
        '''+';'.join(n+'.Store(0)' for n in names[1:])+'''
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    if activePages.Load()!=0{t.Fatal("retained pages")}
    for i:=range l.s.serialRuns{if l.s.serialRuns[i].current!=nil{t.Fatal("retained owner")}}
    for i:=range l.s.rangeRuns{if l.s.rangeRuns[i].current!=nil{t.Fatal("retained range")}}
    fmt.Printf("work '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join(n+'.Load()' for n in names)+')')
assert s.rstrip().endswith('}')
(d/'lab.go').write_text(s.rstrip()+'\n}\n')
