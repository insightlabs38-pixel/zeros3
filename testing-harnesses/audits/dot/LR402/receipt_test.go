package main

import ("testing";"bytes";"io";"os";"archive/tar";"compress/gzip";"crypto/sha256";"slices";"sort";"fmt";"math/rand";"runtime";"time")

func lr402Load(t *testing.T, file string, cap int64) []byte {
 t.Helper()
 f,e:=os.Open("../../ma849/archives/"+file);if e!=nil {t.Fatal(e)}
 g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
 p,e:=io.ReadAll(io.LimitReader(g,cap));g.Close();f.Close();if e!=nil{t.Fatal(e)}
 return p
}
func lr402Repack(t *testing.T,a []byte) []byte {
 t.Helper()
 type member struct {h tar.Header; b []byte}
 tr:=tar.NewReader(bytes.NewReader(a))
 var rows []member
 for {
  h,e:=tr.Next();if e!=nil{break}
  b,e:=io.ReadAll(tr);if e!=nil{break}
  rows=append(rows,member{*h,b})
 }
 slices.SortStableFunc(rows,func(a,b member)int{
  if a.h.Size>b.h.Size{return -1};if a.h.Size<b.h.Size{return 1}
  if a.h.Name<b.h.Name{return -1};if a.h.Name>b.h.Name{return 1};return 0
 })
 var out bytes.Buffer
 tw:=tar.NewWriter(&out)
 for _,x:=range rows {
  if e:=tw.WriteHeader(&x.h);e!=nil{t.Fatal(e)}
  if _,e:=tw.Write(x.b);e!=nil{t.Fatal(e)}
 }
 if e:=tw.Close();e!=nil{t.Fatal(e)}
 return out.Bytes()
}
func lr402Replay(w *dwDcoreWRecord,v *dwDcore_pageView,dst io.Writer,mode int)(nops int,err error) {
 scratch:=make([]byte,w.maxWindow)
 full:=sha256.New()
 for i,f:=range w.frames {
  out:=scratch[:f.tlen];at:=w.tstart[i]
  exec:=func(op xdOp)error{
   r:=out[op.tpos-at:op.tpos-at+op.n]
   if op.base<0 {copy(r,op.lit);return nil}
   if e:=v.copyTo(op.off,r);e!=nil{return e}
   for j,x:=range op.res {r[j]+=x}
   return nil
  }
  count:=func(o xdOp)error{if o.base>=0{nops++};return exec(o)}
  if mode==0 {
   if e:=w.frameOps(i,count);e!=nil{return nops,e}
  } else {
   var seq []xdOp
   collect:=func(o xdOp)error{
    if o.base<0{return exec(o)}
    seq=append(seq,o);nops++;return nil
   }
   flush:=func()error{
    slices.SortFunc(seq,func(a,b xdOp)int{if a.off<b.off{return -1};if a.off>b.off{return 1};return 0})
    for _,o:=range seq {if e:=exec(o);e!=nil{return e}}
    clear(seq);seq=seq[:0];return nil
   }
   if mode==1||!w.segmented {
    if e:=w.frameOps(i,collect);e!=nil{return nops,e}
    if e:=flush();e!=nil{return nops,e}
   }else{
    layout,e:=w.segments(i);if e!=nil{return nops,e}
    for _,s:=range layout {
     if e:=w.segmentOps(s,collect);e!=nil{return nops,e}
     if e:=flush();e!=nil{return nops,e}
    }
   }
  }
  if sha256.Sum256(out)!=f.sum{return nops,dwDcoreErrWindowAuth}
  full.Write(out)
  if _,e:=dst.Write(out);e!=nil{return nops,e}
 }
 var h [32]byte;full.Sum(h[:0]);if h!=w.SHA{return nops,dwDcoreErrWindowAuth}
 return nops,nil
}
func TestLR402Locality(t *testing.T) {
 for _,k:=range []string{"nginx","curl","jq-repack","striped"} {
  var a,b []byte
  switch k {
  case "nginx":a=lr402Load(t,"release-1.26.3.tar.gz",10<<20);b=lr402Load(t,"release-1.29.4.tar.gz",10<<20)
  case "curl":a=lr402Load(t,"curl-8_15_0.tar.gz",11<<20);b=lr402Load(t,"curl-8_17_0.tar.gz",11<<20)
  case "jq-repack":a=lr402Load(t,"jq-1.8.1.tar.gz",12<<20);b=lr402Repack(t,a)
  case "striped":
   a=make([]byte,8<<20);q:=rand.New(rand.NewSource(1170));q.Read(a)
   for i:=range 64 {for j:=range 128 {p:=(j*64+i)*1024;b=append(b,a[p:p+1024]...)}}
  }
  br,ar:=bytes.NewReader(b),bytes.NewReader(a);h:=sha256.Sum256(a);want:=sha256.Sum256(b)
  p:=dwDcoreDefaultWParams();p.Window=1<<20;p.Segment=32<<10;p.Coded=true;p.Resid=true;p.Demote=true;p.Workers=2;p.Anchor.MaxAnchors=1<<19
  x,e:=dwDcoreBuildWIndex(ar,int64(len(a)),p.Anchor,p.Workers,&h);if e!=nil{t.Fatal(e)}
  var buf bytes.Buffer
  st,e:=dwDcoreWEncode(&buf,br,int64(len(b)),ar,int64(len(a)),x,p);if e!=nil{t.Fatal(e)}
  w,e:=dwDcoreOpenWRecord(bytes.NewReader(buf.Bytes()),int64(buf.Len()));if e!=nil{t.Fatal(e)}
  for _,capacity:=range []int{2,8,32,256} {
   for round:=range 3 {
    for _,mode:=range [][]int{{0,1,2,0},{2,0,0,1},{1,0,2,0}}[round] {
     hash:=sha256.New();v:=dwDcore_newPageView(ar,int64(len(a)),p.PageSize,capacity)
     var m,n runtime.MemStats;runtime.ReadMemStats(&m);at:=time.Now()
     ops,e:=lr402Replay(w,v,hash,mode)
     dur:=time.Since(at);runtime.ReadMemStats(&n)
     var got [32]byte;hash.Sum(got[:0])
     if e!=nil||got!=want{t.Fatalf("full round-trip %s %d %d: %v",k,capacity,mode,e)}
     t.Logf("LR402 shape=%s capacity=%d round=%d mode=%d read_bytes=%d ops=%d allocated=%d ns=%d literal=%d copy=%d",k,capacity,round,mode,v.Reads,ops,n.TotalAlloc-m.TotalAlloc,dur.Nanoseconds(),st.LiteralBytes,st.CopyBytes)
    }
   }
  }
 }
}
var _=sort.Ints
var _=fmt.Sprintf
