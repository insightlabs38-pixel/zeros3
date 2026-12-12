package main

import (
 "bytes"
 "crypto/sha256"
 "os"
 "path/filepath"
 "slices"
 "testing"
)

// A single legitimate large metadata record may exceed the ordinary group
// target. It must still use the same framing and reopen exactly.
func TestMA2145OversizedNormalGroupReopen(t *testing.T) {
 archives,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-*.tar.gz"))
 if e!=nil||len(archives)<3 {t.Fatal("pinned nginx corpus",e)}
 data:=lr651Tar(t,archives[len(archives)-1])
 var names []string
 for k,b:=range data {if len(b)>=512 {names=append(names,k)}}
 slices.Sort(names)
 if len(names)==0 {t.Fatal("release sources")}
 piece:=data[names[0]][128:160]
 l:=newAuthLab(t)
 body:=bytes.Repeat(piece,34_000)
 l.put("oversized",body)
 mustOK(t,l.s.ensureFeature(agFeature))
 h,e:=l.s.casWrite(piece); mustOK(t,e)
 rec:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Gen:1,Form:authFormPin,Pieces:make([]authPiece,34_000)}
 for i:=range rec.Pieces {rec.Pieces[i]=authPiece{h,int64(len(piece))}}
 mustOK(t,l.s.authPublish(rec))
 q:=l.s.auth.ag.last
 p:=l.s.agPath(q)
 st,e:=os.Stat(p); mustOK(t,e)
 if st.Size()<=agTargetBytes {t.Fatal("large valid group fixture",st.Size())}
 l.close()
 g,e:=agOpenGroup(p,q);mustOK(t,e);defer g.f.Close()
 if g.size!=st.Size()||g.end<agTargetBytes||len(g.ents)!=1||len(g.damaged)!=0||g.ents[0].sha!=rec.SHA {t.Fatal("oversized native map",g.size,g.end,len(g.ents),g.damaged)}
 l.open()
 got,e:=l.s.authLoad(rec.SHA)
 if e!=nil||got==nil||!slices.Equal(got.Pieces,rec.Pieces) {t.Fatal("reopen original record",e)}
 _,raw,e:=l.s.GetObject("b","oversized")
 if e!=nil||!bytes.Equal(raw,body) {t.Fatal("reopen exact bytes",e)}
 t.Logf("MA2145 group=%d snapshot=%d target=%d pieces=%d object_bytes=%d sealed=%t",q,g.size,agTargetBytes,len(rec.Pieces),len(raw),g.sealed)
}
