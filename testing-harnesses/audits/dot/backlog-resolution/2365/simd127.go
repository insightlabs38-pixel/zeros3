package main
import "simd"
func lanes()int{return simd.BroadcastInt32s(0).Len()}
func wideSIMD(a,b []int32)uint32{
 acc:=simd.BroadcastInt32s(0);n:=acc.Len();i:=0
 for ;i+n<=len(a);i+=n{x:=simd.LoadInt32s(a[i:]).Sub(simd.LoadInt32s(b[i:]));acc=acc.Add(x.Mul(x))}
 var lane [64]int32;acc.Store(lane[:n]);s:=wideScalar(a[i:],b[i:]);for _,x:=range lane[:n]{s+=uint32(x)};return s
}
// 1.27 experimental portable SIMD lacks these stable widening reductions: preserve byte baseline.
func rawSIMD(a,b []byte)uint32{return scalar(a,b)}
