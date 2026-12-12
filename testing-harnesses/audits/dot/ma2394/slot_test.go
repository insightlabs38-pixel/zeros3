package main

import "testing"

func TestMA2394SlotBounds(t *testing.T) {
 for _,tc:=range []struct{width, posBits uint64}{{6,24},{7,32},{8,40}}{
   x:=dwDcoreWIndex{width:tc.width}
   if tc.width==8 {x.table=make([]uint64,16)} else {x.packed=make([]byte,16*tc.width+8-tc.width)}
   a:=((uint64(1)<<tc.posBits)-1)|(0xffffff<<dwDcore_posBits)
   b:=uint64(1)
   x.put(15,a);x.put(4,b);x.put(5,a)
   if x.slot(15)!=a||x.slot(14)!=0||x.slot(4)!=b||x.slot(5)!=a||x.slot(6)!=0{t.Fatal("slot width corrupted position, tag, padding or neighbor",tc)}
   x.put(4,a);x.put(5,0);if x.slot(4)!=a||x.slot(5)!=0||x.slot(15)!=a{t.Fatal("overwrite touched adjacent slot",tc)}
 }
}
