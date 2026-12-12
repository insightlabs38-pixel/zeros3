package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "os"
 "testing"
)

func TestMA2159NativeSealMatchesStock(t *testing.T) {
 b9Grouped(t,64<<10)
 l:=newAuthLab(t)
 var records []*authRecord
 for i:=range 12 {
   body:=b5Text(uint64(i)*8191+7,(i+3)*1024)
   r:=&authRecord{SHA:sha256.Sum256(body),Form:authFormPin,Size:int64(len(body))}
   for j:=0;j<len(body);j+=192 {
     p:=body[j:min(j+192,len(body))]
     h,e:=l.s.casWrite(p);mustOK(t,e)
     r.Pieces=append(r.Pieces,authPiece{h,int64(len(p))})
   }
   records=append(records,r)
 }
 for range 20 {for _,r:=range records {r.Gen++;mustOK(t,l.s.authPublish(r))}}
 x:=&l.s.auth.ag
 if len(x.groups)<3 {t.Fatal("actual multiple sealed groups")}
 var checked int
 for q,g:=range x.groups {
  if !g.sealed {continue}
  f,e:=os.Open(l.s.agPath(q));mustOK(t,e)
  raw,e:=os.ReadFile(l.s.agPath(q));mustOK(t,e)
  ix,end,ok:=agReadSeal(f,q,int64(len(raw)))
  f.Close()
  if !ok||end!=int64(len(raw)) {t.Fatal("native seal invariant",q,end)}
  at:=binary.LittleEndian.Uint64(raw[len(raw)-agTrailerLen:])
  want:=agFrame(agSealFrame,agSealPayload(ix))
  want=append(binary.LittleEndian.AppendUint64(want,at),agTrailMagic...)
  if !bytes.Equal(want,raw[at:]) {t.Fatal("complete native seal differs",q)}
  checked++
 }
 if checked<2{t.Fatal("insufficient distinct sealed frames")}
 l.close();l.open()
 for _,r:=range records {
  out,e:=l.s.authLoad(r.SHA);mustOK(t,e)
  want,e:=r.marshal();mustOK(t,e)
  got,e:=out.marshal();mustOK(t,e)
  if !bytes.Equal(got,want){t.Fatal("exact reopened authority record")}
 }
}
