from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) maintDeadFiles(');z=s.index('\n// maintSelectPacks',a);q=s[a:z]
q=q.replace('func (s *Store) maintDeadFiles(','func (s *Store) ma2273CandidateDeadFiles(',1)
start=q.index('walk := func(dir string, visit func(path string, d fs.DirEntry) bool) error {')
end=q.index('\n\terr := walk(filepath.Join',start)
q=q[:start]+'''walk:=func(root string,visit func(parent string,d fs.DirEntry)bool)error{
 info,err:=os.Lstat(root)
 if err!=nil{
  if os.IsNotExist(err){return nil}
  return err
 }
 if !info.IsDir(){
  visit(filepath.Dir(root),fs.FileInfoToDirEntry(info))
  return nil
 }
 var recur func(string)error
 recur=func(parent string)error{
  entries,err:=os.ReadDir(parent)
  if err!=nil&&!os.IsNotExist(err){return err}
  for _,d:=range entries{
   if d.IsDir(){
    if err:=recur(filepath.Join(parent,d.Name()));err!=nil{return err}
   }else if !visit(parent,d){
    return filepath.SkipAll
   }
  }
  return nil
 }
 err=recur(root)
 if err==filepath.SkipAll{return nil}
 return err
}
'''+q[end:]
q=q.replace('func(path string, d fs.DirEntry) bool {','func(parent string, d fs.DirEntry) bool {')
aold='doomedFile{sum, path, fi.Size(), fileChunk, [32]byte{}}'
bold='doomedFile{uuidPinKey(uuid), path, fi.Size(), fileManifest, [32]byte{}}'
assert q.count(aold)==q.count(bold)==1
q=q.replace(aold,'doomedFile{sum, filepath.Join(parent,d.Name()), fi.Size(), fileChunk, [32]byte{}}')
q=q.replace(bold,'doomedFile{uuidPinKey(uuid), filepath.Join(parent,d.Name()), fi.Size(), fileManifest, [32]byte{}}')
p.write_text(s[:z]+'\n'+q+s[z:])
