from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df67/src/zeros3.go').read_text()
a=s.index('type repChunkRef struct');b=s.index('// repRoot is the optional',a)
orig=s[a:b]
a=orig.index('func parseRepDesc(');b=orig.index('\n}',a)+2
f=orig[a:b]
a=orig.index('func repMinUvarint(');b=orig.index('\n}',a)+2
u=orig[a:b].replace('repMinUvarint','ma1144MinWidth').replace('len(binary.AppendUvarint(nil, v))','max(1,(bits.Len64(v)+6)/7)')
standard=f.replace('parseRepDesc(','ma1144Width(',1).replace('repMinUvarint(','ma1144MinWidth(')
fused=standard.replace('ma1144Width(','ma1144Fused(',1)
k='d := &repDesc{Size: int64(size), Refs: make([]repChunkRef, 0, count)}'
assert fused.count(k)==1
fused=fused.replace(k,'d := &repDesc{Size:int64(size),Refs:make([]repChunkRef,count),offs:make([]int64,count+1)}\n zero:=false',1)
k='d.Refs = append(d.Refs, r)'
assert fused.count(k)==1
fused=fused.replace(k,'d.Refs[i]=r\n d.offs[i+1]=d.offs[i]+int64(r.Len)\n zero=zero||r.Len==0',1)
k='''if err := d.validate(); err != nil {
		return nil, 0, err
	}'''
assert fused.count(k)==1
fused=fused.replace(k,'''if d.Size<=repDirectMax||count<2||zero||d.offs[count]!=d.Size{
  if err:=d.validate();err!=nil{return nil,0,err}
 }''',1)
header='''package main
import("encoding/binary";"fmt";"math/bits")
const(
repDirectMax=cdcMaxChunkSize
repMaxDescRefs=1<<16
repMaxDescSize=int64(repMaxDescRefs)*repDirectMax
)
var errRepDescriptor=fmt.Errorf("bad descriptor or root")
'''
(p/'src/parse.go').write_text(header+orig+u+'\n'+standard+'\n'+fused+'\n')
