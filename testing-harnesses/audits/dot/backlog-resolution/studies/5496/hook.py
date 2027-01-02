from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='''type archiveDerivedNodes struct {
'''
assert s.count(needle)==1
s=s.replace(needle,needle+'\tresolve func([32]byte)([]byte,error) // test-only selective resolver\n',1)
needle='''\tif !ok {
\t\treturn nil, false, nil
\t}
\tb := make([]byte, sp.n)
'''
start=s.index('func (d *archiveDerivedNodes) read(');end=s.index('\n}',start)+2
assert s[start:end].count(needle)==1
s=s[:start]+s[start:end].replace(needle,'''\tif !ok {
\t\treturn nil, false, nil
\t}
 if sp.off<0{
  if d.resolve==nil{return nil,true,archErr("missing test selective resolver")}
  b,e:=d.resolve(sum)
  if e!=nil{return nil,true,e}
  if len(b)!=int(sp.n)||sha256.Sum256(b)!=sum{return nil,true,archErr("selective derived node digest")}
  return b,true,nil
 }
\tb := make([]byte, sp.n)
''')+s[end:]
p.write_text(s)
