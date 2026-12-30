package main
import("bytes";"encoding/hex";"encoding/json";"os";"testing";"reflect";"fmt";"crypto/sha256";"time")
func TestCompositeCompactCodec4174(t *testing.T){
 var cohorts []struct{Name string;Files []struct{Name,SHA string;Size int64;Component []struct{Offset,Size int64;SHA string}}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4173/out/partition.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&cohorts);e!=nil{t.Fatal(e)}
 var n,legacy,compact int;var srcBytes int64;start:=time.Now()
 for _,c:=range cohorts{for _,f:=range c.Files{
  m:=CompositeByteManifest{Version:1};idx:=map[string]int{}
  for _,q:=range f.Component{k,ok:=idx[q.SHA];if !ok{h,e:=hex.DecodeString(q.SHA);if e!=nil||len(h)!=32{t.Fatal(q.SHA)};var d [32]byte;copy(d[:],h);k=len(m.Sources);idx[q.SHA]=k;m.Sources=append(m.Sources,CompositeByteSource{Kind:"raw",Path:"/part-"+q.SHA,Size:q.Size,SHA:d})};m.Spans=append(m.Spans,CompositeByteSpan{Source:k,Length:q.Size});srcBytes+=q.Size}
  b,e:=EncodeCompositeByteManifest(m);if e!=nil{t.Fatal(e)};j,e:=json.Marshal(m);if e!=nil{t.Fatal(e)}
  lim:=CompositeByteLimits{Sources:10000,Spans:10000}
  for _,a:=range [][]byte{b,j}{v,e:=decodeCompositeByteManifest(a,lim);if e!=nil||!reflect.DeepEqual(v,m){t.Fatal("exact",f.Name,e)}}
  again,e:=EncodeCompositeByteManifest(m);if e!=nil||!bytes.Equal(again,b){t.Fatal("deterministic")}
  legacy+=len(j);compact+=len(b);n++
 }}
 t.Logf("actual 40 source layouts=%d sourceBytes=%d legacy=%d compact=%d elapsedNS=%d",n,srcBytes,legacy,compact,time.Since(start).Nanoseconds())
 h:=sha256.Sum256([]byte("source"));m:=CompositeByteManifest{Version:1,Sources:[]CompositeByteSource{{Kind:"fasta",Path:"/π",Size:1<<40,SHA:h,LayoutSHA:h}},Spans:[]CompositeByteSpan{{Source:0,Offset:1<<39,Length:1}}}
 b,e:=EncodeCompositeByteManifest(m);if e!=nil{t.Fatal(e)};lim:=CompositeByteLimits{Sources:1,Spans:1};v,e:=decodeCompositeByteManifest(b,lim);if e!=nil||!reflect.DeepEqual(v,m){t.Fatal("wide FASTA",e)}
 for i:=4;i<len(b);i++{if _,e=decodeCompositeByteManifest(b[:i],lim);e==nil{t.Fatal("truncated accepted",i)}}
 for i,q:=range [][]byte{append(append([]byte{},b...),0),append([]byte("CBL1"),0x81,0,1),[]byte("CBL1\x01\x01\x02"),[]byte("CBL1\xff\xff\xff\xff\xff\xff\xff\xff\xff\x02")}{if _,e=decodeCompositeByteManifest(q,lim);e==nil{t.Fatal("malformed",i)}}
 if _,e=decodeCompositeByteManifest(b,CompositeByteLimits{Sources:0,Spans:1});e==nil{t.Fatal("cap")}
 fmt.Sprint(v)
}
