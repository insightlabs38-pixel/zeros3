package main
import("bytes";"context";"crypto/sha256";"fmt";"io";"os";"path/filepath";"runtime";"testing";"time";"io/fs";"syscall";"strings")
func TestBacklogZipOpaque1563(t *testing.T){
 for _,method:=range []int{12,14}{
  root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)};if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
  want:=map[string][]byte{}
  for _,v:=range []int{191,195}{
   name:=fmt.Sprintf("method-%d-%d.zip",method,v);raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1563_FIXTURES"),name));if e!=nil{t.Fatal(e)}
   want[name]=raw;if _,e=s.PutObject("b",name,raw,"application/zip",nil);e!=nil{t.Fatal(e)}
   _,m,e:=s.HeadObject("b",name);if e!=nil{t.Fatal(e)}
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();canon:=&repCanon{};rep,_,e:=s.repConstructOpt(m,nil,nil,0,true,nil,canon,false);dt:=time.Since(st);runtime.ReadMemStats(&b)
   if e!=nil||canon.File==nil{t.Fatal("native exact construction",name,e)}
   // Existing canonInflate metadata proof reconstructs the exact chosen body with unchanged raw-copy/inflate rules.
   rebuilt,e:=s.canonInflate(m,canon.SHA,canon.Size,canon.zip);if e!=nil{t.Fatal("existing canonical cache replay",e)};rebuilt.close()
   h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(canon.File,0,canon.Size));if e!=nil||n!=canon.Size||!bytes.Equal(h.Sum(nil),canon.SHA[:]){t.Fatal("exact canonical bytes")}
   t.Logf("zip1563 arm=%s name=%s original=%d canonical=%d root=%x canon_sha=%x ns=%d alloc=%d",os.Getenv("ZEROS3_1563_ARM"),name,len(raw),canon.Size,rep.Rep,canon.SHA,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   src:=s.newRepSource(rep.Descs,nil);env:=&repEnv{Src:src,Limits:repProdLimits,Body:func(id [32]byte,size int64)(io.ReaderAt,error){if id!=canon.SHA||size!=canon.Size{return nil,fmt.Errorf("canonical body")};return canon.File,nil}}
   c,e:=env.open(rep.Rep);if e!=nil||c.Rep.Kind!=repKindZip{t.Fatal("native zip",e)};nt,_,_,ok:=zipRecipeOf(c.Rep);if !ok{t.Fatal("recipe")};table,e:=readTable(c,int(nt),zipMaxTable+16);if e!=nil{t.Fatal(e)}
   segs,e:=zipParse(c);if e!=nil{t.Fatal(e)};var rawBytes,copyBytes,defBytes int64;for _,z:=range segs{switch z.kind{case zipSegRaw:rawBytes+=z.outLen;case zipSegStored:copyBytes+=z.outLen;default:defBytes+=z.outLen}}
   n,sum,e:=env.reconstruct(rep.Rep,io.Discard);if e!=nil||n!=int64(len(raw))||sum!=sha256.Sum256(raw){t.Fatal("complete exact original ZIP",e)}
   t.Logf("zip1563 geometry arm=%s name=%s table=%d raw_segments=%d copied=%d deflate=%d",os.Getenv("ZEROS3_1563_ARM"),name,len(table),rawBytes,copyBytes,defBytes)
   src.close();canon.close()
  }
  pol:=defaultServeOptimizePolicy();pol.Profile="archive";pol.Candidates=2;pol.noPlanCache=true
  r,e:=s.AuthorityOptimize(context.Background(),pol);if e!=nil||r.Failed!=0{t.Fatal("ordinary native authority",e,r.Failed)}
  t.Logf("zip1563 graph arm=%s method=%d current=%d planned=%d options=%d encodes=%d applied=%d",os.Getenv("ZEROS3_1563_ARM"),method,r.Current.Bytes,r.Planned.Bytes,r.Options,r.Encodes,r.Applied)
  if e=s.Close();e!=nil{t.Fatal(e)};if _,e=gcCollect(root,true);e!=nil{t.Fatal(e)};if _,e=compactStore(root,defaultCompactOptions());e!=nil{t.Fatal(e)};if _,e=repackStore(root,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});e!=nil{t.Fatal(e)};if _,e=gcCollect(root,true);e!=nil{t.Fatal(e)}
  s,e=OpenStore(root);if e!=nil{t.Fatal(e)};for k,p:=range want{_,b,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(b,p){t.Fatal("exact native settled",k,e)}};v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)};s.Close()
  var logical,allocated int64;e=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{if e!=nil{return e};if d.IsDir(){return nil};rel,e:=filepath.Rel(root,p);if e!=nil{return e};if strings.HasPrefix(rel,"plan-cache/"){return nil};st,e:=d.Info();if e!=nil{return e};logical+=st.Size();if x,ok:=st.Sys().(*syscall.Stat_t);ok{allocated+=x.Blocks*512}else{allocated+=st.Size()};return nil});if e!=nil{t.Fatal(e)}
  t.Logf("zip1563 settled arm=%s method=%d logical=%d allocated=%d",os.Getenv("ZEROS3_1563_ARM"),method,logical,allocated)
 }
}
