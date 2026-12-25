package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "testing"
 "time"
)
type segGeo1043 struct{streams [][]byte;traces,min,max,format int}
func segSplit1043(b []byte, oracleSamples, oracleTraces int)(segGeo1043,bool){
 var g segGeo1043;if len(b)<3600{return g,false}
 rev:=binary.BigEndian.Uint16(b[3500:3502]);if rev>0x100{return g,false}
 format:=int(binary.BigEndian.Uint16(b[3224:3226]));widths:=map[int]int{1:4,2:4,3:2,4:4,5:4,6:8,7:3,8:1};w:=widths[format];if w==0{return g,false}
 extended:=int(int16(binary.BigEndian.Uint16(b[3504:3506])));if extended<0||extended>(len(b)-3600)/3200{return g,false}
 off:=3600+3200*extended;prefix:=bytes.Clone(b[:off]);var headers,samples,order []byte
 declared:=int(binary.BigEndian.Uint16(b[3220:3222]));if declared!=oracleSamples || oracleTraces<=0 || len(b)-off!=oracleTraces*(240+declared*w){return g,false}
 for off<len(b){
  if len(b)-off<240{return segGeo1043{},false};n:=declared; // independent pinned fixture geometry; trace header stays opaque.
  if n<=0||n>(len(b)-off-240)/w{return segGeo1043{},false}
  l:=n*w;headers=append(headers,b[off:off+240]...);samples=append(samples,b[off+240:off+240+l]...);order=binary.AppendUvarint(order,uint64(l));off+=240+l
  if g.traces==0{g.min,g.max=l+240,l+240}else{g.min=min(g.min,l+240);g.max=max(g.max,l+240)};g.traces++
 }
 if g.traces==0{return segGeo1043{},false};g.format=format;g.streams=[][]byte{prefix,headers,samples,order};return g,true
}
func segRecipe1043(src []byte,ss [][]byte)([32]byte,[]compactCandidate,map[[32]byte][]byte){
 set:=&buildSet{};index:=map[[32]byte]bool{};data:=map[[32]byte][]byte{};var batch []compactCandidate
 add:=func(id [32]byte,b []byte){if _,ok:=data[id];!ok{data[id]=b;batch=append(batch,compactCandidate{sum:id,size:int64(len(b))})}}
 top:=[]byte("ZS1043");sum:=sha256.Sum256(src);top=append(top,sum[:]...);top=binary.AppendUvarint(top,uint64(len(src)));top=binary.AppendUvarint(top,uint64(len(ss)))
 for _,b:=range ss{id:=sha256.Sum256(b);top=append(top,id[:]...);if index[id]{continue};index[id]=true;o,at:=buildCut(id,b,"");set.outputs=append(set.outputs,*o);for _,c:=range at{add(c.sum,b[c.off:c.off+c.n])}}
 top=append(top,set.encode()...);id:=sha256.Sum256(top);add(id,top);sort.Slice(batch,func(i,j int)bool{return bytes.Compare(batch[i].sum[:],batch[j].sum[:])<0});return id,batch,data
}
func segRestore1043(root [32]byte, data map[[32]byte][]byte)([]byte,error){
 b:=data[root];if len(b)<38||string(b[:6])!="ZS1043"||sha256.Sum256(b)!=root{return nil,fmt.Errorf("directory identity")}
 want:=[32]byte(b[6:38]);r:=ftReader{b:b[38:]};n:=int(r.uint(32<<20));nf:=int(r.uint(4));ids:=make([][32]byte,nf);for i:=range ids{copy(ids[i][:],r.take(32))};if r.bad{return nil,fmt.Errorf("directory")}
 set,e:=parseBuildSet(r.b);if e!=nil{return nil,e};ss:=map[[32]byte][]byte{}
 for _,o:=range set.outputs{
  var x []byte
  switch o.how{case buildInline:x=bytes.Clone(o.data);case buildChunks:for _,p:=range o.pieces{if p.sum==([32]byte{}){x=append(x,make([]byte,p.n)...);continue};d:=data[p.sum];if int64(len(d))!=p.clen||p.off+p.n>int64(len(d)){return nil,fmt.Errorf("piece")};x=append(x,d[p.off:p.off+p.n]...)};default:return nil,fmt.Errorf("output kind")}
  if int64(len(x))!=o.size||sha256.Sum256(x)!=o.id{return nil,fmt.Errorf("stream digest")};ss[o.id]=x
 }
 streams:=make([][]byte,nf);for i,id:=range ids{x,ok:=ss[id];if !ok{return nil,fmt.Errorf("stream missing")};streams[i]=x}
 var out []byte
 if nf==1{out=streams[0]}else if nf==4{
  out=append(make([]byte,0,n),streams[0]...);h,s:=streams[1],streams[2];order:=ftReader{b:streams[3]}
  for len(order.b)>0&&!order.bad{l:=int(order.uint(uint64(len(s))));if order.bad||len(h)<240||l<=0||len(out)+240+l>n{return nil,fmt.Errorf("trace length")};out=append(out,h[:240]...);h=h[240:];out=append(out,s[:l]...);s=s[l:]}
  if order.bad||len(h)!=0||len(s)!=0{return nil,fmt.Errorf("tail mismatch")}
 }else{return nil,fmt.Errorf("layout")}
 if len(out)!=n||sha256.Sum256(out)!=want{return nil,fmt.Errorf("whole identity")};return out,nil
}
func TestBacklogSegy1043(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1043_ROOT");files,e:=filepath.Glob(filepath.Join(root,"segy1043-study","corpus","*"));if e!=nil||len(files)<2{t.Fatal("source files",e,len(files))}
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 selected:=0
 for _,f:=range files{
  src,e:=os.ReadFile(f);if e!=nil{t.Fatal(e)}
  oracle:=map[string][2]int{"f3.sgy":{75,414},"long.sgy":{60000,3},"viking_small.segy":{600,480}}[filepath.Base(f)];geo,ok:=segSplit1043(src,oracle[0],oracle[1]);if !ok{t.Logf("segy1043 refused geometry fixture=%s size=%d",filepath.Base(f),len(src));continue};selected++
  for trial:=range 2{for arm:=range 2{
   grouped:=(trial+arm)%2==1;ss:=[][]byte{src};if grouped{ss=geo.streams}
   st:=time.Now();id,batch,data:=segRecipe1043(src,ss);prep:=time.Since(st);comp:=newPackCompressor();comp.noRef=true;comp.noAutoPreset=true
   st=time.Now();p,entries,e:=s.stagePack(tierWarm,batch,func(k [32]byte)([]byte,error){x,ok:=data[k];if !ok{return nil,fmt.Errorf("owned source missing")};return x,nil},func(_ compactCandidate,e error)error{return e},comp);stage:=time.Since(st);if e!=nil{t.Fatal(e)}
   fi,e:=os.Stat(p);if e!=nil{t.Fatal(e)};rec:=map[[32]byte][]byte{};counts:=map[byte]int{}
   _,_,e=verifyPackFileWhile(p,func(x packEntry,b,raw []byte)bool{counts[x.codec]++;if w,ok:=data[x.sha];!ok||!bytes.Equal(b,w){t.Error("whole pack proof");return false};rec[x.sha]=bytes.Clone(b);return true})
   if e!=nil||len(rec)!=len(data)||len(rec)!=len(entries){t.Fatal("exact native records",e)}
   st=time.Now();out,e:=segRestore1043(id,rec);decode:=time.Since(st);if e!=nil||!bytes.Equal(out,src){t.Fatal("exact inverse",e)}
   t.Logf("segy1043 fixture=%s grouped=%t trial=%d source=%d traces=%d min_stride=%d max_stride=%d sample_format=%d pack=%d recipe=%d records=%d codecs=%v prep_ns=%d stage_ns=%d restore_ns=%d",filepath.Base(f),grouped,trial,len(src),geo.traces,geo.min,geo.max,geo.format,fi.Size()+32,len(data[id]),len(entries),counts,prep.Nanoseconds(),stage.Nanoseconds(),decode.Nanoseconds())
   if e=os.Remove(p);e!=nil{t.Fatal(e)}
  }}
 }
 if selected==0{t.Fatal("no conservative valid format fixtures")}
}
