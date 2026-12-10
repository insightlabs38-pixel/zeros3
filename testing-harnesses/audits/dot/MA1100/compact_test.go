package main
import "fmt"
type ma1100Seg struct{
 raw []byte
 page *repPQPage
 layout *repPQlayout
 off,total int64
 vp,lp uint64
 member,compMember,col,present,dict int32
 kind,comp,flags,width uint8
}
type ma1100Compact struct {
 size int64
 cols []repPQColRec
 segs []ma1100Seg
 digs []repPQID
 version byte
}

func ma1100Slim(r *repPQRecipe)(*ma1100Compact,int,error) {
 out:=&ma1100Compact{r.Size,r.Cols,make([]ma1100Seg,len(r.Segs)),r.Digests,r.Ver}
 spilled:=0
 for i,s:=range r.Segs {
  v,e:=ma1100Pack(s);if e!=nil{return nil,0,e}
  out.segs[i]=v
  if v.layout!=nil{spilled++}

 }
 return out,spilled,nil
}

func ma1100Pack(s repPQSeg)(ma1100Seg,error){
  if s.Member<0||s.Member>1<<31-1||s.CompMember<0||s.CompMember>1<<31-1||s.Col<0||s.Col>1<<31-1||s.DictSeg< -1||s.DictSeg>1<<31-1||s.Present<0||s.Present>1<<31-1{return ma1100Seg{},fmt.Errorf("segment field too wide")}
  c:=ma1100Seg{}
  c.page,c.off,c.total,c.vp,c.lp=s.Page,s.Off,s.Total,s.VPos,s.LPos
  c.member,c.compMember,c.col,c.present,c.dict=int32(s.Member),int32(s.CompMember),int32(s.Col),int32(s.Present),int32(s.DictSeg)
  c.kind,c.comp=s.Kind,s.Comp
  if s.Kind==repPQSegFrame{c.raw=s.Frame}else{c.raw=s.Hdr}
  if s.DictExplicit{c.flags|=1}
  if s.Stream{c.flags|=2}
  if s.Lay.LvlExpl{c.flags|=4}
  if s.Lay.ValExpl{c.flags|=8}
  if s.Lay.ValWidth{c.flags|=16}
  if s.Lay.ValBW<0||s.Lay.ValBW>255{return ma1100Seg{},fmt.Errorf("invalid width")}
  c.width=uint8(s.Lay.ValBW)
  if s.Lay.Delta!=nil||s.Lay.LvlHdrs!=nil||s.Lay.LvlPad!=nil||s.Lay.ValHdrs!=nil||s.Lay.ValPad!=nil{
    v:=s.Lay
    c.layout=&v
  }
 return c,nil
}
func (r *repPQRecipe) ma1100Count() int {
 if r.ma1100Slim!=nil{return len(r.ma1100Slim)}
 return len(r.Segs)
}
func (r *repPQRecipe) ma1100Off(i int) int64 {
 if r.ma1100Slim!=nil{return r.ma1100Slim[i].off}
 return r.Segs[i].Off
}
func (r *repPQRecipe) ma1100End(i int) int64 {
 if r.ma1100Slim!=nil{s:=&r.ma1100Slim[i];return s.off+s.total}
 s:=&r.Segs[i];return s.Off+s.Total
}
func (r *repPQRecipe) ma1100At(i int) *repPQSeg {
 if r.ma1100Slim==nil{return &r.Segs[i]}
 s:=&r.ma1100Slim[i]
 v:=&repPQSeg{Kind:s.kind,Comp:s.comp,Page:s.page,Off:s.off,Total:s.total,VPos:s.vp,LPos:s.lp,Member:int(s.member),CompMember:int(s.compMember),Col:int(s.col),Present:int(s.present),DictSeg:int(s.dict)}
 if v.Kind==repPQSegFrame{v.Frame=s.raw}else{v.Hdr=s.raw}
 if v.Kind==repPQSegFrameComp{v.Len=s.total}
 v.DictExplicit=s.flags&1!=0
 v.Stream=s.flags&2!=0
 if s.layout!=nil{v.Lay=*s.layout}else{v.Lay=repPQlayout{LvlExpl:s.flags&4!=0,ValExpl:s.flags&8!=0,ValWidth:s.flags&16!=0,ValBW:int(s.width)}}
 return v
}
func ma1100View(r *repPQRecipe) (*repPQRecipe,error){
 d,_,e:=ma1100Slim(r)
 if e!=nil{return nil,e}
 return &repPQRecipe{Size:d.size,Cols:d.cols,Digests:d.digs,Ver:d.version,ma1100Slim:d.segs},nil
}
