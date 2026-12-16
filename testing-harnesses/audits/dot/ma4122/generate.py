from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (b *repBuilder) encodeModel(")
j=s.index("// Aggregate replay bounds",i)
p=s[i:j]
old="rid, e := b.putStream(rd, n)"
assert p.count(old)==1
p=p.replace(old,"rid, e := ma4122PlaneStream(b,rd,n)")
p+='''
func ma4122PlaneStream(b *repBuilder,r io.Reader,size int64)([32]byte,error){
    block:=int64(ma4122RecordBytes)
    if block==repModelWindow||block<=0||block>int64(repDirectMax)||size<=block||size>repMaxDescSize||1+(size-1)/block>repMaxDescRefs{
        return b.putStream(r,size)
    }
    h:=sha256.New()
    d:=&repDesc{Size:size,Refs:make([]repChunkRef,0,int(1+(size-1)/block))}
    scratch:=make([]byte,block)
    for left:=size;left>0;{
        n:=min(left,block)
        p:=scratch[:n]
        if _,e:=io.ReadFull(r,p);e!=nil{return [32]byte{},e}
        cs:=sha256.Sum256(p)
        if e:=b.putChunk(cs,p);e!=nil{return [32]byte{},e}
        h.Write(p)
        d.Refs=append(d.Refs,repChunkRef{SHA:cs,Len:uint32(n)})
        left-=n
    }
    var sum [32]byte
    h.Sum(sum[:0])
    if e:=d.validate();e!=nil{return sum,e}
    b.descs[sum]=d
    b.written[sum]=struct{}{}
    return sum,nil
}

'''
b.write_text(s[:i]+p+s[j:])
