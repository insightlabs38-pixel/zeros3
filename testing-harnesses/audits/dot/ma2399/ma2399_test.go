package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "testing"
)

func TestMA2399WriterExact(t *testing.T) {
 payload:=make([]byte,3*xdPieceSize+111)
 for i:=range payload{payload[i]=byte(i*53)}
 w:=&rgBlob{}
 n,e:=io.Copy(w,bytes.NewReader(payload));mustOK(t,e)
 if n!=int64(len(payload))||!bytes.Equal(w.b,payload){t.Fatal("writer count or bytes differ",n)}
 ends:=w.finish()
 if len(ends)!=4||ends[0]!=xdPieceSize||ends[2]!=3*xdPieceSize||ends[3]!=len(payload){t.Fatal("unexpected piece cuts",ends)}
 if e,err:=w.Write(nil);e!=0||err!=nil{t.Fatal("empty write contract",e,err)}
 base,tgt:=df25Reloc(23961,2<<20+333)
 wp:=configuredAuthWParams(2,int64(len(base)),authWindowTuning{windowKiB:256,segmentKiB:32})
 wp.Coded,wp.Resid,wp.Demote=true,true,true
 sha:=sha256.Sum256(base)
 ix,e:=dwDcoreBuildWIndex(dwDcore_mem(base),int64(len(base)),wp.Anchor,wp.Workers,&sha);mustOK(t,e)
 w=&rgBlob{}
 _,e=dwDcoreWEncode(w,dwDcore_mem(tgt),int64(len(tgt)),dwDcore_mem(base),int64(len(base)),ix,wp);mustOK(t,e)
 if len(w.finish())!=23||fmt.Sprintf("%x",sha256.Sum256(w.b))!="e6a09ccfbac6d1992fbccd16057e03cf10f2bdf7333a53175c406fb96bda2e74"{t.Fatal("envelope or piece count changed")}
 decoded,_,e:=df30Decode(w.b,base,wp);mustOK(t,e)
 if !bytes.Equal(decoded,tgt){t.Fatal("restored bytes changed")}
 t.Logf("MA2399 count=%d encoded=%d cuts=%d",n,len(w.b),len(w.ends))
}
