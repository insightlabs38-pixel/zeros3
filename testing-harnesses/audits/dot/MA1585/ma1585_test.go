package main
import("bytes";"fmt";"slices";"testing")
func TestMA1585AlignedUnalignedHashes(t *testing.T){
 data:=bytes.Repeat([]byte("native journal checkpoint receipts"),1<<17)
 for _,block:=range []int64{4096,1<<20,16<<20}{
  for _,n:=range []int64{0,27,4096,4097,1<<20,2<<20,3<<20|91}{
   for _,known:=range []int64{0,n/2,n}{
    r:=bytes.NewReader(data)
    prior,e:=ma1585Reference(r,knownKnown(known),block,nil,0);mustOK(t,e)
    got,e:=journalBlockHashesN(r,n,block,prior,knownKnown(known));mustOK(t,e)
    want,e:=ma1585Reference(r,n,block,prior,knownKnown(known));mustOK(t,e)
    if !slices.Equal(got,want){t.Fatalf("journal proof changed at %d/%d/%d",block,n,known)}
   }
  }
 }
}
func knownKnown(n int64)int64{if n>0&&n<journalHeaderSize+4{return 0};return n}
func TestMA1585ValidHistory(t *testing.T){
 oldNS,oldCur:=nsHashBlock,journalCursorBlock
 defer func(){nsHashBlock,journalCursorBlock=oldNS,oldCur}()
 for _,lane:=range []struct{name string;block int64;maint int}{{"fresh",16<<20,0},{"published",4096,1},{"sealed",4096,2}}{
  nsHashBlock,journalCursorBlock=lane.block,lane.block
  t.Run(lane.name,func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   put:=func(i int){_,e:=s.PutObject("b",fmt.Sprintf("k-%03d",i%41),[]byte(fmt.Sprintf("body-%04d",i)),"text/plain",nil);mustOK(t,e)}
   for i:=range 96{put(i)}
   a,e:=readJournalCursor(dir,nil);mustOK(t,e)
   for i:=96;i<134;i++{put(i)}
   if lane.maint>0{mustOK(t,s.nsConsolidate(true))}
   if lane.maint==2{df40Seal(t,s)}
   b,e:=readJournalCursor(dir,&a);mustOK(t,e)
   for i:=134;i<158;i++{put(i)}
   cs,e:=OpenStoreShared(dir);mustOK(t,e);defer cs.Close()
   for _,p:=range []*journalCursor{nil,&a,&b}{
    got,e:=readJournalCursorJ1(cs,p);mustOK(t,e)
    want,e:=ma1585ReferenceCursor(cs,p);mustOK(t,e)
    if got!=want{t.Fatalf("published cursor changed: %+v != %+v",got,want)}
   }
  })
 }
}
