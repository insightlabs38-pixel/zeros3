package main
import ("fmt";"reflect")
type ma1115Seg struct{
 start,count uint32
 off,total int64
 vp,lp uint64
 layout *repPQlayout
 member,compMember,column,present,dict int32
 values,compressed int32
 kind,comp,flags,width,pageType,encoding uint8
}
type ma1115Compact struct{
 size int64
 raw []byte
 cols []repPQColRec
 segs []ma1115Seg
 digs []repPQID
 version byte
}
func ma1115Slim(r *repPQRecipe,raw []byte)(*ma1115Compact,int,error){
 out:=&ma1115Compact{r.Size,raw,r.Cols,make([]ma1115Seg,len(r.Segs)),r.Digests,r.Ver}
 rawAt:=reflect.ValueOf(raw).Pointer()
 spill:=0
 for i,s:=range r.Segs{
  if s.Member<0||s.Member>1<<31-1||s.CompMember<0||s.CompMember>1<<31-1||s.Col<0||s.Col>1<<31-1||s.Present<0||s.Present>1<<31-1||s.DictSeg< -1||s.DictSeg>1<<31-1{return nil,0,fmt.Errorf("index outside projection")}
  var rb []byte
  if s.Kind==repPQSegFrame{rb=s.Frame}else{rb=s.Hdr}
  at:=0
  if len(rb)>0{
   q:=reflect.ValueOf(rb).Pointer()
   if q<rawAt||q-rawAt>uintptr(len(raw))||len(rb)>len(raw)-int(q-rawAt){return nil,0,fmt.Errorf("segment payload not a raw view")}
   at=int(q-rawAt)
  }
  c:=&out.segs[i]
  c.start,c.count=uint32(at),uint32(len(rb))
  c.off,c.total,c.vp,c.lp=s.Off,s.Total,s.VPos,s.LPos
  c.member,c.compMember,c.column,c.present,c.dict=int32(s.Member),int32(s.CompMember),int32(s.Col),int32(s.Present),int32(s.DictSeg)
  c.kind,c.comp=s.Kind,s.Comp
  if s.DictExplicit{c.flags|=1};if s.Stream{c.flags|=2}
  if s.Lay.LvlExpl{c.flags|=4};if s.Lay.ValExpl{c.flags|=8};if s.Lay.ValWidth{c.flags|=16}
  if s.Lay.ValBW<0||s.Lay.ValBW>255{return nil,0,fmt.Errorf("invalid bit width")}
  c.width=uint8(s.Lay.ValBW)
  if s.Lay.Delta!=nil||s.Lay.LvlHdrs!=nil||s.Lay.LvlPad!=nil||s.Lay.ValHdrs!=nil||s.Lay.ValPad!=nil{
   v:=s.Lay;c.layout=&v;spill++
  }
  if pg:=s.Page;pg!=nil{
   if pg.Type<0||pg.Type>255||pg.Enc<0||pg.Enc>255{return nil,0,fmt.Errorf("page type outside projection")}
   c.flags|=32
   c.values,c.compressed,c.pageType,c.encoding=pg.NumValues,pg.Comp,uint8(pg.Type),uint8(pg.Enc)
  }
 }
 return out,spill,nil
}

func ma1115SegmentAt(r *repPQRecipe,i int)*repPQSeg{
 q:=&r.ma1115Rows[i]
 s:=&repPQSeg{Off:q.off,Total:q.total,VPos:q.vp,LPos:q.lp,
  Member:int(q.member),CompMember:int(q.compMember),Col:int(q.column),
  Present:int(q.present),DictSeg:int(q.dict),Kind:q.kind,Comp:q.comp}
 if q.count>0{
   b:=r.ma1115Raw[q.start:q.start+q.count]
   if s.Kind==repPQSegFrame{s.Frame=b}else{s.Hdr=b}
 }
 if s.Kind==repPQSegFrameComp{s.Len=s.Total}
 s.DictExplicit=q.flags&1!=0;s.Stream=q.flags&2!=0
 if q.layout!=nil{s.Lay=*q.layout}else{s.Lay=repPQlayout{LvlExpl:q.flags&4!=0,ValExpl:q.flags&8!=0,ValWidth:q.flags&16!=0,ValBW:int(q.width)}}
 if q.flags&32!=0{s.Page=&repPQPage{NumValues:q.values,Comp:q.compressed,Type:int32(q.pageType),Enc:int32(q.encoding)}}
 return s
}

func ma1115PackProjected(s repPQSeg,at int)(ma1115Seg,error){
  if s.Member<0||s.Member>1<<31-1||s.CompMember<0||s.CompMember>1<<31-1||s.Col<0||s.Col>1<<31-1||s.Present<0||s.Present>1<<31-1||s.DictSeg< -1||s.DictSeg>1<<31-1{return ma1115Seg{},fmt.Errorf("index outside projection")}
  var rb []byte
  if s.Kind==repPQSegFrame{rb=s.Frame}else{rb=s.Hdr}
  c:=ma1115Seg{}
  c.start,c.count=uint32(at),uint32(len(rb))
  c.off,c.total,c.vp,c.lp=s.Off,s.Total,s.VPos,s.LPos
  c.member,c.compMember,c.column,c.present,c.dict=int32(s.Member),int32(s.CompMember),int32(s.Col),int32(s.Present),int32(s.DictSeg)
  c.kind,c.comp=s.Kind,s.Comp
  if s.DictExplicit{c.flags|=1};if s.Stream{c.flags|=2}
  if s.Lay.LvlExpl{c.flags|=4};if s.Lay.ValExpl{c.flags|=8};if s.Lay.ValWidth{c.flags|=16}
  if s.Lay.ValBW<0||s.Lay.ValBW>255{return ma1115Seg{},fmt.Errorf("invalid bit width")}
  c.width=uint8(s.Lay.ValBW)
  if s.Lay.Delta!=nil||s.Lay.LvlHdrs!=nil||s.Lay.LvlPad!=nil||s.Lay.ValHdrs!=nil||s.Lay.ValPad!=nil{
   v:=s.Lay;c.layout=&v;
  }
  if pg:=s.Page;pg!=nil{
   if pg.Type<0||pg.Type>255||pg.Enc<0||pg.Enc>255{return ma1115Seg{},fmt.Errorf("page type outside projection")}
   c.flags|=32
   c.values,c.compressed,c.pageType,c.encoding=pg.NumValues,pg.Comp,uint8(pg.Type),uint8(pg.Enc)
  }
 return c,nil
}
