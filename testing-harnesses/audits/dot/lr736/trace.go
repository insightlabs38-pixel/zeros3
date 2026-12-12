package main
import ("encoding/binary"; "encoding/json"; "fmt"; "log"; "os")
type sample struct { Budget int64; Reads int; Bytes int64 }
type row struct { Lens []int64; Seq []uint32; Stock []sample }
func main(){
 if len(os.Args)!=3{log.Fatal("need two ordered CDC reference files")}
 var out row
 var ms []wholeMember
 ids:=map[[32]byte]uint32{}
 for _,p:=range os.Args[1:]{
  b,e:=os.ReadFile(p);if e!=nil{log.Fatal(e)};if len(b)%36!=0||len(b)==0{log.Fatal("invalid rows")}
  m:=wholeMember{}
  for len(b)>0 {
   key:=[32]byte(b[:32]);l:=int64(binary.LittleEndian.Uint32(b[32:36]))
   i,ok:=ids[key]
   if !ok {i=uint32(len(out.Lens));ids[key]=i;out.Lens=append(out.Lens,l)}
   if l <= 0 || l!=out.Lens[i] {log.Fatal("length disagreement")}
   m.refs=append(m.refs,i);b=b[36:]
  }
  ms=append(ms,m)
 }
 t:=&digestTable{lens:out.Lens};at:=make([]packLoc,len(ms))
 caps:=[]int64{0,64<<10,128<<10,256<<10,512<<10,1<<20,4<<20,64<<20}
 for _,b:=range caps{
  p:=planWhole(t,ms,at,b)
  q:=make([]uint32,len(p.seqR));var bytes int64
  for i,r:=range p.seqR{q[i]=p.reads[r]}
  for _,c:=range p.reads{bytes+=t.lens[c]}
  if out.Seq==nil {out.Seq=q}else{for i,c:=range q{if out.Seq[i]!=c{log.Fatal("budget changed sequence")}}}
  out.Stock=append(out.Stock,sample{b,len(p.reads),bytes})
 }
 enc:=json.NewEncoder(os.Stdout);if e:=enc.Encode(out);e!=nil{log.Fatal(fmt.Errorf("write: %w",e))}
}
