package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "math"
 "os"
 "path/filepath"
 "slices"
 "sort"
 "testing"
 "time"
)
type cutChunk1025 struct{Offset,Bytes int64;SHA256 string}
type cutGeometry1025 struct{Source string;Chunks []cutChunk1025}
func read1025(t *testing.T,s *Store,k string,want []byte)(manifestV1,int64){
 t.Helper();entry,m,e:=s.HeadObject("b",k);if e!=nil||entry.size!=int64(len(want)){t.Fatal(e,"size")}
 r:=s.openObjectReader(m,byteRange{start:0,end:entry.size-1});defer r.close();got:=[]byte{}
 for{d,e:=r.next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};got=append(got,d...)}
 if !bytes.Equal(got,want)||m.ObjectSHA256!=fmt.Sprintf("%x",sha256.Sum256(want)){t.Fatal("full native object identity")}
 return m,int64(len(m.Chunks))
}
func union1025(m ...manifestV1)(int,int64){
 d:=map[string]int64{};for _,v:=range m{for _,c:=range v.Chunks{d[c.SHA256]=c.Length}}
 var n int64;for _,x:=range d{n+=x};return len(d),n
}
func TestBacklogDeclaredCuts1025(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1025_ROOT")
 b,e:=os.ReadFile(filepath.Join(root,"declaredcuts1025-study","geometry.json"));if e!=nil{t.Fatal(e)}
 var geometry []cutGeometry1025;if e=json.Unmarshal(b,&geometry);e!=nil{t.Fatal(e)}
 for _,g:=range geometry{
  if len(g.Chunks)==0{continue}
  t.Run(g.Source,func(t *testing.T){
   raw,e:=os.ReadFile(filepath.Join(root,"stem918-corpus",g.Source));if e!=nil{t.Fatal(e)}
   size:=int64(len(raw));ends:=[]int64{0,size};big,small:=[]cutChunk1025{},[]cutChunk1025{}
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
   for _,cs:=range [][]cutChunk1025{big,small}{n:=min(32,len(cs));for i:=range n{c:=cs[i*len(cs)/n];sz:=c.Bytes;views=append(views,ComposeRange{Source:&zero,Offset:c.Offset,Length:&sz});view=append(view,raw[c.Offset:c.Offset+sz]...)}}
   if len(views)==0{t.Fatal("no view")};viewSize:=int64(len(view))
   for _,mode:=range []string{"ordinary","align","declared"}{t.Run(mode,func(t *testing.T){
    dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)};defer func(){s.Close()}();s.setRepMode(repModeOff)
    if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
    opts:=ingestOptions{size:size,overlapFlush:true};if mode=="declared"{opts.cuts=cut}
    st:=time.Now();p,err:=s.ingestStream(bytes.NewReader(raw),true,opts);if err!=nil{t.Fatal(err)}
    entry,err:=s.commitIngested("b","source",p,"application/octet-stream",nil,putCondition{});if err!=nil{t.Fatal(err)}
    putNs:=time.Since(st);initial,_:=read1025(t,s,"source",raw);var alignNs time.Duration;var alignReuse int64
    if mode=="align"{st=time.Now();res,err:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"b",Key:"source",Sources:[]ComposeSource{{Bucket:"b",Key:"source",ETag:entry.etag}},Ranges:ranges,Size:&size,SHA256:fmt.Sprintf("%x",sha256.Sum256(raw)),CutAtRanges:true});if err!=nil{t.Fatal(err)};alignNs=time.Since(st);alignReuse=res.Reused}
    src,nchunks:=read1025(t,s,"source",raw)
    st=time.Now();res,err:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"b",Key:"view",Sources:[]ComposeSource{{Bucket:"b",Key:"source"}},Ranges:views,Size:&viewSize,SHA256:fmt.Sprintf("%x",sha256.Sum256(view)),CutAtRanges:true});if err!=nil{t.Fatal(err)}
    viewNs:=time.Since(st);vm,vchunks:=read1025(t,s,"view",view)
    un,ub:=union1025(initial,src,vm);sn,sb:=union1025(src);_,beforeView:=union1025(initial,src)
    vr,err:=s.Verify(true);if err!=nil||!vr.OK(){t.Fatal("deep",err,vr.Issues)}
    if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
    read1025(t,s,"source",raw);read1025(t,s,"view",view);vr,err=s.Verify(true);if err!=nil||!vr.OK(){t.Fatal("reopen deep",err,vr.Issues)}
    t.Logf("declared1025 source=%s mode=%s input=%d catalog=%d eligible=%d selected_ranges=%d view=%d src_records=%d src_unique=%d src_unique_bytes=%d view_records=%d view_reused=%d align_reused=%d union_records=%d union_logical=%d view_new=%d put_ns=%d align_ns=%d view_ns=%d",g.Source,mode,size,len(g.Chunks),len(eligibleEnds),len(views),viewSize,nchunks,sn,sb,vchunks,res.Reused,alignReuse,un,ub,ub-beforeView,putNs.Nanoseconds(),alignNs.Nanoseconds(),viewNs.Nanoseconds())
   })}
  })
 }
}
