package main
import (
 "math"
 "testing"
)
func FuzzMA120TaggedCoincidence(f *testing.F){
 for _,q:=range [][3]uint32{{0,0,0},{2,1,2048},{2,5,1<<29},{10,math.MaxUint32,0xffff},{12,6,math.MaxUint32}}{
  f.Add(q[0],int32(q[1]),q[2])
 }
 f.Fuzz(func(t *testing.T,g uint32,table int32,row uint32){
  c:=int(g%repCLNumCoded)
  a,b:=repCLEncodeCodedBefore120(c,int(table),row)
  x,y:=repCLEncodeCoded(c,int(table),row)
  if a!=x||b!=y{t.Fatal("numeric route diverged",c,table,row)}
  p,q,s:=repCLDecodeCodedBefore120(c,row)
  u,v,w:=repCLDecodeCoded(c,row)
  if p!=u||q!=v||s!=w{t.Fatal("forward route diverged",c,row)}
 })
}
