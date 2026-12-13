package main
import(
 "archive/tar"
 "compress/gzip"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
)
type stat766 struct{ Budget int64; Reads int; Bytes int64 }
type ret766 struct{Lens []int64;Seq []uint32; Stock []stat766; GroupRefs []int}
func main(){
 if len(os.Args)<3{panic("at least two archives")}
 var out ret766
 var ms []wholeMember
 ids:=map[[32]byte]uint32{}
 for _,path:=range os.Args[1:]{
  f,e:=os.Open(path);if e!=nil{panic(e)}
  z,e:=gzip.NewReader(f);if e!=nil{panic(e)}
  t:=tar.NewReader(z)
  for {
   h,e:=t.Next();if e==io.EOF{break};if e!=nil{panic(e)}
   if h.Typeflag!=tar.TypeReg||h.Size<cdcMinChunkSize{continue}
   if h.Size>128<<20{panic("fixture limit")}
   raw,e:=io.ReadAll(t);if e!=nil||len(raw)!=int(h.Size){panic("short tar member")}
   if findCDCBoundary(raw)>=len(raw){continue}
   var m wholeMember
   for len(raw)>0{
    n:=findCDCBoundary(raw);if n<=0{panic("invalid cut")}
    hash:=sha256.Sum256(raw[:n]);raw=raw[n:]
    idx,ok:=ids[hash]
    if !ok{idx=uint32(len(out.Lens));ids[hash]=idx;out.Lens=append(out.Lens,int64(n))}
    if out.Lens[idx]!=int64(n){panic("shape digest conflict")}
    m.refs=append(m.refs,idx)
   }
   if len(m.refs)<2{panic("one chunk shortcut escaped")}
   ms=append(ms,m)
  }
  z.Close();f.Close()
 }
 if len(ms)==0{panic("no actual multi-chunk objects")}
 tt:=&digestTable{lens:out.Lens};at:=make([]packLoc,len(ms))
 gg:=wholeGroups(tt,ms,at)
 for _,g:=range gg{
  n:=0;for _,j:=range g{n+=len(ms[j].refs)}
  out.GroupRefs=append(out.GroupRefs,n)
 }
 for _,cap:=range []int64{0,32<<10,64<<10,128<<10,256<<10,512<<10,1<<20,4<<20,8<<20,64<<20}{
  p:=planWholeGroups(tt,ms,gg,cap,wholeScratch(tt))
  q:=make([]uint32,len(p.seqR))
  for i,r:=range p.seqR{q[i]=p.reads[r]}
  var body int64
  for _,c:=range p.reads{body+=tt.lens[c]}
  if out.Seq==nil{out.Seq=q}else{
   if len(q)!=len(out.Seq){panic("budget changes trace order")}
   for i,c:=range q{if c!=out.Seq[i]{panic("budget changed sequence")}}
  }
  out.Stock=append(out.Stock,stat766{cap,len(p.reads),body})
 }
 if e:=json.NewEncoder(os.Stdout).Encode(out);e!=nil{panic(fmt.Sprint(e))}
}
