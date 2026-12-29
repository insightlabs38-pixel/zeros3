package main
// Single-file pure algorithm extraction for isolated test preflight only.
// Native complete source qualification is still required.
import("bytes";"fmt";"go/ast";"go/format";"go/parser";"go/token";"os";"path";"strconv";"strings")
func receiverName(e ast.Expr)string{switch x:=e.(type){case *ast.Ident:return x.Name;case *ast.StarExpr:return receiverName(x.X);case *ast.IndexExpr:return receiverName(x.X);case *ast.IndexListExpr:return receiverName(x.X)};return ""}
func main(){
 if len(os.Args)<4{panic("source output roots...")};fs:=token.NewFileSet();f,e:=parser.ParseFile(fs,os.Args[1],nil,parser.ParseComments);if e!=nil{panic(e)}
 byName:=map[string]ast.Decl{};byObj:=map[*ast.Object]ast.Decl{};members:=map[string][]ast.Decl{};types:=map[ast.Decl][]string{};var initializers []ast.Decl
 add:=func(id *ast.Ident,d ast.Decl){byName[id.Name]=d;if id.Obj!=nil{byObj[id.Obj]=d}}
 for _,d:=range f.Decls{switch x:=d.(type){case *ast.FuncDecl:if x.Recv==nil{if x.Name.Name=="init"{initializers=append(initializers,d)}else{add(x.Name,d)}}else{if len(x.Recv.List)!=0{r:=receiverName(x.Recv.List[0].Type);members[r]=append(members[r],d)}}
 case *ast.GenDecl:if x.Tok==token.IMPORT{continue};for _,spec:=range x.Specs{switch v:=spec.(type){case *ast.TypeSpec:add(v.Name,d);types[d]=append(types[d],v.Name.Name);case *ast.ValueSpec:for _,id:=range v.Names{add(id,d)}}}}}
 imports:=map[string]*ast.ImportSpec{};for _,x:=range f.Imports{p,e:=strconv.Unquote(x.Path.Value);if e!=nil{panic(e)};n:=path.Base(p);if x.Name!=nil{n=x.Name.Name};imports[n]=x}
 wanted:=map[ast.Decl]bool{};imp:=map[string]bool{};queue:=[]ast.Decl{}
 push:=func(d ast.Decl){if d!=nil&&!wanted[d]{wanted[d]=true;queue=append(queue,d)}}
 for _,n:=range os.Args[3:]{for _,r:=range strings.Split(n,","){d:=byName[r];if d==nil{panic("missing root "+r)};push(d)}}
 for {
 for len(queue)>0{d:=queue[0];queue=queue[1:]
  for _,name:=range types[d]{for _,m:=range members[name]{push(m)}}
  ast.Inspect(d,func(n ast.Node)bool{
   switch x:=n.(type){case *ast.Ident:if x.Obj!=nil{push(byObj[x.Obj])}
   case *ast.SelectorExpr:if id,ok:=x.X.(*ast.Ident);ok&&id.Obj==nil&&imports[id.Name]!=nil{imp[id.Name]=true}}
   return true
  })
 }
 for _,d:=range initializers{if wanted[d]{continue};touch:=false;ast.Inspect(d,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok&&id.Obj!=nil&&wanted[byObj[id.Obj]]{touch=true};return !touch});if touch{push(d)}}
 if len(queue)==0{break}
 }
 var out bytes.Buffer;out.WriteString("package main\n")
 if len(imp)>0{out.WriteString("import (\n");for _,x:=range f.Imports{p,_:=strconv.Unquote(x.Path.Value);n:=path.Base(p);if x.Name!=nil{n=x.Name.Name};if imp[n]{if x.Name!=nil{fmt.Fprintf(&out,"%s ",x.Name.Name)};fmt.Fprintln(&out,x.Path.Value)}};out.WriteString(")\n")}
 for _,d:=range f.Decls{if wanted[d]{if e:=format.Node(&out,fs,d);e!=nil{panic(e)};out.WriteString("\n\n")}}
 b,e:=format.Source(out.Bytes());if e!=nil{panic(e)};if e=os.WriteFile(os.Args[2],b,0600);e!=nil{panic(e)}
 fmt.Printf("selected %d declarations, %d imports, %d bytes\n",len(wanted),len(imp),len(b))
}
