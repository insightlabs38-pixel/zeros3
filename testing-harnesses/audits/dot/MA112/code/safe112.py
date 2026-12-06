from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('// repCLHeapIndex borrows')
z=s.index('// Port source: zeros3-z3/clrz3/heap.go\n// HeapView',a)
s=s[:a]+'''// repCLHeapIndex uses a bounded membership bitmap with rank for dense
// immutable heaps. Sparse and noncanonical inputs retain ordinary hashing.
type repCLHeapIndex struct {
 bitmap []uint64
 rank []uint32
 legacy map[uint32]int
}

func repCLMakeHeapIndex(es []repCLBlobEntry) (x repCLHeapIndex) {
 if len(es)==0{return x}
 words:=int(es[len(es)-1].Off>>6)+1
 dense:=len(es)>=32&&words<=len(es) // at most 12 bytes per entry
 for i:=1;dense&&i<len(es);i++{dense=es[i-1].Off<es[i].Off}
 if !dense {
  x.legacy=make(map[uint32]int,len(es))
  for i,e:=range es{x.legacy[e.Off]=i}
  return x
 }
 x.bitmap=make([]uint64,words)
 x.rank=make([]uint32,words)
 for _,e:=range es{x.bitmap[e.Off>>6]|=uint64(1)<<(e.Off&63)}
 var r uint32
 for i,w:=range x.bitmap{x.rank[i]=r;r+=uint32(bits.OnesCount64(w))}
 return x
}

func (x *repCLHeapIndex) get(q uint32)(int,bool){
 if len(x.bitmap)==0{i,ok:=x.legacy[q];return i,ok}
 i:=int(q>>6); m:=uint64(1)<<(q&63)
 if i>=len(x.bitmap)||x.bitmap[i]&m==0{return 0,false}
 return int(x.rank[i])+bits.OnesCount64(x.bitmap[i]&(m-1)),true
}

'''+s[z:]
Path(sys.argv[2]).write_text(s)
