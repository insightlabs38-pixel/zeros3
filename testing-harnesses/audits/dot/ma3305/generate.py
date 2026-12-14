from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (s *Store) maintBegin(")
j=s.index("\n// maintEnd",i)
r=s[i:j]
old='''s.commitMu.Lock()
\tdefer s.commitMu.Unlock()
\ts.mu.Lock()
\tdefer s.mu.Unlock()'''
assert r.count(old)==1
r=r.replace(old,'''s.commitMu.Lock()
    s.mu.Lock()
    lockedAt:=time.Now()
    released:=false
    unlock:=func(){
        held:=time.Since(lockedAt)
        s.mu.Unlock()
        s.commitMu.Unlock()
        if trace:=ma3305Hold.Load();trace!=nil{(*trace)(s,held)}
    }
    defer func(){
        if !released { unlock() }
    }()''')
q="\tst := s.packSnap()\n\tfor i, p := range st.packs {"
assert r.count(q)==1
r=r.replace(q,'''    st:=s.packSnap()
    ep.idle.jSeq=ep.jSeq
    if ma3305Early.Load(){
        // Writers which proceed while we build the captured roster see
        // this epoch before either publication lock is released.
        s.maint.Store(ep)
        released=true
        unlock()
    }
    if at:=ma3305Cut.Load();at!=nil{(*at)(s)}
    for i,p:=range st.packs {''')
q="\tep.idle.jSeq = ep.jSeq\n\ts.maint.Store(ep)"
assert r.count(q)==1
r=r.replace(q,"if !released{s.maint.Store(ep)}")
b.write_text(s[:i]+r+s[j:]+"\nvar ma3305Early atomic.Bool\nvar ma3305Cut atomic.Pointer[func(*Store)]\nvar ma3305Hold atomic.Pointer[func(*Store,time.Duration)]\n")
