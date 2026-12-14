from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
names=("agAppendHooksEach","ma2955AppendPull")
for name in names:
    i=s.index("func (s *Store) "+name+"(")
    j=s.index("\n}\n",i)+3
    w=s[i:j]
    p="\t\tvar buf []byte\n\t\tvar ents []agEnt"
    assert w.count(p)==1
    w=w.replace(p,"""		buf, ents := keepBuf[:0], keepEnts[:0]
		keepBuf,keepEnts = nil,nil""",1)
    p="\tx := &s.auth.ag"
    assert w.count(p)==1
    w=w.replace(p,p+"""
	var keepBuf []byte
	var keepEnts []agEnt
	reuse:=ma2961Reuse.Load()""",1)
    p="\t\tx.appending = false\n\t\tx.mu.Unlock()"
    assert w.count(p)==1
    w=w.replace(p,p+"""
		if reuse {
			if int64(cap(buf)) <= agTargetBytes + agTargetBytes/2 { keepBuf=buf }
			if cap(ents) <= 1<<15 { keepEnts=ents }
		}
""",1)
    s=s[:i]+w+s[j:]
i=s.index("func (s *Store) agAppendHooksEach(")
s=s[:i]+"var ma2961Reuse atomic.Bool\n\n"+s[i:]
Path(sys.argv[2]).write_text(s)
