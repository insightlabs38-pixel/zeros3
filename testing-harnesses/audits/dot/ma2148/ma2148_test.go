package main

import (
 "bytes"
 "crypto/sha256"
 "testing"
)

func TestMA2148CompactionRetainsDecidingTomb(t *testing.T) {
 b9Grouped(t,3<<10)
 l:=newAuthLab(t)
 body:=bytes.Repeat([]byte("deciding authority state remains explicit\n"),50)
 other:=bytes.Repeat([]byte("secondary authority state for group rollover\n"),50)
 l.put("primary",body)
 l.put("secondary",other)
 build:=func(value []byte)*authRecord {
   r:=&authRecord{SHA:sha256.Sum256(value),Size:int64(len(value)),Form:authFormPin}
   for i:=0;i<len(value);i+=128 {
      v:=value[i:min(i+128,len(value))]
      h,e:=l.s.casWrite(v)
      mustOK(t,e)
      r.Pieces=append(r.Pieces,authPiece{h,int64(len(v))})
   }
   return r
 }
 head,tail:=build(body),build(other)
 step:=func(r *authRecord) {r.Gen++;mustOK(t,l.s.authPublish(r))}
 step(head)
 x:=&l.s.auth.ag
 prior:=x.win[head.SHA].seq
 for n:=0;x.last<=prior && n<30;n++ {step(tail)}
 if x.last<=prior {t.Fatal("initial group did not seal")}
 mustOK(t,l.s.authRetire(head.SHA))
 tomb:=x.win[head.SHA]
 if tomb.kind!=agTombFrame || tomb.seq<=prior {t.Fatal("expected deciding tomb in newer group",tomb)}
 for n:=0;x.last<=tomb.seq && n<30;n++ {step(tail)}
 if x.last<=tomb.seq || !x.groups[tomb.seq].sealed {t.Fatal("tomb group did not seal")}
 var rep AGReport
 l.s.auth.pubMu.Lock()
 e:=l.s.agRewrite([]*agGroup{x.groups[tomb.seq]},&rep)
 l.s.auth.pubMu.Unlock()
 mustOK(t,e)
 w:=x.win[head.SHA]
 if rep.Compacted!=1||rep.TombsDropped!=0||rep.FramesCopied!=1||x.groups[prior]==nil||w.kind!=agTombFrame||w.seq<=tomb.seq {t.Fatal("tomb copy and retained old group",rep,w,prior)}
 l.close()
 l.open()
 got,e:=l.s.authLoad(head.SHA)
 if e!=nil||got!=nil {t.Fatal("retired representation visible after reopen",e)}
 for k,v:=range l.want {
  _,raw,e:=l.s.GetObject("b",k)
  if e!=nil || !bytes.Equal(raw,v) {t.Fatal("raw object changed",k,e)}
 }
}
