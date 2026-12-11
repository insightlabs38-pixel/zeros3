from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
one(a,a+'''
 return parsePackBlockProof(codec, stored, storedLen, logical, nil)
}

type remotePackWireSpan struct{lo,hi int64;start,end int}

func parsePackBlockProof(codec byte,stored []byte,storedLen int,logical uint32,span *remotePackWireSpan)(packBlocks,error){''')
one('b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)\n\toff := tbl','''first,last:=-1,-1
 if span==nil{
  b.lens,b.sums,b.offs=make([]uint32,n),make([][32]byte,n),make([]int,n)
 }else{
  if span.lo<0||span.lo>=span.hi||span.hi>int64(logical){return b,fmt.Errorf("blocked span is invalid (%w)",errChunkCorrupt)}
  first,last=int(span.lo>>b.log),int((span.hi-1)>>b.log)
 }
 off:=tbl''')
one('b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off','if span==nil{b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off}else if i==first{span.start=off}')
a=s.index('func parsePackBlockProof')
b=s.index('\n// decodeBlock',a)
pfx,f,tail=s[:a],s[a:b],s[b:]
x='off += int(l &^ packBlockRaw)'
assert f.count(x)==1
s=pfx+f.replace(x,x+'\n if i==last{span.end=off}',1)+tail
x='''blk, err := parsePackBlocksCodec(loc.codec, e.data, int(loc.stored), loc.logical)
		if err != nil {
			return 0, 0, false
		}
		first, last := int(lo>>blk.log), int((hi-1)>>blk.log)
		return o + int64(blk.offs[first]), o + int64(blk.offs[last]) + int64(blk.lens[last]&^packBlockRaw), true'''
one(x,'''if ma1214Projection.Load(){
   span:=remotePackWireSpan{lo:lo,hi:hi}
   if _,err:=parsePackBlockProof(loc.codec,e.data,int(loc.stored),loc.logical,&span);err!=nil{return 0,0,false}
   return o+int64(span.start),o+int64(span.end),true
  }
  '''+x)
p.write_text(s)
