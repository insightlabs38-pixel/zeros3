from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='return binary.LittleEndian.AppendUint32(b,crc32.Checksum(b[4:],castagnoliTable)),nil'
assert s.count(old)==1
s=s.replace(old,'''// Only writer-owned nested frames can use the residual identity.
    var crc uint32
    payload := uint32(len(b)-9)
    if arm&4!=0 && payload>=8192 {
        crc=ma2164CRC(b[4:9],payload)
    } else {
        crc=crc32.Checksum(b[4:],castagnoliTable)
    }
    return binary.LittleEndian.AppendUint32(b,crc),nil''')
p.write_text(s+'''
type ma2164Row [32]uint32
func ma2164Mul(m ma2164Row,x uint32) uint32 {
 var r uint32
 for x!=0 {i:=bits.TrailingZeros32(x);r^=m[i];x&=x-1}
 return r
}
func ma2164Square(m ma2164Row) (out ma2164Row) {for i,x:=range m {out[i]=ma2164Mul(m,x)};return}
var ma2164Power=func()(p [32]ma2164Row){
 var x ma2164Row
 x[0]=0x82f63b78
 for i:=1;i<len(x);i++{x[i]=1<<(i-1)}
 p[0]=ma2164Square(ma2164Square(ma2164Square(x)))
 for i:=1;i<len(p);i++{p[i]=ma2164Square(p[i-1])}
 return
}()
func ma2164CRC(header []byte,n uint32) uint32 {
 c:=crc32.Checksum(header,castagnoliTable)
 for n!=0 {i:=bits.TrailingZeros32(n);c=ma2164Mul(ma2164Power[i],c);n&=n-1}
 return c^0x48674bc7
}
''')
