from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old=Path('owner243/zeros3.go').read_text()
a=old.index('func (c *DeriveRecipe) id() string {');b=old.index('\nfunc (st *DeriveStep) selects',a)
o=old[a:b].replace('func (c *DeriveRecipe) id()', 'func (c *DeriveRecipe) stockID5064()',1)
a=s.index('type DeriveInput struct');b=s.index('// DeriveRequest',a)
types=s[a:b]
a=s.index('type DeriveProjection struct');b=s.index('func deriveProjectionAttr',a)
p=s[a:b]
a=s.index('func (c *DeriveRecipe) id() string {');b=s.index('\nfunc (st *DeriveStep) selects',a)
n=s[a:b]
stub='package main\nimport ("encoding/json";"crypto/sha256";"fmt";"strings")\nconst deriveFormat="zeros3-derive";const deriveVersion=1\nvar deriveOps=map[string]int{"copy":1,"unpack":1,"parquet-project":1}\n'
Path(sys.argv[2]).write_text(stub+types+p+o+n+'''
func main(){
 for _,op:=range []string{"copy","unpack"}{for _,patterns:=range [][]string{nil,{},{"*.parquet"}}{
  for _,strip:=range []int{0,1}{a:=DeriveRecipe{Version:1,Inputs:[]DeriveInput{{Name:"Input",Bucket:"source"}},Steps:[]DeriveStep{{Input:"Input",Op:op,Include:patterns,To:"out",Strip:strip}}};if a.id()!=a.stockID5064(){panic("legacy mismatch")}}}}
 a:=DeriveRecipe{Version:2,Inputs:[]DeriveInput{{Name:"Input",Bucket:"source"}},Steps:[]DeriveStep{{Input:"Input",Op:"parquet-project",Projection:&DeriveProjection{Columns:[]string{"a"},Groups:nil}}}}
 b:=a;b.Steps=append([]DeriveStep(nil),a.Steps...);b.Steps[0].Projection=&DeriveProjection{Columns:[]string{"a"},Groups:[]int{}}
 if a.id()==b.id(){panic("nil/empty projection alias")};fmt.Println("12 exact V1 legacy IDs; distinct nil/empty V2 group selections")
}
''')
