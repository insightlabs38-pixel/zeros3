from pathlib import Path
import hashlib,subprocess,tempfile
d=Path(__file__).parent;p=d.parent/'2110/final/zeros3.go';s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='b8fc61ea673101b9a629ba5ca8c51bc633dcb40e2dee1776c527bd2ddf922231';t=s
def r(a,b):
 global t
 assert t.count(a)==1,(a[:100],t.count(a));t=t.replace(a,b,1)
r('type ArrayCheckItem struct {\n\tPath','type ArrayCheckItem struct {\n\tformat string // internal metadata format for exact capsule semantics\n\tPath')
r('it := ArrayCheckItem{Path: a.path, Opaque: a.opaque}','it := ArrayCheckItem{Path: a.path, Opaque: a.opaque, format:"zarr3"}\n        if a.legacy{it.format="zarr2"}')
r('if a := &p.Arrays[i]; a.Path == at && a.Format == "zarr3" {','if a := &p.Arrays[i]; a.Path == at && a.Format == it.format {')
r('// expElements adds the digests of elements that the arrays of section 16zz3 decode: Zarr v3 in its understood subset.','// expElements adds the digests of elements that section 16zz3 decodes: Zarr v2 and v3 in their understood subsets.')
a=t.index('func (s *Store) expCheckPart(');b=t.index('// expElements adds',a);f=t[a:b];old='err = s.expElements(&d.part, p.Tree, p.Generation)';assert f.count(old)==1
t=t[:a]+f.replace(old,'err = s.expElementsRecorded(&d.part, p, p.Tree, p.Generation)')+t[b:]
# Scoped generic historical coverage helper, intentionally sharing the
# compatibility concept with2123 but amending exact legacy v2 source only.
at=t.index('func (x *ExperimentRecord) role(')
code=r'''// expElementsRecorded verifies exactly the semantic coverage recorded
// in a historical capsule. Every file has already been independently
// hashed by expDerive. A newly supported codec or metadata format must
// not retroactively add meanings to an encoded-only record.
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
  i,ok:=byName[[2]string{claim.Path,claim.Format}]
  if !ok{return fmt.Errorf("array %s: recorded array is absent",claim.Path)}
  at:=arrayClean(claim.Path)
  c,err:=s.arrayCheck(tree,gen,at,true,false)
  if err!=nil{return err}
  found:=false
  for _,it:=range c.Arrays {
   if it.Path!=at||it.format!=claim.Format{continue}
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
stock='package main\nimport("strings")\n'+f.replace('func (s *Store) expCheckPart(', 'func (s *Store) stockExpCheckPart2126(',1)
(d/'stock_oracle_test.go').write_text(stock)
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(t);subprocess.run(['gofmt','-w',str(q),str(d/'stock_oracle_test.go')],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go',str(p),'--label','b/zeros3.go',str(q)],capture_output=True);assert a.returncode==1;(d/'native.patch').write_bytes(a.stdout)
