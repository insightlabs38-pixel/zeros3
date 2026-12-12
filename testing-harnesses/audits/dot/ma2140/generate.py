from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agOpenGroup(');b=s.index('// apply makes',a)
q=s[a:b]
old='b, err := io.ReadAll(io.NewSectionReader(f, 0, g.size))'
assert q.count(old)==1
q=q.replace(old,'''var b []byte
 if ma2140Mode.Load()&1!=0 && g.size<=agTargetBytes {
     b=make([]byte,g.size)
     var n int
     n,err=f.ReadAt(b,0)
     b=b[:n]
     if err==io.EOF {err=nil}
 } else {
     b,err=io.ReadAll(io.NewSectionReader(f,0,g.size))
 }''')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) agReloadLocked');b=s.index('// agRefresh brings',a)
q=s[a:b]
old='fr := g.ents\n\t\tg.ents = nil'
assert q.count(old)==1
q=q.replace(old,'''fr := g.ents
        if ma2140Mode.Load()&2!=0 && !g.sealed {
            g.ents = fr[:0]
        } else {
            g.ents = nil
        }''')
p.write_text(s[:a]+q+s[b:]+'\nvar ma2140Mode atomic.Int32\n')
