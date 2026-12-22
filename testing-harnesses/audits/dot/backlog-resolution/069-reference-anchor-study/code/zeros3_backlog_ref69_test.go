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
func TestBacklogRef69(t *testing.T){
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
  for _,stride:=range []int{4,8,16}{
   for _,policy:=range []string{"preset","relative","best"}{
    at:=time.Now();choices:=make([]ref69Choice,len(pages));var anchor *packRefEnc;var fw *flate.Writer;var buf bytes.Buffer;var comp *packCompressor
    depCount,dCount,rCount:=0,0,0
    total:=0
    for i,p:=range pages{
     best:=ref69Choice{p.stored,-1,0}
     parent:=i-i%stride
     if parent==i{
      anchor=newPackRefEnc(p.data);comp=newPackCompressor();comp.ref=anchor
      var e error;fw,e=flate.NewWriterDict(&buf,packDeflateLevel,p.data);if e!=nil{t.Fatal(e)}
     }else{
      if policy!="relative"{
       buf.Reset();fw.Reset(&buf);if _,e:=fw.Write(p.data);e!=nil{t.Fatal(e)};if e:=fw.Close();e!=nil{t.Fatal(e)}
       z:=bytes.Clone(buf.Bytes());if len(z)+2<len(best.stored){best=ref69Choice{z,parent,1}}
      }
      if policy!="preset"{
       z,_:=comp.encodeRel(p.data,len(p.stored));if z!=nil&&len(z)+2< len(best.stored)+2*btoi69(best.kind!=0){best=ref69Choice{bytes.Clone(z),parent,2}}
      }
     }
     if best.kind!=0{
      depCount++;if best.kind==1{dCount++}else{rCount++}
      out:=make([]byte,len(p.data));base:=pages[best.parent]
      good,e:=decodeRefPage(base.stored,uint32(len(base.data)),base.sum);if e!=nil||!bytes.Equal(good,base.data){t.Fatal("anchor verification")}
      if best.kind==1{if e:=inflateExact(out,best.stored,good);e!=nil{t.Fatal(e)}}else{
       ref:=&packRefs{size:int64(len(good)),load:func(got *[refMaxPages][]byte,need []int)error{for _,p:=range need{if p!=0{return fmt.Errorf("unexpected anchor page")};got[p]=good};return nil}}
       if e:=decodeRel(out,best.stored,ref);e!=nil{t.Fatal(e)}
      }
      if !bytes.Equal(out,p.data)||refPageSum(out)!=p.sum{t.Fatal("reconstructed dependent page differs")}
     }
     total+=len(best.stored)+2*btoi69(best.kind!=0);choices[i]=best
    }
    elapsed:=time.Since(at)
    var coldOld,coldNew,extraDecoded int64
    extraRefs,reqsWithExtra:=0,0
    for _,need:=range uses{
     touched:=map[int]bool{};for _,i:=range need{touched[i]=true;coldOld+=int64(len(pages[i].stored));coldNew+=int64(len(choices[i].stored)+2*btoi69(choices[i].kind!=0))}
     extra:=map[int]bool{}
     for _,i:=range need{if p:=choices[i].parent;p>=0&&!touched[p]{extra[p]=true}}
     if len(extra)>0{reqsWithExtra++}
     for p:=range extra{coldNew+=int64(len(choices[p].stored));extraDecoded+=int64(len(pages[p].data));extraRefs++}
    }
    t.Logf("stride=%d policy=%s pages=%d old_pages=%d new_pages=%d old_all=%d new_all=%d dependent=%d preset=%d relative=%d elapsed=%s actual_relative_reads=%d reads_extra=%d extra_pages=%d cold_page_payload_bytes=%d/%d extra_decoded=%d",stride,policy,len(pages),oldPageBytes,total,allBytes,allBytes-oldPageBytes+total,depCount,dCount,rCount,elapsed,len(uses),reqsWithExtra,extraRefs,coldOld,coldNew,extraDecoded)
   }
  }
 })
 }
}
func btoi69(b bool)int{if b{return 1};return 0}
