package main
import(
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "hash/adler32"
 "io"
 "math/rand"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sort"
 "testing"
 "time"
)
type atpRow2338 struct{
 Offset,Stored,Raw,Atoms,Stride int64
 EncodedSHA string `json:"encoded_sha"`
 RawSHA string `json:"raw_sha"`
 PositionsSHA string `json:"positions_sha"`
 AtomicSHA string `json:"atomic_sha"`
}
type atpFile2338 struct{Name string;File,SHA string;Bytes,Generation,Format,Codec,Offset,Length int64;Records []atpRow2338}
func TestBacklogNativeAtompack2338(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 sha:=func(p []byte)string{return fmt.Sprintf("%x",sha256.Sum256(p))}
 dir:="/tmp/zs-resume/studies/2338"
 manifest,e:=os.ReadFile(filepath.Join(dir,"manifest.json"));must(e)
 var meta struct{Files []atpFile2338};must(json.Unmarshal(manifest,&meta));if len(meta.Files)!=4{t.Fatal("actual four producer artifacts")}
 u64:=func(p []byte)int64{return int64(binary.LittleEndian.Uint64(p))}
 u32:=func(p []byte)int64{return int64(binary.LittleEndian.Uint32(p))}
 check:=func(b []byte,r atpRow2338,codec int64){
  if int64(len(b))!=r.Stored||sha(b)!=r.EncodedSHA{t.Fatal("exact physical record")}
  p:=b
  if codec==2{var w bytes.Buffer;_,e:=repZSParse(bytes.NewReader(b),&w,io.Discard,repZSOptions{repZSLimits:repZSLimits{MaxTotalDecoded:r.Raw,MaxFrameDecoded:r.Raw},NoSeqModel:true});must(e);p=w.Bytes()}else if codec!=0{t.Fatal("unsupported fixture codec")}
  if int64(len(p))!=r.Raw||sha(p)!=r.RawSHA||u32(p)!=r.Atoms{t.Fatal("external decoded record bytes")}
  end:=4+r.Atoms*r.Stride;if end+r.Atoms>int64(len(p))||sha(p[4:end])!=r.PositionsSHA||sha(p[end:end+r.Atoms])!=r.AtomicSHA{t.Fatal("independent official consumer geometry/species")}
 }
 for _,f:=range meta.Files{
  data,e:=os.ReadFile(filepath.Join(dir,f.File));must(e)
  if int64(len(data))!=f.Bytes||sha(data)!=f.SHA{t.Fatal("fixture body identity")}
  // Inspect the ordinary valid committed header slots independently.
  var best []byte
  for _,off:=range []int{0,4096}{p:=data[off:off+4096];if string(p[:4])!="ATPK"||u32(p[4:8])!=2||uint32(u32(p[4092:]))!=adler32.Checksum(p[:4092]){continue};if best==nil||u64(p[8:])>u64(best[8:]){best=p}}
  if best==nil||u64(best[8:])!=f.Generation||u64(best[24:])!=f.Offset||u64(best[32:])!=f.Length||u64(best[40:])!=int64(len(f.Records))||int64(best[48])!=f.Codec||u32(best[56:])!=f.Format{t.Fatal("committed external geometry")}
  idx:=data[f.Offset:f.Offset+f.Length];if u64(idx)!=int64(len(f.Records))||len(idx)!=8+20*len(f.Records){t.Fatal("index rows")}
  var last int64=8192
  for i,r:=range f.Records{p:=idx[8+20*i:8+20*(i+1)];if u64(p)!=r.Offset||u32(p[8:])!=r.Stored||u32(p[12:])!=r.Raw||u32(p[16:])!=r.Atoms||r.Offset<last||r.Offset+r.Stored>f.Offset{t.Fatal("exact ordered record extent")};last=r.Offset+r.Stored}
  for _,group:=range []int{0,16}{
   local:=t.TempDir();s,e:=OpenStore(local);must(e);must(s.CreateBucket("science"))
   if group==0{_,e=s.PutObject("science","data",data,"application/octet-stream",nil);must(e)}else{
    en,e:=s.PutObject("science","scratch",data,"application/octet-stream",nil);must(e)
    src:=ComposeSource{Bucket:"science",Key:"scratch",Version:en.manifestUUID,ETag:en.etag};zero:=0;var ranges []ComposeRange;var pos int64
    add:=func(end int64){if end>pos{n:=end-pos;ranges=append(ranges,ComposeRange{Source:&zero,Offset:pos,Length:&n});pos=end}}
    for j,r:=range f.Records{if j%group==0{add(r.Offset)}}
    add(f.Offset);add(f.Bytes)
    n:=f.Bytes;res,e:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"science",Key:"data",Sources:[]ComposeSource{src},Ranges:ranges,CutAtRanges:true,Size:&n,SHA256:f.SHA});must(e);if res.Size!=n{t.Fatal("compose size")};must(s.DeleteObject("science","scratch"))
   }
   s.sealSegments();must(s.Close());_,e=gcCollect(local,true);must(e)
   rep,e:=repackStore(local,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,KeepUnchanged:false,Layout:layoutLocality});must(e);if !rep.LiveSetOK{t.Fatal(rep.Issues)}
   s,e=OpenStore(local);must(e);v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
   _,all,e:=s.GetObject("science","data");must(e);if sha(all)!=f.SHA{t.Fatal("native exact original file")}
   // Native decoded output on every record of every real producer artifact.
   if group==0{for _,r:=range f.Records{check(all[r.Offset:r.Offset+r.Stored],r,f.Codec)}}
   var packSize,payload int64;for _,p:=range s.packSnap().packs{packSize+=p.size;payload+=p.stored}
   t.Logf("file=%s format=%d codec=%d group=%d records=%d allocated=%d pack_bytes=%d stored_payload=%d",f.File,f.Format,f.Codec,group,len(f.Records),s.allocatedBytes(),packSize,payload)
   must(s.Close())
   for _,gap:=range []int64{0,1024}{
    s,e=OpenStore(local);must(e);release:=s.maintRun.hold();var trace packTrace;s.packTrace=&trace
    heat:=func()int64{var n int64;for _,p:=range s.packSnap().packs{if p.heat!=nil{n+=p.heat.Load()}};return n};h0:=heat()
    cred:=Credentials{AccessKeyID:"LOCAL2338",SecretAccessKey:"AtompackScientificFixture"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"))
    cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
    fetch:=func(off,end int64)[]byte{r,b,e:=cfg.signAndDo(t.Context(),http.MethodGet,syncObjectPath("science","data"),nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,end-1)});must(e);if r.StatusCode!=206||int64(len(b))!=end-off||!bytes.Equal(b,data[off:end]){t.Fatal("native exact range")};return b}
    if !bytes.Equal(fetch(0,8192),data[:8192])||!bytes.Equal(fetch(f.Offset,f.Offset+f.Length),idx){t.Fatal("native committed metadata")}
    rng:=rand.New(rand.NewSource(2338));var requests,rows int;var returned,selected int64;start:=time.Now()
    for batch:=0;batch<8;batch++{
     ids:=rng.Perm(len(f.Records))[:min(32,len(f.Records))];if batch%2==0{ids=ids[:min(8,len(ids))]};sort.Ints(ids)
     for a:=0;a<len(ids);{
      r:=f.Records[ids[a]];from,end:=r.Offset,r.Offset+r.Stored;b:=a+1
      if gap>0{for b<len(ids){next:=f.Records[ids[b]];if next.Offset-end>gap||next.Offset+next.Stored-from>64<<10{break};end=next.Offset+next.Stored;b++}}
      got:=fetch(from,end);requests++;returned+=int64(len(got))
      for _,id:=range ids[a:b]{r:=f.Records[id];p:=got[r.Offset-from:r.Offset-from+r.Stored];check(p,r,f.Codec);selected+=r.Stored;rows++}
      a=b
     }
    }
    wall:=time.Since(start);srv.Close();t.Logf("file=%s group=%d merge_gap=%d rows=%d requests=%d selected_bytes=%d returned_bytes=%d heat_delta_including_metadata=%d run_readats=%d wall=%s",f.File,group,gap,rows,requests,selected,returned,heat()-h0,trace.ReadAts.Load(),wall)
    release();must(s.Close())
   }
  }
 }
}
