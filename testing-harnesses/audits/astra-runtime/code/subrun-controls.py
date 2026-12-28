"""Diagnostic overlay over CF. Use one code image, one store per process.
Disable shifted matches for the CD path, or count a verified candidate and
decline the loan for the compare-only path. The latter can change subsequent
group membership. Neither the instrumentation nor the mode is native."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('type serialSlot struct {','''var labPolicy atomic.Int32
var labChecked, labCalls, labOverlap, labDrop, labDecline, labBusy atomic.Int64
var labRecords, labExpansion atomic.Int64

type serialSlot struct {''')
sub('partial := m.interest != nil','''mode:=labPolicy.Load()
    partial := mode!=0 && m.interest != nil''')
sub('s = &m.s.rangeRuns[','labCalls.Add(1)\n s = &m.s.rangeRuns[')
i=s.index('func (m *manifestReader) joinSerial()')
j=s.index('func (m *manifestReader) leaveSerial()',i)
old=s[i:j]
new=old.replace('if !s.mu.TryLock() {','if !s.mu.TryLock() {\n if partial {labBusy.Add(1)}')
new=new.replace('if n == 0 {','''if n>0 {
                 labOverlap.Add(1)
                 last:=a.locs[i+n-1]
                 labChecked.Add(int64(last.off+uint64(last.stored)-a.locs[i].off)+a.window.rh)
                 if mode==1 {return}
             }
             if n == 0 {
                 labDrop.Add(1)''')
new=new.replace('default:\n','default:\n if partial {labDecline.Add(1)}\n')
assert all(x+'.Add(' in new for x in ['labBusy','labChecked','labDrop','labDecline'])
sub(old,new)
a='func (r *packRunReader) record(w *packRunWindow, sum [32]byte, l packLoc, dst []byte) ([]byte, error) {'
sub(a,a+'''
    if l.codec!=packCodecRaw {
        labRecords.Add(1)
        labExpansion.Add(int64(l.logical))
    }''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _, spec := range strings.Fields(os.Getenv("CASES")) {
    for turn,mode:=range "012012120201210102021" {
        labPolicy.Store(int32(mode-'0'))
        for _,c:=range []*atomic.Int64{&labCalls,&labBusy,&labChecked,&labOverlap,&labDrop,&labDecline,&labRecords,&labExpansion}{c.Store(0)}
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    fmt.Printf("work calls=%d busy=%d matched=%d checked=%d miss=%d rejected=%d expanded=%d records=%d\\n",labCalls.Load(),labBusy.Load(),labOverlap.Load(),labChecked.Load(),labDrop.Load(),labDecline.Load(),labExpansion.Load(),labRecords.Load())''')
# Close the extra loop just before the end of TestAstraLab.
assert s.rstrip().endswith('}')
s=s.rstrip()+'\n}\n'
(d/'lab.go').write_text(s)
