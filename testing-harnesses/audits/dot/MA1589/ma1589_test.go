package main
import("fmt";"strings";"testing")
func TestMA1589PairedProofLargeJournal(t *testing.T){
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 put:=func(i int){
  key:=fmt.Sprintf("valid-key-%04d/%s",i%311,strings.Repeat("long-directory/",55))
  _,e:=s.PutObject("b",key,[]byte(fmt.Sprintf("revision-%05d",i)),"text/plain",nil);mustOK(t,e)
 }
 for i:=range 1420{put(i)}
 prev,e:=readJournalCursor(dir,nil);mustOK(t,e)
 mustOK(t,s.nsConsolidate(true))
 for i:=1420;i<1441;i++{put(i)}
 check:=func(expectPair bool){
  view,e:=OpenStoreShared(dir);mustOK(t,e);defer view.Close()
  end,_:=view.journalEnd()
  st:=view.journal.log.st.Load()
  var seal,prior int64
  if st!=nil{seal=st.desc.End}
  if g:=view.ns.gen;g!=nil&&g.meta.Published{prior=g.meta.Offset}
  if got:=journalCursorPairable(prev.Offset,end,journalCursorBlock,seal,prior);got!=expectPair{
   t.Fatalf("routing=%v want=%v previous=%d end=%d seal=%d prior=%d",got,expectPair,prev.Offset,end,seal,prior)
  }
  for _,p:=range []*journalCursor{nil,&prev}{
   got,e:=readJournalCursorJ1(view,p);mustOK(t,e)
   want,e:=ma1585ReferenceCursor(view,p);mustOK(t,e)
   if got!=want{t.Fatalf("current or previous proof changed: %+v != %+v",got,want)}
  }
 }
 check(true)
 df40Seal(t,s)
 for i:=1441;i<1450;i++{put(i)}
 check(false)
}
func TestMA1589RouteControls(t *testing.T){
 B:=int64(16<<20)
 for _,x:=range []struct{p,e,s,k int64;want bool}{
  {1<<20,(1<<20)+50,0,0,true},
  {(1<<20)-1,(1<<20)+50,0,0,false},
  {B-50,B+10,0,0,false},
  {B-50,B,0,B,false},
  {B-50,B,0,B-3,true},
  {B-50,B,20,0,false},
  {B+1<<20, B+(2<<20),B,0,true},
 }{if g:=journalCursorPairable(x.p,x.e,B,x.s,x.k);g!=x.want{t.Fatalf("route %+v -> %v",x,g)}}
}
