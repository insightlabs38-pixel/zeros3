package main

import (
 "bytes"
 "crypto/sha256"
 "errors"
 "os"
 "path/filepath"
 "slices"
 "testing"
)

func TestMA2174WideGenerationFenceExact(t *testing.T) {
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"curl-*.tar.gz"))
 if e!=nil||len(paths)!=4 {t.Fatal("pinned source fixtures",e)}
 source:=lr651Tar(t,paths[2])
 var names []string
 for k,v:=range source {if len(v)>=64<<10 {names=append(names,k)}};slices.Sort(names)
 src:=source[names[0]][:64<<10]
 l:=newAuthLab(t)
 mustOK(t,l.s.ensureFeature(agFeature))
 base:=bytes.Clone(src[:256])
 baseSHA,e:=g1Pin(l.s,base)
 mustOK(t,e)
 ops:=[]xdOp{{base:0,tpos:0,n:256},{base:-1,tpos:256,n:int64(len(src)-256),lit:src[256:]}}
 sha:=sha256.Sum256(src)
 wire,bases,e:=xdEncodeOpsPol(df16Srcs([][]byte{base}),ops,src,sha,xdEncOpts{span:16<<10,coding:true})
 mustOK(t,e)
 if len(bases)!=1||bases[0].SHA!=baseSHA {t.Fatal("native delta base")}
 // A different pin input keeps both winning generations independently visible.
 pinBody:=source[names[1]][:32<<10]
 records:=[]struct{ key string; source, encoded []byte; r *authRecord }{
   {"delta",src,wire,&authRecord{SHA:sha,Size:int64(len(src)),Depth:1,Gen:1,Form:authFormDelta,Bases:bases,Sketch:make([]uint64,16)}},
   {"pin",pinBody,pinBody,&authRecord{SHA:sha256.Sum256(pinBody),Size:int64(len(pinBody)),Gen:1,Form:authFormPin}},
 }
 for _,x:=range records {
   l.put(x.key,x.source)
   for i:=range 64 {
      a,b:=i*len(x.encoded)/64,(i+1)*len(x.encoded)/64
      if a==b {t.Fatal("normal nonempty component")}
      h,e:=l.s.casWrite(x.encoded[a:b]);mustOK(t,e)
      x.r.Pieces=append(x.r.Pieces,authPiece{h,int64(b-a)})
   }
   mustOK(t,l.s.authPublish(x.r))
   if err:=l.s.authPublish(x.r);!errors.Is(err,errAuthStale){t.Fatal("exact previous generation fence",x.key,err)}
   x.r.Gen++
   mustOK(t,l.s.authPublish(x.r))
   loc:=l.s.auth.ag.win[x.r.SHA]
   src,e:=os.ReadFile(l.s.agPath(loc.seq));mustOK(t,e)
   payload,e:=x.r.marshal();mustOK(t,e)
   if !bytes.Equal(src[loc.off:loc.off+loc.n],agFrame(agRecordFrame,payload)){t.Fatal("exact persisted frame",x.key)}
 }
 l.close();l.open()
 for _,x:=range records {
   _,got,e:=l.s.GetObject("b",x.key)
   if e!=nil||!bytes.Equal(got,x.source){t.Fatal("exact reopened wide writer",x.key,e)}
 }
}
