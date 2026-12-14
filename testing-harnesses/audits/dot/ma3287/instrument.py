from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
for name,kind in (
    ("func (s *Store) snapshotUploads()", "stock-capture"),
    ("func (s *Store) ma3278Capture()", "detached-capture"),
    ("func (s *Store) commitPartRecord(", "writer"),
):
    i=s.index(name); j=s.index("\nfunc ",i+1)
    r=s[i:j]
    old="\ts.mu.Lock()\n\tdefer s.mu.Unlock()"
    assert r.count(old)==1,name
    r=r.replace(old,'''\tbegan := time.Now()
    s.mu.Lock()
    acquired:=time.Now()
    defer func(){
        held:=time.Since(acquired)
        s.mu.Unlock()
        if ma3287Socket!=nil{ma3287Socket(s,KIND,acquired.Sub(began),held)}
    }()'''.replace('KIND',repr(kind).replace("'",'"')))
    s=s[:i]+r+s[j:]
s+='\nvar ma3287Socket func(*Store,string,time.Duration,time.Duration)\n'
b.write_text(s)
