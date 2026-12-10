package main
import ("fmt";"sort")
type ma1114Block struct{
 csize,entries,decoded uint32
 side uint32
 trailer [repSStrailerLen]byte
 pred uint8
}
type ma1114Extra struct{
 zstd,lz4,cmds []byte
 explicit *repSSExplicit
}
type ma1114Compact struct{
 form repSSForm
 size,tail int64
 restart uint32
 blocks []ma1114Block
 extras []ma1114Extra
 groups []uint32
 trailers []uint64
 digests []repSSID
}
func ma1114Slim(r *repSSRecipe)(*ma1114Compact,error){
 z:=&ma1114Compact{form:r.Form,size:r.Size,tail:r.TailLen,restart:r.RestartInterval,
  blocks:make([]ma1114Block,len(r.Blocks)),groups:r.Groups,trailers:r.Trailers,digests:r.Digests}
 for i,v:=range r.Blocks{
  if v.CSize>uint64(^uint32(0))||v.Decoded>uint64(^uint32(0)){return nil,fmt.Errorf("block exceeds projection")}
  b:=&z.blocks[i]
  b.csize,b.entries,b.decoded=uint32(v.CSize),v.Entries,uint32(v.Decoded)
  b.trailer,b.pred=v.Trailer,v.Pred
  if v.Zstd!=nil||v.LZ4!=nil||v.Cmds!=nil||v.Explicit!=nil{
   z.extras=append(z.extras,ma1114Extra{v.Zstd,v.LZ4,v.Cmds,v.Explicit})
   b.side=uint32(len(z.extras))
  }
 }
 return z,nil
}

func (r *repSSRecipe) ma1114Count()int{
 if r.ma1114Rows!=nil{return len(r.ma1114Rows)};return len(r.Blocks)
}
func (r *repSSRecipe) ma1114At(i int)*repSSBlockRec{
 if r.ma1114Rows==nil{return &r.Blocks[i]}
 v:=&r.ma1114Rows[i]
 b:=&repSSBlockRec{CSize:uint64(v.csize),Entries:v.entries,Decoded:uint64(v.decoded),Trailer:v.trailer,Pred:v.pred}
 if v.side!=0{e:=&r.ma1114Extras[v.side-1];b.Zstd,b.LZ4,b.Cmds,b.Explicit=e.zstd,e.lz4,e.cmds,e.explicit}
 return b
}

type lr416Point struct{offset,entries int64}
type lr416Index struct{ stride int; rows []lr416Point }
func lr416New(r *repSSRecipe,stride int)*lr416Index{
 idx:=&lr416Index{stride:stride,rows:make([]lr416Point,0,(r.ma1114Count()+stride)/stride)}
 var off,ent int64
 for i,b:=range r.Blocks{
  if i%stride==0{idx.rows=append(idx.rows,lr416Point{off,ent})}
  off+=int64(b.CSize)+repSStrailerLen
  ent+=int64(b.Entries)
 }
 return idx
}
func (idx *lr416Index) seek(r *repSSRecipe,off int64)(block int,offset,entries int64){
 if len(idx.rows)==0{return 0,0,0}
 j:=sort.Search(len(idx.rows),func(i int)bool{return idx.rows[i].offset>off})-1
 if j<0{j=0}
 t:=idx.rows[j];block=j*idx.stride
 for block<r.ma1114Count(){
  b:=r.ma1114At(block)
  next:=t.offset+int64(b.CSize)+repSStrailerLen
  if next>off{break}
  t.offset=next;t.entries+=int64(b.Entries);block++
 }
 return block,t.offset,t.entries
}
