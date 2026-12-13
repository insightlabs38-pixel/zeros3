package sealbench

import (
 "encoding/binary"
 "hash/crc32"
 "math/bits"
)

func varWidth(n uint64) int { return max(1,(bits.Len64(n)+6)/7) }

// Caller provides existing ordered positive frame descriptors. The last
// data end bounds every valid offset and length, so capacity needs no pass
// over the slice. Only the wire bytes below count toward the final length.
func fusedSeal(ents []agEnt, offset uint64) []byte{
 var bound uint64
 if len(ents)>0{last:=ents[len(ents)-1].loc;bound=uint64(last.off)+uint64(last.n)}
 capacity:=agFrameOver+agTrailerLen+varWidth(uint64(len(ents)))+len(ents)*(33+2*varWidth(bound))
 b:=make([]byte,0,capacity)
 b=append(b,agFrameMagic...)
 b=append(b,agSealFrame,0,0,0,0)
 b=binary.AppendUvarint(b,uint64(len(ents)))
 for _,e:=range ents{
  b=append(b,e.loc.kind)
  b=append(b,e.sha[:]...)
  b=binary.AppendUvarint(b,uint64(e.loc.off))
  b=binary.AppendUvarint(b,uint64(e.loc.n))
 }
 binary.LittleEndian.PutUint32(b[5:9],uint32(len(b)-9))
 b=binary.LittleEndian.AppendUint32(b,crc32.Checksum(b[4:],castagnoliTable))
 b=binary.LittleEndian.AppendUint64(b,offset)
 return append(b,agTrailMagic...)
}
