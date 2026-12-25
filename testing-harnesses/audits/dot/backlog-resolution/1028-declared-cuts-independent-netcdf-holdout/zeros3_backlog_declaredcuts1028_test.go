package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "io/fs"
 "math"
 "os"
 "path/filepath"
 "slices"
 "sort"
 "testing"
 "time"
)
type cutChunk1028 struct{Offset,Bytes int64;SHA256 string}
type cutGeometry1028 struct{Source string;Chunks []cutChunk1028}
func read1028(t *testing.T,s *Store,k string,want []byte)(manifestV1,int64){
 t.Helper();entry,m,e:=s.HeadObject("b",k);if e!=nil||entry.size!=int64(len(want)){t.Fatal(e,"size")}
 r:=s.openObjectReader(m,byteRange{start:0,end:entry.size-1});defer r.close();got:=[]byte{}
 for{d,e:=r.next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};got=append(got,d...)}
 if !bytes.Equal(got,want)||m.ObjectSHA256!=fmt.Sprintf("%x",sha256.Sum256(want)){t.Fatal("full native object identity")}
 return m,int64(len(m.Chunks))
}
func union1028(m ...manifestV1)(int,int64){
 d:=map[string]int64{};for _,v:=range m{for _,c:=range v.Chunks{d[c.SHA256]=c.Length}}
 var n int64;for _,x:=range d{n+=x};return len(d),n
}
func TestBacklogDeclaredCuts1028(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1028_ROOT")
 b,e:=os.ReadFile(filepath.Join(root,"declaredcuts1028-holdout","geometry-full.json"));if e!=nil{t.Fatal(e)}
 var geometry []cutGeometry1028;if e=json.Unmarshal(b,&geometry);e!=nil{t.Fatal(e)}
 for _,g:=range geometry{
  if len(g.Chunks)==0{continue}
  t.Run(g.Source,func(t *testing.T){
   raw,e:=os.ReadFile(filepath.Join(root,"arrays108","data",g.Source));if e!=nil{t.Fatal(e)}
   size:=int64(len(raw));ends:=[]int64{0,size};big,small:=[]cutChunk1028{},[]cutChunk1028{}
   for _,c:=range g.Chunks{
    if c.Offset<0||c.Bytes<0||c.Offset>size-c.Bytes||fmt.Sprintf("%x",sha256.Sum256(raw[c.Offset:c.Offset+c.Bytes]))!=c.SHA256{t.Fatal("catalog physical digest")}
    ends=append(ends,c.Offset,c.Offset+c.Bytes)
    if c.Bytes>=composeCutMin{big=append(big,c)}else{small=append(small,c)}
   }
   slices.Sort(ends);ends=slices.Compact(ends)
   zero:=0;var ranges []ComposeRange;var eligibleEnds []int64
   for i:=range len(ends)-1{n:=ends[i+1]-ends[i];ranges=append(ranges,ComposeRange{Source:&zero,Offset:ends[i],Length:&n});if n>=composeCutMin{eligibleEnds=append(eligibleEnds,ends[i],ends[i+1])}}
   eligibleEnds=slices.Compact(eligibleEnds)
   // Declared cut callback returns the next eligible boundary, monotonically.
   cut:=func(abs int64)int64{i:=sort.Search(len(eligibleEnds),func(i int)bool{return eligibleEnds[i]>abs});if i==len(eligibleEnds){return math.MaxInt64};return eligibleEnds[i]}
   var views []ComposeRange;var view []byte
   for _,cs:=range [][]cutChunk1028{big,small}{n:=min(32,len(cs));for i:=range n{c:=cs[i*len(cs)/n];sz:=c.Bytes;views=append(views,ComposeRange{Source:&zero,Offset:c.Offset,Length:&sz});view=append(view,raw[c.Offset:c.Offset+sz]...)}}
   if len(views)==0{t.Fatal("no view")};viewSize:=int64(len(view))
   for trial:=0;trial<3;trial++{for phase:=0;phase<3;phase++{mode:=[]string{"ordinary","align","declared"}[(trial+phase)%3];t.Run(fmt.Sprintf("%d-%s",trial,mode),func(t *testing.T){
    dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)};defer func(){s.Close()}();s.setRepMode(repModeOff)
    if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
    opts:=ingestOptions{size:size,overlapFlush:true};if mode=="declared"{opts.cuts=cut}
    st:=time.Now();p,err:=s.ingestStream(bytes.NewReader(raw),true,opts);if err!=nil{t.Fatal(err)}
    entry,err:=s.commitIngested("b","source",p,"application/octet-stream",nil,putCondition{});if err!=nil{t.Fatal(err)}
    putNs:=time.Since(st);initial,_:=read1028(t,s,"source",raw);var alignNs time.Duration;var alignReuse int64
    if mode=="align"{st=time.Now();res,err:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"b",Key:"source",Sources:[]ComposeSource{{Bucket:"b",Key:"source",ETag:entry.etag}},Ranges:ranges,Size:&size,SHA256:fmt.Sprintf("%x",sha256.Sum256(raw)),CutAtRanges:true});if err!=nil{t.Fatal(err)};alignNs=time.Since(st);alignReuse=res.Reused}
    src,nchunks:=read1028(t,s,"source",raw)
    st=time.Now();res,err:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"b",Key:"view",Sources:[]ComposeSource{{Bucket:"b",Key:"source"}},Ranges:views,Size:&viewSize,SHA256:fmt.Sprintf("%x",sha256.Sum256(view)),CutAtRanges:true});if err!=nil{t.Fatal(err)}
    viewNs:=time.Since(st);vm,vchunks:=read1028(t,s,"view",view)
    un,ub:=union1028(initial,src,vm);sn,sb:=union1028(src);_,beforeView:=union1028(initial,src)
    vr,err:=s.Verify(true);if err!=nil||!vr.OK(){t.Fatal("deep",err,vr.Issues)}
    if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
    read1028(t,s,"source",raw);read1028(t,s,"view",view);vr,err=s.Verify(true);if err!=nil||!vr.OK(){t.Fatal("reopen deep",err,vr.Issues)}
    var physical int64;var files int;if e=filepath.WalkDir(dir,func(_ string,x fs.DirEntry,err error)error{if err!=nil{return err};if x.Type().IsRegular(){fi,e:=x.Info();if e!=nil{return e};physical+=fi.Size();files++};return nil});e!=nil{t.Fatal(e)}
    t.Logf("declared1028 source=%s trial=%d mode=%s input=%d catalog=%d eligible=%d selected_ranges=%d view=%d src_records=%d src_unique=%d src_unique_bytes=%d view_records=%d view_reused=%d align_reused=%d union_records=%d union_logical=%d view_new=%d put_ns=%d align_ns=%d view_ns=%d store_file_bytes=%d store_files=%d",g.Source,trial,mode,size,len(g.Chunks),len(eligibleEnds),len(views),viewSize,nchunks,sn,sb,vchunks,res.Reused,alignReuse,un,ub,ub-beforeView,putNs.Nanoseconds(),alignNs.Nanoseconds(),viewNs.Nanoseconds(),physical,files)
   })}}
  })
 }
}
