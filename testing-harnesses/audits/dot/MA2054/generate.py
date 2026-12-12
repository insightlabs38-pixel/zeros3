from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('// xdResidReach')
s=s[:i]+'''var ma2054Mode atomic.Int64

// ma2054Recode produces the inline and split variants in one walk, reusing the
// exact emitted copy record. The split literal span is reserved in the output.
func ma2054Recode(f *xdEncFrame, reserve bool) ([]byte, []byte) {
 var shift [xdMaxBases]int64
 nLits := 0
 for _, r := range f.lits {
  nLits += r[1]-r[0]
 }
 var a, z []byte
 if reserve {
  a=make([]byte,0,len(f.prog))
  z=make([]byte,0,len(f.prog)+binary.MaxVarintLen64)
 }
 z=binary.AppendUvarint(z,uint64(nLits))
 at:=len(z)
 z=append(z,make([]byte,nLits)...)
 for _,op:=range f.ops {
  var scratch [1+3*binary.MaxVarintLen64]byte
  h:=scratch[:0]
  if op.base<0 {
   h=binary.AppendUvarint(append(h,0),uint64(op.n))
   a=append(append(a,h...),op.lit...)
   copy(z[at:],op.lit)
   at+=len(op.lit)
  } else {
   d:=op.off-(op.tpos+shift[op.base])
   if d< -xdShiftNear||d>xdShiftNear {
    h=binary.AppendUvarint(append(h,1),uint64(op.base))
    h=binary.AppendUvarint(h,uint64(op.off))
   } else {
    h=binary.AppendUvarint(append(h,2),uint64(op.base))
    h=binary.AppendUvarint(h,uint64(d<<1)^uint64(d>>63))
   }
   h=binary.AppendUvarint(h,uint64(op.n))
   shift[op.base]=op.off-op.tpos
   a=append(a,h...)
  }
  z=append(z,h...)
 }
 return a,z
}

'''+s[i:]
i=s.index('func xdFramePayload(');j=s.index('// xdLZRCRecode',i)
r=s[i:j]; needle='if coding {\n'; assert r.count(needle)==1
r=r.replace(needle,'''if coding {
  var inline,split []byte
  modeBits:=ma2054Mode.Load()
  if modeBits==0 {
   inline,split=xdRecode(f,false),xdRecode(f,true)
  } else {
   inline,split=ma2054Recode(f,modeBits==2)
  }
''',1).replace('xdModeShift, xdRecode(f, false)','xdModeShift, inline').replace('xdModeShift | xdModeSplit, xdRecode(f, true)','xdModeShift | xdModeSplit, split')
p.write_text(s[:i]+r+s[j:])
