package main
import("context";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLAZEOFPointer4261(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var inputs []struct{Source,File,WireSHA string;Size,PointOffset,TableOffset int64;Chunks int;ExternalExact bool}
 var original []struct{Source string;Rows []struct{Offset,Bytes int64;First,Points uint64;CompressedSHA string}}
 load:=func(p string,v any){b,e:=os.ReadFile(p);must(e);must(json.Unmarshal(b,v))}
 load("/tmp/zs-resume/studies/4260/out/result.json",&inputs);load("/tmp/zs-resume/studies/4235/out/result.json",&original)
 if len(inputs)!=6{t.Fatal("inventory")};s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 type source struct{path string;hash [32]byte;size int64};var src,bad []source
 add:=func(path string,b []byte)source{h:=sha256.Sum256(b);op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op));return source{path,h,int64(len(b))}}
 for i,x:=range inputs{raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4260_INPUT"),x.File));must(e);if !x.ExternalExact||int64(len(raw))!=x.Size||fmt.Sprintf("%x",sha256.Sum256(raw))!=x.WireSHA{t.Fatal("source")};src=append(src,add(fmt.Sprintf("/valid-%d",i),raw))
  if i==0{for j:=0;j<3;j++{b:=append([]byte(nil),raw...);switch j{case 0:b=b[:len(b)-8];case 1:binary.LittleEndian.PutUint64(b[len(b)-8:],uint64(len(b)));case 2:binary.LittleEndian.PutUint64(b[x.PointOffset:],^uint64(1))};bad=append(bad,add(fmt.Sprintf("/bad-%d",j),b))}}
 }
 root,e:=w.Commit();must(e);must(w.Close());phys:=LASPhysicalLimits{SourceBytes:64<<20,PointRecords:1<<24,PointBytes:65535,VLRs:4096,EVLRs:4096};l:=LAZChunkTableLimits{Chunks:8192,TableBytes:2<<20}
 open:=func(q source)*LASPhysicalView{v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,q.path,root.Commitment(),q.hash,q.size,phys);must(e);return v}
 var chunks int;var bytes int64
 for i,x:=range inputs{v:=open(src[i]);q,e:=v.LAZChunkTable(ctx,l);must(e);if len(q)!=x.Chunks{t.Fatal("EOF chunk count")}
  found:=false;for _,o:=range original{if o.Source!=x.Source{continue};found=true;for j,c:=range q{p:=o.Rows[j];if c.Offset!=p.Offset||c.Size!=p.Bytes||c.First!=p.First||c.Points!=p.Points{t.Fatal("original table extents")};b:=make([]byte,c.Size);n,e:=v.ReadAt(b,c.Offset);must(e);if n!=len(b)||fmt.Sprintf("%x",sha256.Sum256(b))!=p.CompressedSHA{t.Fatal("original chunk")};chunks++;bytes+=c.Size}}
  if !found{t.Fatal("source reference")};must(v.Close())
 }
 for _,x:=range bad{v:=open(x);if q,e:=v.LAZChunkTable(ctx,l);e==nil||q!=nil{t.Fatal("unsupported/bad EOF geometry")};must(v.Close())}
 t.Logf("actual alternate EOF LAZ pointer controls=%d chunks=%d original bytes=%d",len(inputs),chunks,bytes)
}
