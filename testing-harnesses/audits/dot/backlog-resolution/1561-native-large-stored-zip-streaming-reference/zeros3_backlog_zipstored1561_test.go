package main
import("archive/zip";"bytes";"crypto/sha256";"fmt";"io";"os";"path/filepath";"runtime";"testing";"time")
type countedZip1561 struct{r io.ReaderAt;calls,bytes int64}
func(c *countedZip1561)ReadAt(b []byte,o int64)(int,error){n,e:=c.r.ReadAt(b,o);c.calls++;c.bytes+=int64(n);return n,e}
func streamStored1561(plain io.ReaderAt,s *zipSeg,lo,hi int64,w io.Writer,step int64)error{
 buf:=make([]byte,min(step,hi-lo));for lo<hi{n:=int(min(int64(len(buf)),hi-lo));if k,_:=plain.ReadAt(buf[:n],s.plain+lo);k!=n{return fmt.Errorf("%w: zip plaintext short at %d",errRepShort,s.plain+lo)};if _,e:=w.Write(buf[:n]);e!=nil{return e};lo+=int64(n)};return nil
}
func fixtureZip1561(t *testing.T,stored int)[]byte{
 // Actual complete tool bytes concatenated into one large stored payload, with authentic Go source deflated alongside.
 toolnames:=[]string{filepath.Join(runtime.GOROOT(),"bin","go"),filepath.Join(runtime.GOROOT(),"bin","gofmt"),filepath.Join(runtime.GOROOT(),"pkg","tool","linux_amd64","compile")}
 var src bytes.Buffer;for _,p:=range toolnames{b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};src.Write(b)}
 if src.Len()==0{t.Fatal("source")};payload:=make([]byte,stored);for n:=0;n<len(payload);{n+=copy(payload[n:],src.Bytes())}
 var z bytes.Buffer;w:=zip.NewWriter(&z);f,e:=w.CreateHeader(&zip.FileHeader{Name:"native-tool-bytes.bin",Method:zip.Store});if e!=nil{t.Fatal(e)};if _,e=f.Write(payload);e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile("/tmp/zs-base195/zeros3.go");if e!=nil{t.Fatal(e)};f,e=w.CreateHeader(&zip.FileHeader{Name:"zeros3.go",Method:zip.Deflate});if e!=nil{t.Fatal(e)};if _,e=f.Write(raw);e!=nil{t.Fatal(e)};if e=w.Close();e!=nil{t.Fatal(e)};return z.Bytes()
}
func TestBacklogZipStored1561(t *testing.T){
 successful:=0
 for _,width:=range []int{24<<20,48<<20}{
  raw:=fixtureZip1561(t,width);dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
  if e=s.CreateBucket("b");e!=nil{t.Fatal(e)};if _,e=s.PutObject("b","archive.zip",raw,"application/zip",nil);e!=nil{t.Fatal(e)}
  _,man,e:=s.HeadObject("b","archive.zip");if e!=nil{t.Fatal(e)};canon:=&repCanon{}
  root,_,e:=s.repConstructOpt(man,nil,nil,0,true,nil,canon,false);if e!=nil||canon.File==nil{t.Logf("width=%d native construction declined %v",width,e);s.Close();continue}
  done:=s.beginOp();ing,e:=s.ingestStream(io.NewSectionReader(canon.File,0,canon.Size),true,ingestOptions{size:canon.Size,overlapFlush:true})
  if e==nil&&(ing.size!=canon.Size||ing.objSHA256!=canon.SHA){e=fmt.Errorf("canonical exact identity")}
  if e==nil{_,e=s.commitIngested("b","canonical",ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}
  _,cm,e:=s.HeadObject("b","canonical");if e!=nil{t.Fatal(e)};if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
  open:=func()(*storeRepSource,*authObjAt,*repCall,error){src:=s.newRepSource(root.Descs,nil);plain:=s.newAuthObjAt(cm);env:=&repEnv{Src:src,Limits:repProdLimits,Body:func(id [32]byte,size int64)(io.ReaderAt,error){if id!=canon.SHA||size!=canon.Size{return nil,fmt.Errorf("wrong exact body")};return plain,nil}};c,e:=env.open(root.Rep);return src,plain,c,e}
  src,plain,c,e:=open();if e!=nil{t.Fatal(e)};if c.Rep.Kind!=repKindZip{t.Log("native ZIP not selected",c.Rep.Kind);src.close();plain.close();s.Close();canon.close();continue}
  segs,e:=zipParse(c);if e!=nil{t.Fatal(e)};idx:=-1;for i,z:=range segs{if z.kind==zipSegStored&&z.outLen>=int64(width){idx=i;break}}
  if idx<0{t.Fatal("actual large stored native segment unavailable")};z:=segs[idx];h:=sha256.New();size,sum,e:=c.env.reconstruct(root.Rep,h);if e!=nil||size!=int64(len(raw))||sum!=sha256.Sum256(raw){t.Fatal("native exact whole archive",e)};src.close();plain.close();successful++
  for _,n:=range []int64{4096,1<<20,int64(width)}{lo:=int64(0);if n<int64(width){lo=int64(width)/3};hi:=lo+n;want:=sha256.Sum256(raw[z.out+lo:z.out+hi])
   for rep:=0;rep<6;rep++{arm:="stock";step:=int64(0);if rep%3==1{arm="stream1m";step=1<<20}else if rep%3==2{arm="stream4m";step=4<<20}
    src,body,c,e:=open();if e!=nil{t.Fatal(e)};co:=&countedZip1561{r:body};za:=&zipAhead{ra:co,size:canon.Size};h:=sha256.New();runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now()
    if step==0{e=zipWrite(c,idx,&z,za,lo,hi,h)}else{e=streamStored1561(za,&z,lo,hi,h,step)};dt:=time.Since(st);runtime.ReadMemStats(&b);if e!=nil||!bytes.Equal(h.Sum(nil),want[:]){t.Fatal("exact stored range",e)};t.Logf("stored1561 width=%d range=%d rep=%d arm=%s ns=%d alloc=%d body_calls=%d body_bytes=%d",width,n,rep,arm,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,co.calls,co.bytes);src.close();body.close()
   }
  }
  v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)};s.Close();canon.close();os.RemoveAll(dir)
 }
 if successful!=2{t.Fatal("missing actual stored native archive controls",successful)}
}
