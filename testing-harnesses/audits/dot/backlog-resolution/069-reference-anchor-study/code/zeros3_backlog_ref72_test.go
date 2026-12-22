package main
import(
 "bytes"
 "compress/flate"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "slices"
 "testing"
 "time"
)
type ref69Page struct{ data []byte; stored []byte; sum [32]byte }
type ref69Choice struct{ stored []byte; parent int; kind int } // 0 incumbent, 1 preset deflate, 2 relative
func TestBacklogRef72(t *testing.T){
 root:=os.Getenv("ZEROS3_REF65_STRUCTURED");if root==""{t.Fatal("missing structured corpus")}
 dirs,e:=os.ReadDir(root);if e!=nil{t.Fatal(e)}
 for _,d:=range dirs{if !d.IsDir(){continue};if _,e=os.Stat(filepath.Join(root,d.Name()+".manifest.tsv"));e!=nil{continue}
 t.Run(d.Name(),func(t *testing.T){
  var files []string;e:=filepath.WalkDir(filepath.Join(root,d.Name()),func(path string,de os.DirEntry,e error)error{if e!=nil{return e};if !de.IsDir(){files=append(files,path)};return nil});if e!=nil{t.Fatal(e)};slices.Sort(files)
  rec:=map[[32]byte][]byte{};var batch []compactCandidate
  for _,path:=range files{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};ch:=newCDCChunker(bytes.NewReader(b));for{v,e:=ch.nextView();if e==io.EOF{break};if e!=nil{t.Fatal(e)};sum:=sha256.Sum256(v);if _,ok:=rec[sum];!ok{rec[sum]=bytes.Clone(v);batch=append(batch,compactCandidate{sum:sum,size:int64(len(v))})}};ch.release()}
  read:=func(s [32]byte)([]byte,error){b,ok:=rec[s];if !ok{return nil,fmt.Errorf("record absent")};return b,nil}
  c:=newPackCompressor();c.static=packStaticRecords;r,e:=choosePackReference(batch,read,c,nil);if e!=nil{t.Fatal(e)};if r==nil{t.Log("native refused reference");return}
  var pages []ref69Page;oldPageBytes:=0
  for i,z:=range r.pages{p:=r.data[i*refPageSize:min((i+1)*refPageSize,len(r.data))];b,e:=decodeRefPage(z,uint32(len(p)),r.sums[i]);if e!=nil||!bytes.Equal(b,p){t.Fatal("reference page differs")};pages=append(pages,ref69Page{p,bytes.Clone(z),r.sums[i]});oldPageBytes+=len(z)}
  c.ref=r;allBytes:=oldPageBytes
  var uses [][]int
  for _,row:=range batch{
   b:=rec[row.sum];z,k:=c.encode(b);allBytes+=len(z);if k!=packCodecRel{continue}
   var needed []int
   ref:=&packRefs{size:int64(len(r.data)),load:func(got *[refMaxPages][]byte,need []int)error{
    needed=append(needed,need...);for _,i:=range need{got[i]=pages[i].data};return nil}}
   out:=make([]byte,len(b));if e:=decodeRel(out,z,ref);e!=nil||!bytes.Equal(out,b){t.Fatalf("native selected relative read differs: %v",e)}
   uses=append(uses,needed)
  }
  // Predeclared even-indexed actual selected relative records train the page-co-use graph.
  // Odd-indexed records are independent held-out read requests; selection never consults them.
  seen:=make([]int,len(pages));co:=make([][]int,len(pages));for i:=range co{co[i]=make([]int,len(pages))}
  trainN,holdN:=0,0
  for j,need:=range uses{if j%2!=0{holdN++;continue};trainN++;for _,i:=range need{seen[i]++;for _,p:=range need{co[i][p]++}}}
  for _,policy:=range []string{"no-extra-train","cold-cost-train"}{
   at:=time.Now();choices:=make([]ref69Choice,len(pages));total,depCount,trials:=0,0,0
   for i,p:=range pages{
    best:=ref69Choice{p.stored,-1,0};var possible []int
    for j:=0;j<i;j++{if choices[j].kind!=0||seen[i]==0||co[i][j]==0{continue};if policy=="no-extra-train"&&co[i][j]!=seen[i]{continue};possible=append(possible,j)}
    slices.SortFunc(possible,func(a,b int)int{if co[i][a]!=co[i][b]{return co[i][b]-co[i][a]};if len(pages[a].stored)!=len(pages[b].stored){return len(pages[a].stored)-len(pages[b].stored)};return b-a})
    for _,j:=range possible[:min(4,len(possible))]{
     trials++;var buf bytes.Buffer;fw,e:=flate.NewWriterDict(&buf,packDeflateLevel,pages[j].data);if e!=nil{t.Fatal(e)};if _,e=fw.Write(p.data);e!=nil{t.Fatal(e)};if e=fw.Close();e!=nil{t.Fatal(e)}
     z:=buf.Bytes();saving:=len(p.stored)-len(z)-2;if saving<=0{continue}
     // Independent cold-payload budget per page, plus one conservative 4KiB
     // per extra request. In a full read multiple dependent pages may share an extra anchor.
     extra:=seen[i]-co[i][j]
     if policy=="cold-cost-train"&&int64(saving)*int64(seen[i])<int64(extra)*int64(len(pages[j].stored)+4096){continue}
     if len(z)+2<len(best.stored)+2*btoi69(best.kind!=0){best=ref69Choice{bytes.Clone(z),j,1}}
    }
    if best.kind!=0{
     depCount++;anchor:=pages[best.parent]
     v,e:=decodeRefPage(anchor.stored,uint32(len(anchor.data)),anchor.sum);if e!=nil||!bytes.Equal(v,anchor.data){t.Fatal("anchor exact")}
     out:=make([]byte,len(p.data));if e=inflateExact(out,best.stored,v);e!=nil||!bytes.Equal(out,p.data)||refPageSum(out)!=p.sum{t.Fatal("dependent exact")}
    }
    choices[i]=best;total+=len(best.stored)+2*btoi69(best.kind!=0)
   }
   elapsed:=time.Since(at)
   for _,lane:=range []string{"train","holdout"}{
    var old,new,extraDecoded int64;extraPages,extraReads,requests:=0,0,0
    for j,need:=range uses{if (j%2==0)!=(lane=="train"){continue};requests++
     touched:=map[int]bool{};for _,i:=range need{touched[i]=true;old+=int64(len(pages[i].stored));new+=int64(len(choices[i].stored)+2*btoi69(choices[i].kind!=0))}
     extra:=map[int]bool{};for _,i:=range need{if p:=choices[i].parent;p>=0&&!touched[p]{extra[p]=true}}
     if len(extra)>0{extraReads++};for p:=range extra{new+=int64(len(choices[p].stored));extraDecoded+=int64(len(pages[p].data));extraPages++}
    }
    t.Logf("policy=%s lane=%s pages=%d old_pages=%d new_pages=%d all_payloads=%d/%d dependent=%d candidate_trials=%d elapsed=%s train=%d holdout=%d requests=%d extra_reads=%d extra_pages=%d cold_payload=%d/%d extra_decoded=%d",policy,lane,len(pages),oldPageBytes,total,allBytes,allBytes-oldPageBytes+total,depCount,trials,elapsed,trainN,holdN,requests,extraReads,extraPages,old,new,extraDecoded)
   }
  }
 })
 }
}
func btoi69(b bool)int{if b{return 1};return 0}
