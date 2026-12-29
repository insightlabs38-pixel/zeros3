package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
type checkpoint3779 struct{Seed,Cut,Bytes int;SHA string `json:"sha256"`;Tensors map[string]string}
func xor3779(dst,src []byte){for i,x:=range src{dst[i]^=x}}
func TestBacklogNativeCheckpointParityCapture3779(t *testing.T){
 base:="/workspace/scratch/59970b1bf780/zs-training3490-a"
 receipt,e:=os.ReadFile("/tmp/zs-resume/studies/3490/out/producer.json");if e!=nil{t.Fatal(e)}
 var pins []checkpoint3779;if e=json.Unmarshal(receipt,&pins);e!=nil{t.Fatal(e)}
 for _,seed:=range []int{17,43,91}{for _,page:=range []int{4096,16384}{t.Run(fmt.Sprintf("%d-%d",seed,page),func(t *testing.T){
  must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
  s,e:=OpenStore(t.TempDir());must(e);defer func(){if s!=nil{s.Close()}}()
  series:=newUUIDv7();width:=8
  var old map[string][]byte;var oldRoots map[string]*VolumeRoot
  var captures []*CaptureResult
  var expected []map[string][]byte
  var hashes []string
  for _,cut:=range []int{4,5}{
   var pin checkpoint3779;for _,x:=range pins{if x.Seed==seed&&x.Cut==cut{pin=x}}
   input,e:=os.ReadFile(filepath.Join(base,fmt.Sprintf("%d-%d",seed,cut),"state.safetensors"));must(e)
   if pin.Bytes!=len(input)||fmt.Sprintf("%x",sha256.Sum256(input))!=pin.SHA{t.Fatal("actual producer identity")}
   hlen:=int(binary.LittleEndian.Uint64(input))+8;header,payload:=input[:hlen],input[hlen:]
   var tensors map[string]json.RawMessage;must(json.Unmarshal(header[8:],&tensors))
   for name,raw:=range tensors{if name=="__metadata__"{continue};var v struct{Offsets [2]int `json:"data_offsets"`};must(json.Unmarshal(raw,&v));if fmt.Sprintf("%x",sha256.Sum256(payload[v.Offsets[0]:v.Offsets[1]]))!=pin.Tensors[name]{t.Fatal("tensor SHA",name)}}
   pages:=(len(payload)+page-1)/page;groups:=(pages+width-1)/width
   primary:=make([]byte,groups*page);secondary:=make([]byte,page)
   for i:=0;i<pages;i++{p:=payload[i*page:min(len(payload),(i+1)*page)];xor3779(primary[(i/width)*page:(i/width+1)*page],p)}
   for i:=0;i<groups;i++{xor3779(secondary,primary[i*page:(i+1)*page])}
   if old!=nil {
    // Actual old data must not be accepted against at least one newly
    // generated primary group; individual root identities alone don't
    // establish that they belong to the same producer cut.
    different:=0
    for g:=0;g<groups;g++{if !bytes.Equal(old["primary"][g*page:(g+1)*page],primary[g*page:(g+1)*page]){different++}}
    if different==0{t.Fatal("expected actual changed primary coverage")}
    t.Logf("mixed-cut primary mismatch groups=%d/%d",different,groups)
   }
   values:=map[string][]byte{"header":header,"payload":payload,"primary":primary,"secondary":secondary}
   roots:=map[string]*VolumeRoot{};var members []CaptureMember;var changed int
   for _,name:=range []string{"header","payload","primary","secondary"}{
    b:=values[name];var w *VolumeWriter
    if oldRoots==nil{w,e=s.volumeCreateWriter(int64(len(b)),VolumeGeometry{Block:page});must(e)}else{pr:=oldRoots[name];fork,e:=s.VolumeFork(pr.Volume,pr.Gen);must(e);w,e=s.VolumeOpenWriter(fork.Volume,fork.Gen);must(e);must(w.Resize(int64(len(b))))}
    for off:=0;off<len(b);off+=page{end:=min(off+page,len(b));if old!=nil&&end<=len(old[name])&&bytes.Equal(b[off:end],old[name][off:end]){continue};n,e:=w.WriteAt(b[off:end],int64(off));must(e);if n!=end-off{t.Fatal("short write")};changed+=n}
    root,e:=w.Commit();must(e);must(w.Close());roots[name]=root;members=append(members,CaptureMember{Name:name,Kind:"volume",ID:root.Volume})
   }
   cap,e:=s.CaptureTake(CaptureRequest{Version:captureVersion,Series:series,Operation:newUUIDv7(),New:cut==4,Name:"optimizer-cuts",Declared:pin.SHA,Members:members},nil);must(e)
   captures=append(captures,cap);expected=append(expected,values);hashes=append(hashes,pin.SHA);old,oldRoots=values,roots
   t.Logf("cut=%d seed=%d page=%d payload=%d primary=%d secondary=%d changed=%d",cut,seed,page,len(payload),len(primary),len(secondary),changed)
  }
  verify:=func(){
   for ci,c:=range captures{
    q,e:=s.CaptureVerify(series,c.Generation);must(e);if q.Commitment!=c.Commitment||q.Declared!=hashes[ci]||len(q.Members)!=4{t.Fatal("capture identity")}
    got:=map[string][]byte{}
    for _,m:=range q.Members{r,e:=s.VolumeOpenReader(m.ID,m.Generation);must(e);b,e:=io.ReadAll(io.NewSectionReader(r,0,r.Size()));must(e);must(r.Close());if !bytes.Equal(b,expected[ci][m.Name]){t.Fatal("physical body",m.Name)};got[m.Name]=b}
    payload:=got["payload"];pages:=(len(payload)+page-1)/page;groups:=len(got["primary"])/page
    for lose:=0;lose<pages;lose++{
     group:=lose/width;parity:=bytes.Clone(got["primary"][group*page:(group+1)*page])
     // Simulated unavailable primary: reconstruct from separately captured
     // secondary plus every other primary. No actual device-loss claim.
     fromSecond:=bytes.Clone(got["secondary"]);for g:=0;g<groups;g++{if g!=group{xor3779(fromSecond,got["primary"][g*page:(g+1)*page])}}
     if !bytes.Equal(parity,fromSecond){t.Fatal("second tier")}
     for j:=group*width;j<min(pages,(group+1)*width);j++{if j!=lose{xor3779(parity,payload[j*page:min(len(payload),(j+1)*page)])}}
     n:=min(page,len(payload)-lose*page)
     if !bytes.Equal(parity[:n],expected[ci]["payload"][lose*page:lose*page+n]){t.Fatal("independent selected page")}
     restored:=bytes.Clone(payload);copy(restored[lose*page:],parity[:n]);h:=sha256.New();h.Write(got["header"]);h.Write(restored);if fmt.Sprintf("%x",h.Sum(nil))!=hashes[ci]{t.Fatal("complete recovered optimizer cut")}
    }
    t.Logf("exact captured cut %d simulated page/primary omissions=%d native reopen",ci,pages)
   }
  }
  verify();z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
  root:=s.root;must(s.Close());s=nil;s,e=OpenStore(root);must(e);verify()
 })}}
}
