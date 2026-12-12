from pathlib import Path
import subprocess,sys,tempfile
p,out=map(Path,sys.argv[1:])
base=p.read_text()
def extract(s,a,z):
 i=s.index(a);j=s.index(z,i);return i,j,s[i:j]
a='func (s *Store) scanLooseLive(';z='\nfunc (s *Store) summarizeTargets'
i,j,stock_loose=extract(base,a,z)
with tempfile.TemporaryDirectory() as tmp:
 stock_gc=Path(tmp)/'stock.go'
 subprocess.run([sys.executable,'ma2278/generate.py',str(p),str(stock_gc)],check=True)
 oracle=stock_gc.read_text().replace('ma2278StockDeadFiles','ma2281StockDeadFiles')
out.write_text(oracle+'\n'+stock_loose.replace('func (s *Store) scanLooseLive(','func (s *Store) ma2281StockScanLooseLive(',1))
s=p.read_text()
i,j,m=extract(s,'func (s *Store) maintDeadFiles(','\n// maintSelectPacks')
a0=m.index('walk :=') if 'walk :=' in m else m.index('walk:=')
z0=m.index('\n\terr := walk(filepath.Join',a0)
m=m[:a0]+'''walk:=func(root string,visit func(parent string,d fs.DirEntry)bool)error{
 return walkLeafEntries(root,func(parent string,d fs.DirEntry)error{
  if !visit(parent,d){return filepath.SkipAll}
  return nil
 })
}
'''+m[z0:]
helper='''// walkLeafEntries preserves the depth-first lexical walk without building
// a joined path for every leaf. Only on-disk directories are descended.
func walkLeafEntries(root string,visit func(parent string,d fs.DirEntry)error)error{
 info,err:=os.Lstat(root)
 if err!=nil{
  if os.IsNotExist(err){return nil}
  return err
 }
 if !info.IsDir(){
  err=visit(filepath.Dir(root),fs.FileInfoToDirEntry(info))
  if err==filepath.SkipAll{return nil}
  return err
 }
 var recur func(string)error
 recur=func(parent string)error{
  list,err:=os.ReadDir(parent)
  if err!=nil&&!os.IsNotExist(err){return err}
  for _,d:=range list{
   if d.IsDir(){
    if err:=recur(filepath.Join(parent,d.Name()));err!=nil{return err}
   }else if err:=visit(parent,d);err!=nil{return err}
  }
  return nil
 }
 err=recur(root)
 if err==filepath.SkipAll{return nil}
 return err
}

'''
s=s[:i]+m+'\n'+helper+s[j:]
i,j,q=extract(s,'func (s *Store) scanLooseLive(','\nfunc (s *Store) summarizeTargets')
old='''err := filepath.WalkDir(filepath.Join(s.root, "chunks"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() || !referenced[d.Name()] {'''
assert q.count(old)==1
q=q.replace(old,'''err:=walkLeafEntries(filepath.Join(s.root,"chunks"),func(_ string,d fs.DirEntry)error{
 if !referenced[d.Name()]{''')
p.write_text(s[:i]+q+s[j:])
