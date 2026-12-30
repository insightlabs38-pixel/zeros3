package main
import("bytes";"compress/gzip";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
func TestBacklogNativeFITSExactVLA4292(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{File,SourceSHA string;Tiles []struct{Tile,Start,Rows,MetadataWireBytes int64;MetadataWireSHA,MetadataRawSHA,OriginalDescSHA string;Refs []struct{Row,OriginalCount,OriginalOffset,CompressedCount,CompressedOffset int64;Mode,RawSHA,WireSHA string}};Dir string}
 var rows []fixture
 for _,p:=range []struct{path,dir string}{{"studies/4287/out/result.json",os.Getenv("ZS4286_INPUT")},{"studies/4290/out/result.json",os.Getenv("ZS4289_INPUT")},{"studies/4293/out/column-reference.json",os.Getenv("ZS4293_INPUT")},{"studies/4295/out/column-reference.json",os.Getenv("ZS4295_INPUT")}}{
  b,e:=os.ReadFile("/tmp/zs-resume/"+p.path);must(e);var f []fixture;must(json.Unmarshal(b,&f));for i:=range f{f[i].Dir=p.dir};rows=append(rows,f...)
 }
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);data:=map[string][]byte{}
 for _,f:=range rows{b,e:=os.ReadFile(filepath.Join(f.Dir,f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SourceSHA{t.Fatal("source")};data[f.File]=b;op:=FileTreeOp{Op:"put",Path:"/"+f.File,Data:b};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close());lim:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:8192,HDUs:200,Axes:999}
 count,empty,nraw,nzip:=0,0,0,0;var rawBytes,wireBytes int64
 for _,f:=range rows{raw:=data[f.File];v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),sha256.Sum256(raw),int64(len(raw)),lim);must(e);d,e:=v.CompressedTable(ctx,1,999);must(e);c,e:=d.Column(1);must(e)
  var last *FITSCompressedVariableTile
  for _,q:=range f.Tiles{b,e:=hex.DecodeString(q.OriginalDescSHA);must(e);var expected [32]byte;copy(expected[:],b);unit:=c.Original.Size+16
   r,e:=d.VariableTile(ctx,q.Tile,1,expected,q.Rows,q.Rows*unit,q.MetadataWireBytes);must(e);last=r
   if r.Order()!="original-then-compressed"||r.Count()!=int(q.Rows)||fmt.Sprintf("%x",r.MetadataSHA())!=q.MetadataRawSHA{t.Fatal("descriptor order or proof")}
   for j,x:=range q.Refs{p,e:=r.Descriptor(j);must(e);if p.OriginalCount!=x.OriginalCount||p.OriginalOffset!=x.OriginalOffset||p.CompressedBytes!=x.CompressedCount||p.CompressedOffset!=x.CompressedOffset||p.OriginalBytes!=x.OriginalCount*4{t.Fatal("descriptor pair")}
    wireHash:=sha256.New();if p.CompressedBytes==0{a,e:=r.ReadWire(ctx,j,0,0);must(e);wireHash.Write(a)}else{for at:=int64(0);at<p.CompressedBytes;{n:=min(int64(4096),p.CompressedBytes-at);a,e:=r.ReadWire(ctx,j,at,n);must(e);wireHash.Write(a);at+=n}}
    want:=x.WireSHA;if want==""{want=x.RawSHA};if fmt.Sprintf("%x",wireHash.Sum(nil))!=want{t.Fatal("array wire")}
    if p.CompressedBytes==0{empty++}else if p.CompressedBytes==p.OriginalBytes{nraw++}else{nzip++}
    if _,e:=r.ReadWire(ctx,j,0,p.CompressedBytes+1);e==nil{t.Fatal("array range")}
    orig,e:=hex.DecodeString(x.RawSHA);must(e);var wantRaw [32]byte;copy(wantRaw[:],orig)
    decoded,e:=r.ReadExactArray(ctx,j,wantRaw,p.OriginalBytes,p.CompressedBytes);must(e);if int64(len(decoded))!=p.OriginalBytes||sha256.Sum256(decoded)!=wantRaw{t.Fatal("exact decoded array")}
    wrongRaw:=wantRaw;wrongRaw[0]^=1;if a,e:=r.ReadExactArray(ctx,j,wrongRaw,p.OriginalBytes,p.CompressedBytes);e==nil||a!=nil{t.Fatal("wrong raw identity")}
    if p.OriginalBytes>0{if a,e:=r.ReadExactArray(ctx,j,wantRaw,p.OriginalBytes-1,p.CompressedBytes);e==nil||a!=nil{t.Fatal("raw cap")}}
    if p.CompressedBytes>0{if a,e:=r.ReadExactArray(ctx,j,wantRaw,p.OriginalBytes,p.CompressedBytes-1);e==nil||a!=nil{t.Fatal("wire cap")}}
    canceled,stop:=context.WithCancel(ctx);stop();if a,e:=r.ReadExactArray(canceled,j,wantRaw,p.OriginalBytes,p.CompressedBytes);e==nil||a!=nil{t.Fatal("cancelled array")}
    count++;rawBytes+=p.OriginalBytes;wireBytes+=p.CompressedBytes
   }
   wrong:=expected;wrong[0]^=1;if a,e:=d.VariableTile(ctx,q.Tile,1,wrong,q.Rows,q.Rows*unit,q.MetadataWireBytes);e==nil||a!=nil{t.Fatal("wrong original identity")}
   if a,e:=d.VariableTile(ctx,q.Tile,1,expected,q.Rows,q.Rows*unit-1,q.MetadataWireBytes);e==nil||a!=nil{t.Fatal("metadata cap")}
   if a,e:=d.VariableTile(ctx,q.Tile,1,expected,q.Rows,q.Rows*unit,q.MetadataWireBytes-1);e==nil||a!=nil{t.Fatal("wire cap")}
   // Independently reconstruct the published opposite order solely as a
   // pure metadata boundary control, not a claim a CFITSIO file wrote it.
   compressed,e:=d.ReadPart(ctx,q.Tile,1,0,q.MetadataWireBytes);must(e);gz,e:=gzip.NewReader(bytes.NewReader(compressed));must(e);md,e:=io.ReadAll(gz);must(e);must(gz.Close())
   a:=int(q.Rows*c.Original.Size);reverse:=append(append([]byte{},md[a:]...),md[:a]...);o,_,order,e:=fitsCompressedTableDescriptorHalves(reverse,int(q.Rows),int(c.Original.Size),expected);must(e);if order!="compressed-then-original"||sha256.Sum256(o)!=expected{t.Fatal("spec order control")}
  }
  must(v.Close());if _,e:=last.ReadWire(ctx,0,0,0);e==nil{t.Fatal("closed")}
 }
 if len(rows)!=10||count!=5000||empty!=870||nraw!=2878||nzip!=1252{t.Fatal("inventory",count,empty,nraw,nzip)}
 t.Logf("actual exact VLA decode sources=%d descriptor pairs=%d empty=%d raw-length=%d compressed=%d originalBytes=%d wireBytes=%d",len(rows),count,empty,nraw,nzip,rawBytes,wireBytes)
}
