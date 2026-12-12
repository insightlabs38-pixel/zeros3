package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "math/rand"
 "slices"
 "testing"
)

func TestMA2396PlannerWriterContract(t *testing.T){
 defer func(){ma2396WriteMode=0}()
 rnd:=rand.New(rand.NewSource(2396))
 input:=make([]byte,16*xdPieceSize+33)
 _,e:=rnd.Read(input);mustOK(t,e)
 steps:=[]int{0,1,xdPieceSize-1,3,2*xdPieceSize+1,17,5*xdPieceSize+13,xdPieceSize}
 var reported int
 for _,mode:=range []byte{0,1,2}{
    ma2396WriteMode=mode
    w:=&rgBlob{}
    ref:=&authPieceWriter{buf:make([]byte,0,xdPieceSize)}
    used:=0
    for i,k:=range steps {
       if i%2==0 {w.align(int64(k));ref.align(int64(k))}
       p:=input[used:used+k];used+=k
       n,e:=w.Write(p);mustOK(t,e)
       rn,e:=ref.Write(p);mustOK(t,e)
       if mode>0&&n!=rn||mode==0&&n!=0{t.Fatal("unexpected writer count",mode,n,rn)}
       if mode==0&&k>0{reported+=n}
    }
    w.align(-1);ref.align(-1)
    if _,e:=w.Write(input[used:]);e!=nil {t.Fatal(e)}
    _,e:=ref.Write(input[used:]);mustOK(t,e)
    ends:=w.finish()
    ps,e:=ref.finish();mustOK(t,e)
    if !bytes.Equal(w.b,input)||len(ps)!=len(ends){t.Fatal("writer contents or boundaries changed",mode)}
    at:=0
    for k,end:=range ends { if need:=ps[k];need.Len!=int64(end-at)||need.SHA!=sha256.Sum256(input[at:end]){t.Fatal("writer piece differs",mode,k)};at=end }
    // An ordinary writer consumer uses the returned count. Verify the existing
    // planner actually accepted its payload, and the count-only fix agrees.
    wc:=&rgBlob{}; n,e:=io.Copy(wc,bytes.NewReader(input))
    if mode==0 {if n!=0||e!=io.ErrShortWrite||!bytes.Equal(wc.b,input){t.Fatal("stock writer-count result missing",n,e)}} else if n!=int64(len(input))||e!=nil||!bytes.Equal(wc.b,input){t.Fatal("corrected writer count changed data",mode,n,e)}
 }
 t.Logf("MA2396 baseline initially reported=%d preserved_payload_bytes=%d",reported,len(input))
}

func TestMA2396PlannerEnvelopeBytes(t *testing.T){
 defer func(){ma2396WriteMode=0}()
 base,tgt:=df25Reloc(23961,2<<20+333)
 wp:=configuredAuthWParams(2,int64(len(base)),authWindowTuning{windowKiB:256,segmentKiB:32})
 wp.Coded,wp.Resid,wp.Demote=true,true,true
 sha:=sha256.Sum256(base)
 ix,e:=dwDcoreBuildWIndex(dwDcore_mem(base),int64(len(base)),wp.Anchor,wp.Workers,&sha);mustOK(t,e)
 var b []byte;var ends []int
 for _,mode:=range []byte{0,1,2}{
    ma2396WriteMode=mode; w:=&rgBlob{}
    _,e:=dwDcoreWEncode(w,dwDcore_mem(tgt),int64(len(tgt)),dwDcore_mem(base),int64(len(base)),ix,wp);mustOK(t,e)
    ee:=w.finish()
    if mode==0 {b=w.b;ends=ee} else if !bytes.Equal(b,w.b)||!slices.Equal(ends,ee){t.Fatal("windowed envelope bytes or cuts differ",mode)}
    restored,_,e:=df30Decode(w.b,base,wp);mustOK(t,e)
    if !bytes.Equal(restored,tgt){t.Fatal("restoration differs",mode)}
    t.Logf("MA2396 exact mode=%d bytes=%d pieces=%d sha=%x",mode,len(w.b),len(ee),sha256.Sum256(w.b))
 }
}

var ma2396Sink *rgBlob
func BenchmarkMA2396Writer(b *testing.B){
 for _,unit:=range []int{2<<10,30<<10,32<<10,128<<10,1<<20}{
 for _,mode:=range []byte{0,1,2}{b.Run(fmt.Sprintf("%d/%d",unit,mode),func(b *testing.B){
    ma2396WriteMode=mode;defer func(){ma2396WriteMode=0}()
    data:=make([]byte,8<<20+57);b.SetBytes(int64(len(data)));b.ReportAllocs();b.ResetTimer()
    for i:=0;i<b.N;i++{w:=&rgBlob{};for off:=0;off<len(data);off+=unit{end:=min(off+unit,len(data));w.align(int64(end-off));w.Write(data[off:end])};w.finish();ma2396Sink=w}
 })}
 }
}
