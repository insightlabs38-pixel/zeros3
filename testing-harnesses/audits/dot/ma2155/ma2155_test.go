package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "maps"
 "slices"
 "testing"
)

func TestMA2155SealedScratchDoesNotEscapeReload(t *testing.T) {
 b9Grouped(t,32<<10)
 l:=newAuthLab(t)
 var records []*authRecord
 for i:=range 18 {
    k:=fmt.Sprintf("body-%02d",i)
    body:=b5Text(uint64(i)*313+19,2048+i*531)
    l.put(k,body)
    r:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin}
    step:=128+(i%3)*128
    for j:=0;j<len(body);j+=step {
       v:=body[j:min(j+step,len(body))]
       h,e:=l.s.casWrite(v);mustOK(t,e)
       r.Pieces=append(r.Pieces,authPiece{h,int64(len(v))})
    }
    records=append(records,r)
 }
 for n:=range 16 {
    for j,r:=range records {
       if n!=0 && j>=4 && n%(2+j%5)!=0 {continue}
       r.Gen++;mustOK(t,l.s.authPublish(r))
    }
 }
 x:=&l.s.auth.ag
 before:=maps.Clone(x.win)
 if len(x.groups)<4 || len(x.groups[x.last].ents)==0 || x.groups[x.last].sealed {t.Fatal("need multiple seals and active fallback")}
 active:=slices.Clone(x.groups[x.last].ents)
 live:=map[uint64]int64{}
 for q,g:=range x.groups {live[q]=g.live}
 l.close()
 for range 3 {
    l.open()
    mustOK(t,l.s.agRefresh())
    x=&l.s.auth.ag
    if !maps.Equal(before,x.win)||len(live)!=len(x.groups)||!slices.Equal(active,x.groups[x.last].ents) {t.Fatal("exact active and winner index")}
    for q,g:=range x.groups {if g.live!=live[q]||(g.sealed&&len(g.ents)!=0) {t.Fatal("group accounting or seal retention",q)}}
    for k,v:=range l.want {
       _,raw,e:=l.s.GetObject("b",k)
       if e!=nil||!bytes.Equal(raw,v) {t.Fatal("exact reopened object",k,e)}
    }
    l.close()
 }
}
