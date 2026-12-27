from pathlib import Path
import hashlib,subprocess,tempfile
d=Path(__file__).parent;p=d.parent/'2105/final/zeros3.go';s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='0d20bf6811cfb332af14e6687a5d79262a36d59e09bb5bd2b71c72540ce21a6c'
a=s.index('func (s *Store) expCheckPart(');b=s.index('// expElements adds',a);f=s[a:b]
old='err = s.expElements(&d.part, p.Tree, p.Generation)'
assert f.count(old)==1
t=s[:a]+f.replace(old,'err = s.expElementsRecorded(&d.part, p, p.Tree, p.Generation)')+s[b:]
at=t.index('func (x *ExperimentRecord) role(')
code=r'''// expElementsRecorded verifies exactly the semantic coverage recorded
// in a historical capsule. Every file has already been independently
// hashed by expDerive. A newly supported codec must not retroactively
// add meanings to a record that promised only encoded identity.
func (s *Store) expElementsRecorded(got,want *ExperimentPart,tree string,gen uint64) error {
 all:=len(got.Arrays)==len(want.Arrays)
 for i:=range want.Arrays {
  if i>=len(got.Arrays)||want.Arrays[i].Elements==""||want.Arrays[i].Path!=got.Arrays[i].Path||want.Arrays[i].Format!=got.Arrays[i].Format{all=false;break}
 }
 if all{return s.expElements(got,tree,gen)}
 byName:=make(map[[2]string]int,len(got.Arrays))
 for i,a:=range got.Arrays{byName[[2]string{a.Path,a.Format}]=i}
 for _,claim:=range want.Arrays {
  if claim.Elements==""{continue}
  if claim.Format!="zarr3"{return fmt.Errorf("array %s: recorded element format is not understood",claim.Path)}
  i,ok:=byName[[2]string{claim.Path,claim.Format}]
  if !ok{return fmt.Errorf("array %s: recorded array is absent",claim.Path)}
  at:=arrayClean(claim.Path)
  c,err:=s.arrayCheck(tree,gen,at,true,false)
  if err!=nil{return err}
  found:=false
  for _,it:=range c.Arrays {
   if it.Path!=at{continue}
   if len(it.Problems)>0{return fmt.Errorf("array %s: %s",it.Path,it.Problems[0])}
   if it.Digest==""{return fmt.Errorf("array %s: recorded element digest cannot be derived",claim.Path)}
   got.Arrays[i].Elements=it.Digest;found=true;break
  }
  if !found{return fmt.Errorf("array %s: recorded element digest cannot be derived",claim.Path)}
 }
 got.Logical=expLogical(got)
 return nil
}

'''
t=t[:at]+code+t[at:]
stock='package main\nimport("strings")\n'+f.replace('func (s *Store) expCheckPart(', 'func (s *Store) stockExpCheckPart2123(',1)
(d/'stock_oracle_test.go').write_text(stock)
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(t);subprocess.run(['gofmt','-w',str(q),str(d/'stock_oracle_test.go')],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go',str(p),'--label','b/zeros3.go',str(q)],capture_output=True);assert a.returncode==1;(d/'native.patch').write_bytes(a.stdout)
