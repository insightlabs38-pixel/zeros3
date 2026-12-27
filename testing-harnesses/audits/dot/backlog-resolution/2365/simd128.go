package main
import "simd"
func lanes()int{return simd.BroadcastInt32s(0).Len()}
func wideSIMD(a,b []int32)uint32{
 acc:=simd.BroadcastInt32s(0);n:=acc.Len();i:=0
 for ;i+n<=len(a);i+=n{x:=simd.LoadInt32s(a[i:]).Sub(simd.LoadInt32s(b[i:]));acc=acc.Add(x.Mul(x))}
 return uint32(acc.ReduceSum())+wideScalar(a[i:],b[i:])
}
func rawSIMD(a,b []byte)uint32{
 acc:=simd.BroadcastUint32s(0);n:=acc.Len();width:=simd.BroadcastUint8s(0).Len();i:=0
 // Widen only the low quarter; overlapping loads stay within each original row.
 for ;i+width<=len(a);i+=n{x:=simd.LoadUint8s(a[i:]).ExtendToUint16().ExtendToUint32().Sub(simd.LoadUint8s(b[i:]).ExtendToUint16().ExtendToUint32());acc=acc.Add(x.Mul(x))}
 return acc.ReduceSum()+scalar(a[i:],b[i:])
}
