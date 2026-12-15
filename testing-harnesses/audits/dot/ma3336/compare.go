package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "os"
 "strings"
)

type pair struct {Declaration string `json:"declaration"`; Before string `json:"before,omitempty"`; After string `json:"after,omitempty"`; State string `json:"state"`}

func functions(path string) map[string]string {
 b,e:=os.ReadFile(path)
 if e!=nil{panic(e)}
 fset:=token.NewFileSet()
 f,e:=parser.ParseFile(fset,path,b,parser.SkipObjectResolution)
 if e!=nil{panic(e)}
 out:=map[string]string{}
 for _,d:=range f.Decls{
  fn,ok:=d.(*ast.FuncDecl)
  if !ok{continue}
  name:=fn.Name.Name
  if fn.Recv==nil && (name=="init" || name=="_"){continue}
  if fn.Recv!=nil{
   typ:=fn.Recv.List[0].Type
   from,to:=fset.Position(typ.Pos()).Offset,fset.Position(typ.End()).Offset
   name="("+strings.Join(strings.Fields(string(b[from:to])),"")+")."+name
  }
  from,to:=fset.Position(fn.Pos()).Offset,fset.Position(fn.End()).Offset
  sum:=sha256.Sum256(b[from:to])
  if out[name]!=""{panic("duplicate declaration "+name)}
  out[name]=hex.EncodeToString(sum[:])
 }
 return out
}

func main(){
 if len(os.Args)<4{panic("usage: compare <old> <new> declaration...")}
 a,b:=functions(os.Args[1]),functions(os.Args[2])
 rows:=[]pair{}
 for _,n:=range os.Args[3:]{
  switch {
  case a[n]==""&&b[n]=="": panic("missing declaration "+n)
  case a[n]=="":rows=append(rows,pair{n,a[n],b[n],"added"})
  case b[n]=="":rows=append(rows,pair{n,a[n],b[n],"removed"})
  case a[n]==b[n]:rows=append(rows,pair{n,a[n],b[n],"exact"})
  default:rows=append(rows,pair{n,a[n],b[n],"changed"})
  }
 }
 v,e:=json.MarshalIndent(rows,"","  ")
 if e!=nil{panic(e)}
 fmt.Println(string(v))
}
