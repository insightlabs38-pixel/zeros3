func (rep *carRep) ma3882AppendClip(buf []byte, r *carRef, d []byte, from, to int64) []byte {
 var wire [10]byte
 size := binary.PutUvarint(wire[:],uint64(rep.cidLen(r))+uint64(len(d)))
 start:=int64(0)
 emit:=func(b []byte){
  stop:=start+int64(len(b))
  if from<stop&&to>start {
   buf=append(buf,b[max(from,start)-start:min(to,stop)-start]...)
  }
  start=stop
 }
 emit(wire[:size])
 if r.derived {
    emit(rep.prefixes[r.prefix])
    emit(r.sum[:])
 } else {emit(r.cid)}
 emit(d)
 return buf
}

