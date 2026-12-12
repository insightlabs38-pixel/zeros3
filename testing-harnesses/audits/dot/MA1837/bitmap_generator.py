"""Independent context coverage allocation study. No verification rules change."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("type ctxCover struct {")
z=s.index("// hits reports whether any context window",a)
v=s[a:z]
def sub(old,new):
 global v
 assert v.count(old)==1,old
 v=v.replace(old,new)
sub("ctx  []byte\n", "ctx  []byte\n seen []atomic.Uint64\n full atomic.Bool\n")
sub("const (\n\tctxCoverWindow", "var ma1836CoverMode int\nconst (\n\tctxCoverWindow")
sub("\tc.pow = 1",""" if ma1836CoverMode>0{
  c.seen=make([]atomic.Uint64,(len(c.hit)+63)/64)
 }
 c.pow = 1""")
sub("if c == nil || len(data) == 0 {","if c == nil || len(data) == 0 || ma1836CoverMode>1 && c.full.Load() {")
sub('''if bytes.Equal(c.ctx[p:int(p)+w], data[i-w+1:i+1]) {
				found = append(found, p)
			}''','''if ma1836CoverMode==0{
    if bytes.Equal(c.ctx[p:int(p)+w],data[i-w+1:i+1]){found=append(found,p)}
    continue
   }
   mark:=uint64(1)<<uint(p&63)
   word:=&c.seen[p>>6]
   if word.Load()&mark==0 && bytes.Equal(c.ctx[p:int(p)+w],data[i-w+1:i+1]) && word.Or(mark)&mark==0{
    found=append(found,p)
   }''')
end=v.rindex("\n}")
v=v[:end]+'''
 if ma1836CoverMode>1 && c.left==0{
  c.full.Store(true)
 }'''+v[end:]
p.write_text(s[:a]+v+s[z:])
