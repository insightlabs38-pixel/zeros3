func TestMA3882ClipComponentBoundaries(t *testing.T) {
 for _,derived:=range []bool{false,true}{
  p:=&carRep{prefixes:[][]byte{{1,0x55,0x12,0x20}}}
  r:=&carRef{sum:sha256Sum([]byte("clip")),derived:derived,cid:[]byte{1,0x55,0,3,1,2,3}}
  for _,n:=range []int{0,1,63,129,1024,64<<10}{
    d:=make([]byte,n)
    for i:=range d{d[i]=byte(i)}
    cid:=p.cidOf(r)
    want:=binary.AppendUvarint(nil,uint64(len(cid)+len(d)))
    want=append(append(want,cid...),d...)
    var dst []byte
    for i:=0;i<len(want);i+=max(1,len(want)/64){
       for _,j:=range []int{i+1,min(len(want),i+17),len(want)}{
        dst=p.ma3882AppendClip(dst[:0],r,d,int64(i),int64(j))
        if !bytes.Equal(dst,want[i:j]){
          t.Fatalf("serialized component clip differs: derived=%t n=%d %d:%d",derived,n,i,j)
        }
       }
    }
  }
 }
 t.Log("MA3882 exact: CID and payload intersections across canonical widths")
}
