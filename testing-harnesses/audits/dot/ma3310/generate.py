from pathlib import Path
import subprocess
import sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3301"/"generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("func (s *Store) maintBegin(");j=s.index("\n// maintEnd",i)
t=s[i:j]
q='''s.commitMu.Lock()
\tdefer s.commitMu.Unlock()
\ts.mu.Lock()
\tdefer s.mu.Unlock()'''
assert t.count(q)==1
t=t.replace(q,'''s.commitMu.Lock()
    s.mu.Lock()
    locked:=true
    defer func(){
        if locked {
            s.mu.Unlock()
            s.commitMu.Unlock()
        }
    }()''')
q="\tst := s.packSnap()\n\tfor i, p := range st.packs {"
assert t.count(q)==1
t=t.replace(q,'''    st:=s.packSnap()
    ep.idle.jSeq=ep.jSeq
    // Writers can pin against the captured epoch as soon as either lock
    // opens. Only this maintainer uses the roster and idle pack totals
    // below, after maintBegin returns. The captured packState is immutable.
    s.maint.Store(ep)
    locked=false
    s.mu.Unlock()
    s.commitMu.Unlock()
    for i,p:=range st.packs {''')
q="\tep.idle.jSeq = ep.jSeq\n\ts.maint.Store(ep)"
assert t.count(q)==1
t=t.replace(q,"")
b.write_text(s[:i]+t+s[j:])
