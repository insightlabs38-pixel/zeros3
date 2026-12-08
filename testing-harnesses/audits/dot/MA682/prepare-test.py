from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace("MA677","MA682")
s=s.replace('"os"','"os"\n"io"\n"path/filepath"\n"sync/atomic"')
a='''\tpoolRead676 = os.Getenv("MA682_MODE") == "pooled"
\tpoolPlan670 = poolRead676
\tdefer func() { poolRead676 = false; poolPlan670 = false }()
'''
assert s.count(a)==1
s=s.replace(a,'''  read,counts,closePack:=newTestPlanPack682(t,seed.pc.dir)
  defer closePack()
  if os.Getenv("MA682_MODE")=="packed" {testPlanEntry682=read}
  defer func(){testPlanEntry682=nil}()
''')
s=s.replace('const rounds = 8','counts.Store(0)\n const rounds = 8')
s=s.replace('alloc=%d objects=%d ns=%d exact=true','alloc=%d objects=%d ns=%d packed_reads=%d exact=true')
s=s.replace('alloc, nalloc, ns)', 'alloc, nalloc, ns,counts.Load())')
s+=r'''
func newTestPlanPack682(t *testing.T,src string)(func(string)([]byte,error),*atomic.Int64,func()){
 t.Helper()
 root:=t.TempDir()
 ents,e:=os.ReadDir(src);mustOK(t,e)
 type location struct{part int;off int64;n int}
 var fds []*os.File
 var chunk bytes.Buffer
 spans:=map[string]location{}
 push:=func(){
    if chunk.Len()==0{return}
    path:=filepath.Join(root,"temp-"+strconv.Itoa(len(fds)))
    mustOK(t,os.WriteFile(path,chunk.Bytes(),0600))
    f,e:=os.Open(path);mustOK(t,e)
    fds=append(fds,f)
    if len(fds)>16{t.Fatal("owned handle bound exceeded")}
    chunk.Reset()
 }
 for _,ent:=range ents{
    n:=ent.Name()
    if ent.IsDir()||len(n)!=65{continue}
    v,e:=os.ReadFile(filepath.Join(src,n));mustOK(t,e)
    if len(v)>rgPlanCacheEntry{t.Fatal("overlong fixture")}
    if chunk.Len()>0&&chunk.Len()+len(v)>128<<10{push()}
    spans[n]=location{len(fds),int64(chunk.Len()),len(v)}
    chunk.Write(v)
 }
 push()
 var hits atomic.Int64
 f:=func(path string)([]byte,error){
    l,ok:=spans[filepath.Base(path)]
    if !ok{return nil,os.ErrNotExist}
    b:=make([]byte,l.n); n,e:=fds[l.part].ReadAt(b,l.off)
    if e!=nil{return nil,e}
    if n!=l.n{return nil,io.ErrUnexpectedEOF}
    hits.Add(1)
    return b,nil
 }
 return f,&hits,func(){for _,f:=range fds{mustOK(t,f.Close())}}
}
'''
Path(argv[2]).write_text(s)
