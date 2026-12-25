package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "sort"
 "fmt"
 "os"
 "path/filepath"
 "testing"
 "time"
)
type ep1032 struct{Offset,Length int;SHA256 string;Keys [][2]int;Streams []taggedFile1029}
type geo1032 struct{Source,SHA256 string;Length,Cap int;Epochs []ep1032}
func set1032(id [32]byte,records map[[32]byte][]byte)(*buildSet,error){
 b:=records[id];if len(b)<39||string(b[:6])!="ZT1029"||sha256.Sum256(b)!=id{return nil,fmt.Errorf("recipe")}
 r:=ftReader{b:b[39:]};r.uint(32<<20);n:=int(r.uint(1<<16));for range n{r.take(2);r.uint(65533)};n=int(r.uint(uint64(n+2)));r.take(n*32);if r.bad{return nil,fmt.Errorf("recipe descriptor")};return parseBuildSet(r.b)
}
type rec1032 struct{packEntry;body []byte}
func TestBacklogTaggedEpoch1032(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1032_ROOT");g,e:=os.ReadFile(filepath.Join(root,"taggedepoch1032-study","geometry.json"));if e!=nil{t.Fatal(e)}
 var rows []geo1032;if e=json.Unmarshal(g,&rows);e!=nil{t.Fatal(e)}
 // Include an actual original-layout control per source.
 var controls []geo1032
 for _,r:=range rows{if r.Cap==r.Length{q:=r;q.Cap=0;q.Epochs=nil;controls=append(controls,q)}}
 rows=append(rows,controls...)
 for _,r:=range rows{t.Run(fmt.Sprintf("%s-%d",r.Source,r.Cap),func(t *testing.T){
  original,e:=os.ReadFile(filepath.Join(root,"tagged1027-study","corpus",r.Source));if e!=nil||len(original)!=r.Length||fmt.Sprintf("%x",sha256.Sum256(original))!=r.SHA256{t.Fatal("source identity",e)}
  s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
  var batch []compactCandidate;data:=map[[32]byte][]byte{}
  add:=func(id [32]byte,b []byte){if _,ok:=data[id];!ok{data[id]=b;batch=append(batch,compactCandidate{sum:id,size:int64(len(b))})}}
  top:=[]byte("ZE1032");sum:=sha256.Sum256(original);top=append(top,sum[:]...);top=binary.AppendUvarint(top,uint64(len(original)))
  var single [32]byte
  if r.Cap==0{_,x,id:=taggedRecipe1029(original,false,nil,[][]byte{original});single=id;for k,b:=range x{add(k,b)};top=binary.AppendUvarint(top,1);top=binary.AppendUvarint(top,uint64(len(original)));top=append(top,id[:]...)}else{
   top=binary.AppendUvarint(top,uint64(len(r.Epochs)));at:=0
   for _,ep:=range r.Epochs{
    if ep.Offset!=at||ep.Length<=0||ep.Length>len(original)-at||fmt.Sprintf("%x",sha256.Sum256(original[at:at+ep.Length]))!=ep.SHA256{t.Fatal("epoch layout")}
    var stream [][]byte;for _,f:=range ep.Streams{b,e:=os.ReadFile(filepath.Join(root,"taggedepoch1032-study","streams",f.File));if e!=nil||len(b)!=f.Length||fmt.Sprintf("%x",sha256.Sum256(b))!=f.SHA256{t.Fatal("stream proof",e)};stream=append(stream,b)}
    _,x,id:=taggedRecipe1029(original[at:at+ep.Length],true,ep.Keys,stream);for k,b:=range x{add(k,b)}
    top=binary.AppendUvarint(top,uint64(ep.Length));top=append(top,id[:]...);at+=ep.Length
   }
   if at!=len(original){t.Fatal("epoch coverage")}
  }
  topid:=sha256.Sum256(top);add(topid,top)
  sort.Slice(batch,func(i,j int)bool{return bytes.Compare(batch[i].sum[:],batch[j].sum[:])<0});comp:=newPackCompressor();comp.noRef=true;comp.noAutoPreset=true
  start:=time.Now();path,entries,e:=s.stagePack(tierWarm,batch,func(k [32]byte)([]byte,error){b,ok:=data[k];if !ok{return nil,fmt.Errorf("input missing")};return b,nil},func(_ compactCandidate,e error)error{return e},comp);stage:=time.Since(start);if e!=nil{t.Fatal(e)}
  fi,e:=os.Stat(path);if e!=nil{t.Fatal(e)}
  verified:=map[[32]byte]rec1032{}
  _,_,e=verifyPackFileWhile(path,func(x packEntry,b,stored []byte)bool{if orig,ok:=data[x.sha];!ok||!bytes.Equal(orig,b){t.Error("native exact pack record");return false};verified[x.sha]=rec1032{x,bytes.Clone(b)};return true})
  if e!=nil||len(verified)!=len(data)||len(entries)!=len(data){t.Fatal("native full proof",e,len(verified),len(data))}
  // Access accounting uses complete already-proved stored records, not disk I/O.
  restore:=func(lo,hi int)([]byte,int64,int,error){
   touched:=map[[32]byte]bool{};var charge int64
   get:=func(id [32]byte)([]byte,error){x,ok:=verified[id];if !ok{return nil,fmt.Errorf("missing verified record")};if !touched[id]{touched[id]=true;charge+=int64(x.stored)+x.recHdr()+packIndexEntrySize};return x.body,nil}
   tp,e:=get(topid);if e!=nil||len(tp)<38||sha256.Sum256(tp)!=topid||string(tp[:6])!="ZE1032"{return nil,0,0,fmt.Errorf("top proof")}
   rr:=ftReader{b:tp[38:]};total:=int(rr.uint(32<<20));n:=int(rr.uint(1<<16));if total!=len(original){return nil,0,0,fmt.Errorf("top length")}
   var out []byte;at:=0
   for range n{
    l:=int(rr.uint(32<<20));var id [32]byte;copy(id[:],rr.take(32))
    if rr.bad||l<=0||l>total-at{return nil,0,0,fmt.Errorf("top epoch")}
    a,z:=max(lo,at),min(hi,at+l);if a>=z{at+=l;continue}
    rp,e:=get(id);if e!=nil{return nil,0,0,e};sub:=map[[32]byte][]byte{id:rp};set,e:=set1032(id,sub);if e!=nil{return nil,0,0,e}
    if r.Cap==0{
     if id!=single||len(set.outputs)!=1{return nil,0,0,fmt.Errorf("ordinary recipe")}
     o:=set.outputs[0];pos:=0
     if o.how==buildInline{out=append(out,o.data[a:z]...)}else{for _,p:=range o.pieces{end:=pos+int(p.n);x,y:=max(a,pos),min(z,end);if x<y{if p.sum==([32]byte{}){out=append(out,make([]byte,y-x)...)}else{body,e:=get(p.sum);if e!=nil{return nil,0,0,e};from:=int(p.off)+x-pos;out=append(out,body[from:from+y-x]...)}};pos=end}}
    }else{
     for _,o:=range set.outputs{for _,p:=range o.pieces{if p.sum==([32]byte{}){continue};b,e:=get(p.sum);if e!=nil{return nil,0,0,e};sub[p.sum]=b}}
     body,e:=taggedUnpack1029(id,sub);if e!=nil{return nil,0,0,e};out=append(out,body[a-at:z-at]...)
    }
    at+=l
   }
   if rr.bad||len(rr.b)!=0||at!=total||len(out)!=hi-lo{return nil,0,0,fmt.Errorf("complete range")}
   return out,charge,len(touched),nil
  }
  whole,_,_,e:=restore(0,len(original));if e!=nil||!bytes.Equal(whole,original)||sha256.Sum256(whole)!=sum{t.Fatal("whole reconstruction",e)}
  t.Logf("epoch1032 fixture=%s cap=%d epochs=%d pack=%d records=%d stage_ns=%d",r.Source,r.Cap,max(1,len(r.Epochs)),fi.Size()+32,len(entries),stage.Nanoseconds())
  for _,n:=range []int{4096,65536,1048576}{
   n=min(n,len(original));for k:=0;k<6;k++{lo:=k*(len(original)-n)/5;st:=time.Now();got,cost,records,e:=restore(lo,lo+n);elapsed:=time.Since(st);if e!=nil||!bytes.Equal(got,original[lo:lo+n]){t.Fatal("exact selected range",e)};t.Logf("epoch1032 range fixture=%s cap=%d bytes=%d placement=%d needed_stored=%d needed_records=%d restore_ns=%d",r.Source,r.Cap,n,k,cost,records,elapsed.Nanoseconds())}
  }
  if e=os.Remove(path);e!=nil{t.Fatal(e)}
 })}
}
