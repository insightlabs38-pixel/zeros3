from pathlib import Path
import sys,difflib,subprocess
p=Path(__file__).parent
old=Path(sys.argv[1]).read_text()
start=old.index('func (s *Store) FileTreeProject(')
end=old.index('// ftProjectRows',start)
existing=old[start:end]
needle='\tw, err := s.fileTreeNew()'
a=existing.index(needle)
publish=existing[a:].replace('s.ownDerived("tree", id, "tree", w.id)','s.ownDerived("tree", rd.root.Tree, "tree", w.id)')
existing=existing[:a]+'\treturn s.ftProjectPublish(rd,keep)\n}\n\n'
extra='''// FileTreeProjection selects one exact path; Recursive selects all descendant
// entries as well. Symbolic links are selected as links, never followed.
type FileTreeProjection struct { Path string; Recursive bool }

// FileTreeProjectSelections extends FileTreeProject with explicit recursive
// directory selections. Overlapping scopes are combined, but every explicitly
// named path must exist in the committed source.
func (s *Store) FileTreeProjectSelections(id string,gen uint64,selections []FileTreeProjection)(*FileTreeRoot,error){
 rd,err:=s.FileTreeOpenReader(id,gen);if err!=nil{return nil,err}
 defer rd.Close()
 defer s.beginOp()()
 if rd.root.woven{return nil,fmt.Errorf("tree project: woven source requires a separate projection")}
 normalized:=map[string]bool{}
 for _,q:=range selections{
  names,err:=ftSplit("project",q.Path);if err!=nil{return nil,err}
  rel:=strings.Join(names,"/")
  normalized[rel]=normalized[rel]||q.Recursive
 }
 rels:=slices.Sorted(maps.Keys(normalized))
 // Validate even explicit paths covered by another recursive selection.
 for _,rel:=range rels{
  if _,_,err:=rd.st.lookup("project","/"+rel);err!=nil{return nil,err}
 }
 keep:=map[string]bool{"":true}
 walked:=map[string]bool{}
 for _,rel:=range rels{
  covered:=false
  if rel!="" {
   for par:=path.Dir(rel);;par=path.Dir(par){
    if par=="."{par=""}
    if walked[par]{covered=true;break}
    if par==""{break}
   }
  }
  if covered{continue}
  keep[rel]=true
  for par:=path.Dir(rel);par!="."&&par!="";par=path.Dir(par){keep[par]=true}
  if normalized[rel]{
   if err:=rd.st.walk("/"+rel,func(x FileTreeInfo)error{
    child:=path.Join(rel,x.Path);if child=="."{child=""}
    keep[child]=true
    return nil
   });err!=nil{return nil,err}
   walked[rel]=true
  }
 }
 return s.ftProjectPublish(rd,keep)
}

func (s *Store) ftProjectPublish(rd *FileTreeReader,keep map[string]bool)(*FileTreeRoot,error){
'''+publish
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+existing+extra).encode()).decode().split('package main\n\n',1)[1]
new=old[:start]+part+'\n'+old[end:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
