package main
import(
 "bytes"
 "compress/gzip"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "testing"
)
type ma2533Row struct{
 Status int `json:"status"`
 Body json.RawMessage `json:"body"`
 Roster int `json:"roster,omitempty"`
}
type ma2533Envelope struct{
 Version int `json:"version"`
 Items []ma2533Row `json:"items"`
 Rosters []json.RawMessage `json:"rosters"`
}
func ma2533Compact(raw []byte)([]byte,int,error){
 var old nativeBatchEnvelope[nativeBatchItem]
 if e:=json.Unmarshal(raw,&old);e!=nil{return nil,0,e}
 x:=ma2533Envelope{Version:old.Version,Items:make([]ma2533Row,len(old.Items))}
 indices:=map[string]int{} // exact encoded roster, not merely object digest
 for i,it:=range old.Items{
  x.Items[i].Status,x.Items[i].Body=it.Status,it.Body
  if it.Status!=200{continue}
  var d syncObjectDescriptor
  if e:=json.Unmarshal(it.Body,&d);e!=nil{return nil,0,e}
  roster,e:=json.Marshal(d.Chunks);if e!=nil{return nil,0,e}
  idx,ok:=indices[string(roster)]
  if !ok{idx=len(x.Rosters)+1;indices[string(roster)]=idx;x.Rosters=append(x.Rosters,roster)}
  d.Chunks=nil
  x.Items[i].Roster=idx
  x.Items[i].Body,e=json.Marshal(d);if e!=nil{return nil,0,e}
 }
 z,e:=json.Marshal(x)
 return z,len(x.Rosters),e
}
func ma2533Expand(raw []byte)([]byte,error){
 var ready ma2533Envelope
 if e:=json.Unmarshal(raw,&ready);e!=nil{return nil,e}
 x:=nativeBatchEnvelope[nativeBatchItem]{Version:ready.Version,Items:make([]nativeBatchItem,len(ready.Items))}
 for i,it:=range ready.Items{
  x.Items[i].Status,x.Items[i].Body=it.Status,it.Body
  if it.Roster==0{continue}
  if it.Status!=200||it.Roster<1||it.Roster>len(ready.Rosters){return nil,fmt.Errorf("invalid roster")}
  var d syncObjectDescriptor
  if e:=json.Unmarshal(it.Body,&d);e!=nil{return nil,e}
  if e:=json.Unmarshal(ready.Rosters[it.Roster-1],&d.Chunks);e!=nil{return nil,e}
  var e error
  x.Items[i].Body,e=json.Marshal(d);if e!=nil{return nil,e}
 }
 return json.Marshal(x)
}
func ma2533Gzip(raw []byte,level int)([]byte,error){
 var b bytes.Buffer
 z,e:=gzip.NewWriterLevel(&b,level);if e!=nil{return nil,e}
 if _,e=z.Write(raw);e!=nil{return nil,e}
 if e=z.Close();e!=nil{return nil,e}
 return b.Bytes(),nil
}
func TestMA2533GenuineEnvelopes(t *testing.T){
 root:=os.Getenv("MA2533_CORPUS")
 curl,e:=os.ReadFile(filepath.Join(root,"curl-8.24.0.tar.gz"));mustOK(t,e)
 cmake,e:=os.ReadFile(filepath.Join(root,"cmake-4.3.6.tar.gz"));mustOK(t,e)
 inflate,e:=gzip.NewReader(bytes.NewReader(cmake));mustOK(t,e)
 wide,e:=io.ReadAll(io.LimitReader(inflate,128<<20));mustOK(t,e);mustOK(t,inflate.Close())
 if len(wide)>=128<<20{t.Fatal("raw archive exceeds fixture cap")}
 for _,lane:=range []struct{name string;n int;body []byte;distinct bool}{
  {"curl",24,curl,false},{"cmake",24,cmake,false},{"wide-raw",4,wide,false},{"distinct-small",128,nil,true},
 }{
  t.Run(lane.name,func(t *testing.T){
   p:=newDF86Peer(t,"b")
   items:=make([]nativeBatchObject,0,lane.n+2)
   for i:=range lane.n{
    key:=fmt.Sprintf("release/%03d <%s>",i,lane.name)
    var body=lane.body
    if lane.distinct{body=genRandomBytes(int64(9000+i),5000+i)}
    _,e:=p.srv.store.PutObject("b",key,body,"application/octet-stream",map[string]string{"fixture":lane.name});mustOK(t,e)
    items=append(items,nativeBatchObject{Bucket:"b",Key:key})
   }
   items=append(items,nativeBatchObject{Bucket:"b",Key:"missing"},nativeBatchObject{Bucket:"b",Key:""})
   request,e:=json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version:nativeBatchVersion,Items:items});mustOK(t,e)
   cfg:=p.cfg()
   res,raw,e:=cfg.signAndDoLimit(context.Background(),http.MethodPost,nativeBatchDescribe,request,map[string]string{"Content-Type":"application/json"},maxNativeBatchBytes);mustOK(t,e)
   if res.StatusCode!=200{t.Fatal(res.StatusCode)}
   stock,e:=ma2533Gzip(raw,3);mustOK(t,e)
   table,unique,e:=ma2533Compact(raw);mustOK(t,e)
   plain,e:=ma2533Expand(table);mustOK(t,e)
   if !bytes.Equal(plain,raw){t.Fatal("table expansion differs from signed full JSON")}
   tableGzip,e:=ma2533Gzip(table,3);mustOK(t,e)
   for _,x:=range []struct{body,want []byte}{{stock,raw},{tableGzip,table}}{
    z,e:=gzip.NewReader(bytes.NewReader(x.body));mustOK(t,e)
    b,e:=io.ReadAll(io.LimitReader(z,maxNativeBatchBytes+1));mustOK(t,e);mustOK(t,z.Close())
    if !bytes.Equal(b,x.want){t.Fatal("gzip decode differs")}
   }
   if (lane.distinct&&unique!=lane.n)||(!lane.distinct&&unique!=1){t.Fatal("roster fixture differs",unique)}
   t.Logf("MA2533 lane=%s keys=%d unique=%d wire=%d gzip=%d table=%d table_gzip=%d",lane.name,lane.n,unique,len(raw),len(stock),len(table),len(tableGzip))
   for i,body:=range [][]byte{raw,table}{
    var output bytes.Buffer
    z,e:=gzip.NewWriterLevel(&output,3);mustOK(t,e)
    for rep:=range 3{
     b:=testing.Benchmark(func(b *testing.B){for b.Loop(){
      output.Reset();z.Reset(&output);if _,e:=z.Write(body);e!=nil{b.Fatal(e)};if e:=z.Close();e!=nil{b.Fatal(e)}
     }})
     t.Logf("MA2533 cpu lane=%s kind=%d rep=%d ns=%d alloc=%d",lane.name,i,rep,b.NsPerOp(),b.AllocedBytesPerOp())
    }
   }
  })
 }
}
