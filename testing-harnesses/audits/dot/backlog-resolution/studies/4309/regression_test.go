package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeDICOMLarge4309(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{File,SHA,PhysicalStatus,Syntax string;Bytes int64;TopLevelCount,MetaCount int;Pixel *struct{Offset,End int64;Declared uint32;RawSHA string;Fragments []struct{Item,Offset,Size int64;SHA string};Frames []struct{Frame,FragmentStart,FragmentCount int;Bytes int64;SHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4308/out/result.json");must(e);var files []fixture;must(json.Unmarshal(b,&files))
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);data:=map[string][]byte{}
 for _,f:=range files{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4308_INPUT"),f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SHA{t.Fatal("source")};data[f.File]=b;op:=FileTreeOp{Op:"put",Path:"/"+f.File,Data:b};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close());lim:=DICOMPhysicalLimits{SourceBytes:32<<20,ReadBytes:64<<10,MetadataBytes:1<<20,Elements:100000,Fragments:10000,Depth:64}
 elements,frags,frames:=0,0,0;var total,frameBytes int64
 for _,f:=range files{
  if f.PhysicalStatus!="verified physical"{t.Fatal("expected actual physical source")}
  raw:=data[f.File];v,e:=s.FileTreeOpenDICOMPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),sha256.Sum256(raw),int64(len(raw)),lim);must(e);l,e:=v.Layout();must(e)
  if l.Syntax!=f.Syntax||len(l.Meta)!=f.MetaCount||len(l.Elements)!=f.TopLevelCount||l.Opaque||l.Pixel==nil||f.Pixel==nil{t.Fatal("physical metadata",f.File)}
  p:=f.Pixel;if l.Pixel.Value!=p.Offset||l.Pixel.End!=p.End||l.Pixel.Declared!=p.Declared||len(l.Fragments)!=len(p.Fragments)||len(l.Frames)!=len(p.Frames){t.Fatal("pixel geometry",f.File)}
  proof:=func(at,n int64,want string,read func(int64,int64)([]byte,error)){h:=sha256.New();for off:=int64(0);off<n;{k:=min(lim.ReadBytes,n-off);b,e:=read(at+off,k);must(e);h.Write(b);off+=k};if fmt.Sprintf("%x",h.Sum(nil))!=want{t.Fatal("range hash",f.File)}}
  end:=p.End;if p.Declared==0xffffffff{end-=8}
  proof(p.Offset,end-p.Offset,p.RawSHA,func(a,b int64)([]byte,error){return v.ReadRange(ctx,a,b)})
  if end-p.Offset>lim.ReadBytes{if _,e:=v.ReadRange(ctx,p.Offset,end-p.Offset);e==nil{t.Fatal("read cap")}}
  for i,g:=range p.Fragments{q:=l.Fragments[i];if q.Item!=g.Item||q.Offset!=g.Offset||q.Size!=g.Size{t.Fatal("fragment geometry")};proof(g.Offset,g.Size,g.SHA,func(a,b int64)([]byte,error){return v.ReadRange(ctx,a,b)});frags++}
  for i,g:=range p.Frames{
   q:=l.Frames[i];if q.FirstFragment!=g.FragmentStart||q.FragmentCount!=g.FragmentCount||q.Bytes!=g.Bytes{t.Fatal("frame geometry")}
   proof(0,g.Bytes,g.SHA,func(a,b int64)([]byte,error){return v.ReadFrame(ctx,i,a,b)})
   // Explicit selected span crossing the first fragment boundary when present.
   if g.FragmentCount>1{f0:=l.Fragments[g.FragmentStart];f1:=l.Fragments[g.FragmentStart+1];a:=min(int64(16),f0.Size);b:=min(int64(16),f1.Size);z,e:=v.ReadFrame(ctx,i,f0.Size-a,a+b);must(e);want:=append(append([]byte{},raw[f0.Offset+f0.Size-a:f0.Offset+f0.Size]...),raw[f1.Offset:f1.Offset+b]...);if !bytes.Equal(z,want){t.Fatal("cross fragment selection")}}
   frames++;frameBytes+=g.Bytes
  }
  total+=int64(len(raw));elements+=len(l.Elements);must(v.Close())
 }
 if len(files)!=12||total!=37696246||elements!=853||frags!=105||frames!=6{t.Fatal("holdout inventory",len(files),total,elements,frags,frames)}
 t.Logf("actual large NEMA DICOM sources=%d bytes=%d elements=%d fragments=%d exact frames=%d encoded frame bytes=%d",len(files),total,elements,frags,frames,frameBytes)
}
