package main
import("crypto/sha256";"fmt";"io";"os";"path/filepath";"sync";"testing";"time")
type backlogSquashCount3516 struct{r io.ReaderAt;bytes int64}
func(c *backlogSquashCount3516)ReadAt(p []byte,off int64)(int,error){n,e:=c.r.ReadAt(p,off);c.bytes+=int64(n);return n,e}
func TestBacklogNativeSquashFragmentCache3516(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for _,name:=range []string{"orig-gzip4k","orig-gzip128k","orig-zstd128k"}{
  r,e:=s.VolumeImportFile(filepath.Join(base,"zs-squashfs3511",name+"-a.sqfs"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);a,e:=s.VolumeOpenReader(r.Volume,r.Gen);must(e);defer a.Close();c0:=&backlogSquashCount3516{r:a};raw,e:=OpenSquashFS(c0,a.Size(),0,0);must(e)
  v,e:=s.VolumeOpenSquashFS(r.Volume,r.Gen,0,0);must(e);defer v.Close();c1:=&backlogSquashCount3516{r:v.owner};v.r=c1
  var names []string;var expected [][32]byte;var total int64
  for i:=0;i<1200;i++{p:=fmt.Sprintf("/many/entry-%04d.txt",i);n,e:=raw.Lookup(p);must(e);if n.frag==0xffffffff{continue};names=append(names,p);b,e:=os.ReadFile(filepath.Join(base,"zs-erofs3448/source",p[1:]));must(e);expected=append(expected,sha256.Sum256(b));total+=int64(len(b));if _,e:=v.Lookup(p);e!=nil{t.Fatal(e)}}
  if len(names)<500{t.Fatal("actual fragment coverage",len(names))}
  read:=func(v *SquashFSView){for i,p:=range names{f,e:=v.OpenFile(p);must(e);b:=make([]byte,f.node.Size);_,e=f.ReadAt(b,0);must(e);if sha256.Sum256(b)!=expected[i]{t.Fatal("actual fragment file",p)}}}
  c0.bytes,c1.bytes=0,0;beg:=time.Now();read(raw);stockDur:=time.Since(beg);beg=time.Now();read(v);cachedDur:=time.Since(beg)
  if c1.bytes>=c0.bytes||v.fragmentBytes>1<<20||v.fragmentBytes==0||len(v.fragmentCache)==0{t.Fatal("fragment I/O and budget",c0.bytes,c1.bytes,v.fragmentBytes)}
  t.Logf("actual %s fragment paths=%d logical=%d raw read=%d cached=%d cache=%d wall=%s/%s",name,len(names),total,c0.bytes,c1.bytes,v.fragmentBytes,stockDur,cachedDur)
  // Use the ordinary owner's ReaderAt concurrently (counter above is test-local).
  v.r=v.owner;var wg sync.WaitGroup;errs:=make(chan error,8)
  for j:=0;j<8;j++{wg.Add(1);go func(j int){defer wg.Done();for i:=j;i<len(names);i+=8{f,e:=v.OpenFile(names[i]);if e!=nil{errs<-e;return};b:=make([]byte,f.node.Size);_,e=f.ReadAt(b,0);if e!=nil||sha256.Sum256(b)!=expected[i]{errs<-fmt.Errorf("concurrent fragment %d: %v",i,e);return}}}(j)};wg.Wait();close(errs);for e:=range errs{must(e)}
 }
}
