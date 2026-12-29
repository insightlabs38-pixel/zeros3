"""Compare original CF, successor only and successor with four live
intervals per pack bucket. The latter is diagnostic. Only ordinary exact
joins consume a page. No change to eviction, charge, input or output."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)

stats='calls busy checked miss overlap clash extra promotion late lateBytes extraBytes expanded records'.split()
ids=['trial'+k for k in stats]
sub('type serialSlot struct {','var labPolicy atomic.Int32\nvar '+','.join(ids)+' atomic.Int64\ntype serialSlot struct {')
sub('type serialGroup struct {','''type serialGroup struct {
    trialNext *serialGroup // same mutex as current
    handed,extra bool''')
sub('serialShift int //','trialLate bool\n serialShift int //')
i=s.index('func (m *manifestReader) joinSerial()')
j=s.index('func (m *manifestReader) leaveSerial()',i)
old=s[i:j]
new=old.replace('m.serialShift = 0','''m.serialShift = 0
    m.trialLate=false
    mode:=labPolicy.Load()
    if partial {trialcalls.Add(1)}''')
new=new.replace('if !s.mu.TryLock() {','if !s.mu.TryLock() {\n if partial {trialbusy.Add(1)}')
new=new.replace('if g := s.current; g != nil {','''count:=0
    for g:=s.current;g!=nil;g=g.trialNext{
        count++''')
new=new.replace('a.window.rh != m.window.rh {\n\t\t\treturn','a.window.rh != m.window.rh {\n            continue')
new=new.replace('if n == 0 {\n\t\t\t\treturn','''if n>0 {
                last:=a.locs[i+n-1]
                trialchecked.Add(int64(last.off+uint64(last.stored)-a.locs[i].off)+a.window.rh)
                trialoverlap.Add(1)
            }
            if n==0 {
                trialmiss.Add(1)
                continue''')
new=new.replace('max(i, p.lo) < 2 {\n\t\t\t\treturn','max(i, p.lo) < 2 {\n                trialclash.Add(1)\n                continue')
new=new.replace('g.successor = m','if mode!=0 {g.successor=m}')
new=new.replace('g.readers++','''if g.handed {m.trialLate=true;triallate.Add(1)}
        g.readers++''')
new=new.replace('for _, l := range m.locs {','''if count!=0 && (!partial || mode!=2 || count>=4){return}
    for _, l := range m.locs {''')
new=new.replace('s.current = m.group','''if count>0 {
        trialextra.Add(1)
        m.group.extra=true
        m.group.trialNext=s.current
    }
    s.current = m.group''')
assert new.count('continue')==3 and new.count('trialNext')==2
sub(old,new)
sub('''if g.owner == nil {
			s.current = nil
		}''','''if g.owner==nil {
            link:=&s.current
            for *link!=g {link=&(*link).trialNext}
            *link,g.trialNext=g.trialNext,nil
        }else{
            g.handed=true
            trialpromotion.Add(1)
        }''')
sub('tr.SerialShared.Add(int64(len(r.data)))','''tr.SerialShared.Add(int64(len(r.data)))
                    if m.trialLate {triallateBytes.Add(int64(len(r.data)))}
                    if g.extra {trialextraBytes.Add(int64(len(r.data)))}''')
a='func (r *packRunReader) record(w *packRunWindow, sum [32]byte, l packLoc, dst []byte) ([]byte, error) {'
sub(a,a+'''
    if l.codec!=packCodecRaw {
        trialrecords.Add(1)
        trialexpanded.Add(int64(l.logical))
    }''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _, spec := range strings.Fields(os.Getenv("CASES")) {
    for turn,mode:=range "012012120201210102021" {
        labPolicy.Store(int32(mode-'0'))
        for _,c:=range []*atomic.Int64{&'''+',&'.join(ids)+'''}{c.Store(0)}
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.rangeRuns{
        if l.s.rangeRuns[i].current!=nil || l.s.serialRuns[i].current!=nil {t.Fatal("unreleased directory")}
    }
    fmt.Printf("work '''+' '.join(k+'=%d' for k in stats)+'\\n",'+','.join(x+'.Load()' for x in ids)+')')
assert s.rstrip().endswith('}')
(d/'lab.go').write_text(s.rstrip()+'\n}\n')
