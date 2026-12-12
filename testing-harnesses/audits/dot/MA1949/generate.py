from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) encodeCandSet(')
code='''
func ma1949UnsignedLen(x uint64)int {return (bits.Len64(x|1)+6)/7}
func ma1949SignedLen(x int64)int{
 u:=uint64(x)<<1
 if x<0 {u=^u}
 return ma1949UnsignedLen(u)
}
func ma1949CandidateFrame(w *rgPW,n *rgNode,c rsCand){
 w.sha(n.sha);w.i(n.size);w.i(c.cov);w.i(c.w);w.u(uint64(c.lvl))
 w.u(uint64(len(c.bits)))
 for _,x:=range c.bits{w.u(x)}
}
func(g *rgGraph) ma1949ShortlistKey(v int32,cands []rsCand,stream bool)(out [32]byte){
 if len(cands)==0{return g.shortlistKey(v,cands)}
 shared:=cands[0].share
 for _,c:=range cands[1:]{
  if len(c.share)!=len(shared)||len(shared)>0 && &c.share[0]!=&shared[0]{return g.shortlistKey(v,cands)}
 }
 sw:=rgPW{b:make([]byte,0,len(shared)+binary.MaxVarintLen64)}
 sw.u(uint64(len(shared)))
 for _,x:=range shared{sw.i(int64(x))}
 nBytes:=40
 for _,c:=range cands{
  nd:=g.nodes[c.u]
  nBytes+=32+ma1949SignedLen(nd.size)+ma1949SignedLen(c.cov)+ma1949SignedLen(c.w)+ma1949UnsignedLen(uint64(c.lvl))+ma1949UnsignedLen(uint64(len(c.bits)))+len(sw.b)
  for _,b:=range c.bits{nBytes+=ma1949UnsignedLen(b)}
 }
 nd:=g.nodes[v]
 if !stream{
  w:=rgPW{b:make([]byte,0,nBytes)}
  w.sha(nd.sha);w.b=binary.LittleEndian.AppendUint64(w.b,uint64(nd.size))
  for _,c:=range cands{ma1949CandidateFrame(&w,g.nodes[c.u],c);w.b=append(w.b,sw.b...)}
  return g.pc.key('D',w.b)
 }
 h:=sha256.New()
 h.Write(g.pc.params['D'][:]);h.Write([]byte{'D'})
 var lenRaw [binary.MaxVarintLen64]byte
 h.Write(lenRaw[:binary.PutUvarint(lenRaw[:],uint64(nBytes))])
 var local [4096]byte
 w:=rgPW{b:local[:0]}
 w.sha(nd.sha);w.b=binary.LittleEndian.AppendUint64(w.b,uint64(nd.size))
 h.Write(w.b)
 for _,c:=range cands{
  w.b=w.b[:0]
  ma1949CandidateFrame(&w,g.nodes[c.u],c)
  h.Write(w.b);h.Write(sw.b)
 }
 h.Sum(out[:0])
 return out
}

'''
p.write_text(s[:a]+code+s[a:])
