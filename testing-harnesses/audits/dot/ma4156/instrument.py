from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
def within(start,stop,old,new):
    global s
    i=s.index(start)
    j=s.index(stop,i+len(start))
    p=s[i:j]
    assert p.count(old)==1
    s=s[:i]+p.replace(old,new)+s[j:]
within("func (f *packFile) ReadAt(", "// refetch handles remote",
       "return f.File.ReadAt(p, off)", """n,err:=f.File.ReadAt(p,off)
       if x:=ma4156IO.Load();x!=nil{x.packCalls.Add(1); x.packBytes.Add(int64(n))}
       return n,err""")
within("func (f *packFile) Read(", "func (f *packFile) directRead(",
       "return f.File.Read(p)", """n,err:=f.File.Read(p)
       if x:=ma4156IO.Load();x!=nil{x.packCalls.Add(1); x.packBytes.Add(int64(n))}
       return n,err""")
within("func (s *Store) casReadH(", "// casReadSpan returns",
       "looseData = data", """looseData = data
       if x:=ma4156IO.Load();x!=nil{x.looseCalls.Add(1); x.looseBytes.Add(int64(len(data)))}""")
b.write_text(s)
