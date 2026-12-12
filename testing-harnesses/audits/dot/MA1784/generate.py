from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) smallPackPays('); b=s.index('// ensureStoreFormat ',a)
r=s[a:b]
old='return float64(loose-physical) > opt.MigrationWeight*float64(wire)'
assert r.count(old)==1
r=r.replace(old,'''value:=opt.MigrationWeight*float64(wire)
 if float64(loose-physical)>value{return true}
 if !ma1784Credit||len(entries)>256{return false}
 for _,c:=range entries{
  path:=s.chunkPath(c.sum)
  loose+=ma1784SingletonLeaf(filepath.Dir(path),filepath.Base(path))
  if float64(loose-physical)>value{return true}
 }
 return false''')
r+='''var ma1784Credit bool

// Scope: opt-in already-locked archive compaction experiment. Credit one
// existing leaf only if the sole directory entry is the candidate's own file.
// A shared, absent, unreadable or unusual leaf gives no credit; no ancestor
// credit, no new cleanup, and a decision never changes liveness.
func ma1784SingletonLeaf(path,name string) int64 {
 f,e:=os.Open(path)
 if e!=nil{return 0}
 defer f.Close()
 st,e:=f.Stat()
 if e!=nil||!st.IsDir(){return 0}
 list,e:=f.Readdirnames(2)
 if e!=nil&&!errors.Is(e,io.EOF)||len(list)!=1||list[0]!=name{return 0}
 list,e=f.Readdirnames(1)
 if len(list)!=0||!errors.Is(e,io.EOF){return 0}
 if attr,ok:=st.Sys().(*syscall.Stat_t);ok&&attr.Blocks>0{return attr.Blocks*512}
 return 0
}

'''
p.write_text(s[:a]+r+s[b:])
