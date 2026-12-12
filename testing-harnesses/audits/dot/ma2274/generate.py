from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2273/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) ma2273CandidateDeadFiles(');z=s.index('\n// maintSelectPacks',a);q=s[a:z]
q=q.replace('ma2273CandidateDeadFiles','ma2274CandidateDeadFiles',1)
q=q.replace('walk:=func(root string,visit func(parent string,d fs.DirEntry)bool)error{','walk:=func(root string,potential func(d fs.DirEntry)bool,visit func(parent string,d fs.DirEntry)bool)error{')
old='''  entries,err:=os.ReadDir(parent)
  if err!=nil&&!os.IsNotExist(err){return err}
  for _,d:=range entries{'''
assert q.count(old)==1
q=q.replace(old,'''  f,err:=os.Open(parent)
  if err!=nil{
   if os.IsNotExist(err){return nil}
   return err
  }
  entries,err:=f.ReadDir(-1)
  f.Close()
  if err!=nil&&!os.IsNotExist(err){return err}
  // Discard only entries that cannot affect the ordered eligible prefix.
  // Directories retain their position among the other candidate names.
  keep:=entries[:0]
  for _,d:=range entries{
   if d.IsDir()||potential(d){keep=append(keep,d)}
  }
  slices.SortFunc(keep,func(a,b fs.DirEntry)int{return strings.Compare(a.Name(),b.Name())})
  for _,d:=range keep{''')
needle='walk(filepath.Join(s.root, "chunks"), func(parent string, d fs.DirEntry) bool {'
assert q.count(needle)==1
q=q.replace(needle,'''walk(filepath.Join(s.root, "chunks"),func(d fs.DirEntry)bool{
  sum,ok:=hexDigest(d.Name());return ok&&!live.has(sum)
 }, func(parent string, d fs.DirEntry) bool {''')
needle='walk(filepath.Join(s.root, "manifests"), func(parent string, d fs.DirEntry) bool {'
assert q.count(needle)==1
q=q.replace(needle,'''walk(filepath.Join(s.root, "manifests"),func(d fs.DirEntry)bool{
  uuid,ok:=strings.CutSuffix(d.Name(),".json");return ok&&!rr.refManifest(uuid)
 }, func(parent string, d fs.DirEntry) bool {''')
# Remove the previous alternative, so the native candidate has one independent walker.
p.write_text(s[:a]+q+s[z:])
