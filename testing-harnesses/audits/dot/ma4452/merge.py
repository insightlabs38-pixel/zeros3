from pathlib import Path
import sys
p,qn,fn=map(Path,sys.argv[1:]);s=p.read_text();append=qn.read_text();resident=fn.read_text()
def span(s,n):
    i=s.index(n);return i,s.index('\n}',i)+3
i,j=span(s,'func (s *Store) placeRedo(')
x,z=span(append,'func (s *Store) placeRedo(')
a=s.index('\n\tfor sum := range sums',i,j);b=s.index('\n\treturn redo, true',a,j)
aa=append.index('\n\tquietAppend :=',x,z);bb=append.index('\n\treturn redo, true',aa,z)
s=s[:a]+append[aa:bb]+s[b:]
i,j=span(s,'func (s *Store) classifyPackLead(')
x,z=span(resident,'func (s *Store) classifyPackLead(')
u,v=span(resident,'func (st *packState) placementFlagsRAM(')
s=s[:i]+resident[x:z]+'\n\n'+resident[u:v]+s[j:]
p.write_text(s)
