package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "testing"
 "time"
)
type taggedFile1029 struct{File,SHA256 string; Length int}
type taggedGeo1029 struct{Source,SHA256 string;Length int; Keys [][2]int; Streams []taggedFile1029}
func taggedRecipe1029(src []byte, group bool, keys [][2]int, streams [][]byte)([]compactCandidate,map[[32]byte][]byte,[32]byte){
 set:=&buildSet{};index:=map[[32]byte]bool{};data:=map[[32]byte][]byte{};var batch []compactCandidate
 add:=func(sum [32]byte,b []byte){if _,ok:=data[sum];!ok{data[sum]=b;batch=append(batch,compactCandidate{sum:sum,size:int64(len(b))})}}
 head:=[]byte("ZT1029");if group{head=append(head,1)}else{head=append(head,0)}
 sum:=sha256.Sum256(src);head=append(head,sum[:]...);head=binary.AppendUvarint(head,uint64(len(src)))
 head=binary.AppendUvarint(head,uint64(len(keys)));for _,k:=range keys{head=binary.LittleEndian.AppendUint16(head,uint16(k[0]));head=binary.AppendUvarint(head,uint64(k[1]))}
 head=binary.AppendUvarint(head,uint64(len(streams)))
 for _,b:=range streams{
  id:=sha256.Sum256(b);head=append(head,id[:]...)
  if index[id]{continue};index[id]=true
  o,at:=buildCut(id,b,"");set.outputs=append(set.outputs,*o)
  for _,x:=range at{add(x.sum,b[x.off:x.off+x.n])}
 }
 head=append(head,set.encode()...);root:=sha256.Sum256(head);add(root,head)
 return batch,data,root
}
func taggedUnpack1029(root [32]byte, data map[[32]byte][]byte)([]byte,error){
 recipe:=data[root];if len(recipe)<39||string(recipe[:6])!="ZT1029"||sha256.Sum256(recipe)!=root{return nil,fmt.Errorf("recipe identity")}
 mode:=recipe[6];want:=[32]byte(recipe[7:39]);r:=ftReader{b:recipe[39:]}
 size:=int(r.uint(32<<20));nk:=int(r.uint(1<<16));keys:=make([][2]int,nk)
 for i:=range keys{p:=r.take(2);if len(p)!=2{return nil,fmt.Errorf("key")};keys[i]=[2]int{int(binary.LittleEndian.Uint16(p)),int(r.uint(65533))}}
 n:=int(r.uint(uint64(nk+2)));ids:=make([][32]byte,n);for i:=range ids{copy(ids[i][:],r.take(32))}
 if r.bad{return nil,fmt.Errorf("recipe layout")};set,e:=parseBuildSet(r.b);if e!=nil{return nil,e}
 outmap:=map[[32]byte][]byte{}
 for _,o:=range set.outputs{
  var b []byte
  if o.how==buildInline{b=bytes.Clone(o.data)}else if o.how==buildChunks{
   for _,p:=range o.pieces{if p.sum==([32]byte{}){b=append(b,make([]byte,p.n)...);continue};d:=data[p.sum];if int64(len(d))!=p.clen||p.off<0||p.n<0||p.off+p.n>int64(len(d)){return nil,fmt.Errorf("piece size")};b=append(b,d[p.off:p.off+p.n]...)}
  }else{return nil,fmt.Errorf("unsupported recipe")}
  if int64(len(b))!=o.size||sha256.Sum256(b)!=o.id{return nil,fmt.Errorf("source stream proof")};outmap[o.id]=b
 }
 streams:=make([][]byte,n);for i,id:=range ids{b,ok:=outmap[id];if !ok{return nil,fmt.Errorf("stream missing")};streams[i]=b}
 var out []byte
 if mode==0&&n==1&&nk==0{out=streams[0]}else if mode==1&&n==nk+2{
  order:=ftReader{b:streams[1]};raw:=streams[0];at:=make([]int,nk);out=make([]byte,0,size)
  for len(order.b)>0&&!order.bad{
   op:=int(order.uint(uint64(nk)))
   if op==0{sz:=int(order.uint(uint64(len(raw))));if order.bad||sz>size-len(out){return nil,fmt.Errorf("raw span")};out=append(out,raw[:sz]...);raw=raw[sz:];continue}
   j:=op-1;if j<0||j>=nk{return nil,fmt.Errorf("stream selector")};k:=keys[j];payload:=streams[j+2];if k[1]>len(payload)-at[j]||k[1]+5>size-len(out){return nil,fmt.Errorf("stream span")}
   out=binary.LittleEndian.AppendUint16(out,uint16(k[1]+2));out=append(out,'D');out=binary.LittleEndian.AppendUint16(out,uint16(k[0]));out=append(out,payload[at[j]:at[j]+k[1]]...);at[j]+=k[1]
  }
  if order.bad||len(raw)!=0{return nil,fmt.Errorf("unconsumed recipe")};for i,n:=range at{if n!=len(streams[i+2]){return nil,fmt.Errorf("unconsumed group")}}
 }else{return nil,fmt.Errorf("recipe mode")}
 if len(out)!=size||sha256.Sum256(out)!=want{return nil,fmt.Errorf("whole identity")};return out,nil
}
func TestBacklogTagged1029(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1029_ROOT")
 g,e:=os.ReadFile(filepath.Join(root,"tagged1029-native-study","geometry.json"));if e!=nil{t.Fatal(e)};var rows []taggedGeo1029;if e=json.Unmarshal(g,&rows);e!=nil{t.Fatal(e)}
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 for _,r:=range rows{
  original,e:=os.ReadFile(filepath.Join(root,"tagged1027-study","corpus",r.Source));if e!=nil||len(original)!=r.Length||fmt.Sprintf("%x",sha256.Sum256(original))!=r.SHA256{t.Fatal("source proof",e)}
  var groups [][]byte
  for _,f:=range r.Streams{b,e:=os.ReadFile(filepath.Join(root,"tagged1029-native-study","streams",f.File));if e!=nil||len(b)!=f.Length||fmt.Sprintf("%x",sha256.Sum256(b))!=f.SHA256{t.Fatal("group proof",e)};groups=append(groups,b)}
  for trial:=0;trial<2;trial++{for k:=0;k<4;k++{
   arm:=(k+trial)%4;grouped,reference:=arm>=2,arm%2==1;stream,keys:=[][]byte{original},[][2]int(nil);if grouped{stream,keys=groups,r.Keys}
   st:=time.Now();batch,data,id:=taggedRecipe1029(original,grouped,keys,stream);recipeNs:=time.Since(st);rootSize:=len(data[id])
   comp:=newPackCompressor();comp.noRef=!reference
   st=time.Now();p,entries,e:=s.stagePack(tierWarm,batch,func(x [32]byte)([]byte,error){if b,ok:=data[x];ok{return b,nil};return nil,fmt.Errorf("missing input")},func(_ compactCandidate,e error)error{return e},comp);stage:=time.Since(st);if e!=nil{t.Fatal(e)}
   fi,e:=os.Stat(p);if e!=nil{t.Fatal(e)};records:=map[[32]byte][]byte{}
   st=time.Now();_,verified,e:=verifyPackFileWhile(p,func(ent packEntry,b,raw []byte)bool{if want,ok:=data[ent.sha];ok{if !bytes.Equal(want,b){t.Error("record exact");return false};records[ent.sha]=bytes.Clone(b)};return true});verify:=time.Since(st)
   if e!=nil||len(verified)!=len(entries)||len(records)!=len(data){t.Fatal("native pack proof",e,len(records),len(data))}
   st=time.Now();body,e:=taggedUnpack1029(id,records);restore:=time.Since(st);if e!=nil||!bytes.Equal(body,original){t.Fatal("exact source restore",e)}
   t.Logf("tagged1029 fixture=%s trial=%d grouped=%t native_ref=%t original=%d pack_incl_root_pointer=%d root_bytes=%d data_records=%d pack_records=%d recipe_ns=%d stage_ns=%d verify_ns=%d restore_ns=%d",r.Source,trial,grouped,reference,len(original),fi.Size()+32,rootSize,len(data),len(entries),recipeNs.Nanoseconds(),stage.Nanoseconds(),verify.Nanoseconds(),restore.Nanoseconds())
   if e=os.Remove(p);e!=nil{t.Fatal(e)}
  }}
 }
}
