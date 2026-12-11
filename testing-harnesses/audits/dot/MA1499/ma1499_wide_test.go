package main
import (
 "bytes"
 "testing"
)
func TestMA1499RemoteWidePositions(t *testing.T) {
 wire,keys:=ma1499Fixture(419)
 ri,e:=parseRemoteReadIndex(wire);mustOK(t,e)
 if len(ri.pos)!=len(keys){t.Fatal("compact branch not used")}
 // Directly verify the int-backed accessor on the same legitimate input;
 // this does not allocate a >4 GiB fixture or claim to test that allocator lane.
 wide:=*ri;wide.wide=make([]int,len(ri.pos));wide.pos=nil
 for i,x:=range ri.pos{wide.wide[i]=int(x)}
 for i,k:=range keys{
  a,ok:=ri.find(k);b,bok:=wide.find(k)
  if !ok||!bok||a.off!=b.off||a.kind!=b.kind||!bytes.Equal(a.data,b.data){t.Fatal("int fallback lookup differs",i)}
 }
}
