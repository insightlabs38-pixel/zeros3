#!/usr/bin/env python3
"""Share blocked-table validation; avoid owning row arrays when only bounds are needed."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
assert mode in ("geometry","combined")
a=s.index("func parsePackBlocksCodec(");b=s.index("// decodeBlock decodes",a)
old=s[a:b]
x=old.replace("func parsePackBlocksCodec(","func parseBlockRanges148(",1)
x=x.replace("logical uint32) (packBlocks, error) {","logical uint32, view bool, wanted *blockRange148) (packBlocks, error) {",1)
x=x.replace("b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)",'''first,last:=-1,-1
    if wanted!=nil {
        if wanted.lo<0 || wanted.hi<=wanted.lo || wanted.hi>int64(logical) {
            return b, errNoSpan
        }
        first,last=int(wanted.lo>>b.log),int((wanted.hi-1)>>b.log)
    }
    if !view {b.lens,b.sums,b.offs=make([]uint32,n),make([][32]byte,n),make([]int,n)}''')
x=x.replace("b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off",'''if !view {b.lens[i],b.sums[i],b.offs[i]=l,[32]byte(e[4:36]),off}
        if i==first {wanted.start=off}
        if i==last {wanted.end=off+int(l&^packBlockRaw)}''')
assert "wanted.end" in x
s=s[:a]+'''func parsePackBlocksCodec(codec byte,stored []byte,storedLen int,logical uint32) (packBlocks,error) {
    return parseBlockRanges148(codec,stored,storedLen,logical,false,nil)
}

// blockRange148 carries only the requested physical endpoints of a validated
// blocked-record table. Actual range reads still verify each block digest.
type blockRange148 struct {lo,hi int64; start,end int}

'''+x+s[b:]
a=s.index("func (st *packState) remoteSpanRange(");b=s.index("func (st *packState) readRemoteSpan(",a)
x=s[a:b]
start=x.index("blk, err := parsePackBlocksCodec")
end=x.index("\n\t}",start)
x=x[:start]+'''want:=blockRange148{lo:lo,hi:hi}
        if _,err:=parseBlockRanges148(loc.codec,e.data,int(loc.stored),loc.logical,true,&want);err!=nil {
            return 0,0,false
        }
        return o+int64(want.start),o+int64(want.end),true'''+x[end:]
s=s[:a]+x+s[b:]
if mode=="combined":
    a=s.index("func proveBlockedPayload147(");b=s.index("// decodeBlockedPayload decodes",a)
    x=s[a:b]
    x=x.replace("parsePackBlocksCodec(codec, stored, len(stored), logical)","parseBlockRanges148(codec,stored,len(stored),logical,true,nil)",1)
    i=x.index("h := sha256.New()");j=x.index("var observed",i)
    x=x[:i]+'''n:=int(binary.LittleEndian.Uint16(stored[2:4]))
    off:=packBlockHeader+n*packBlockEntry
    h:=sha256.New()
    for i:=0;i<n;i++{
      entry:=stored[packBlockHeader+i*packBlockEntry:]
      l:=binary.LittleEndian.Uint32(entry[:4])
      hash:=[32]byte(entry[4:36])
      p:=stored[off:off+int(l&^packBlockRaw)]
      off+=len(p)
      if l&packBlockRaw!=0{
        if sha256.Sum256(p)!=hash{return fmt.Errorf("chunk %x: block %d is corrupt (%w)",sum,i,errChunkCorrupt)}
        h.Write(p);continue
      }
      lo,hi:=b.blockSpan(i,logical)
      buf:=packProofBuffer(dst,hi-lo,0)
      if e:=inflateExact(buf,p,d.data);e!=nil{
        return fmt.Errorf("chunk %x: block %d is malformed or does not end at the block length (%w)",sum,i,errChunkCorrupt)
      }
      if sha256.Sum256(buf)!=hash{return fmt.Errorf("chunk %x: block %d is corrupt (%w)",sum,i,errChunkCorrupt)}
      h.Write(buf)
    }
    '''+x[j:]
    s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
