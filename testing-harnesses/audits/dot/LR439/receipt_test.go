package main
import("archive/tar";"bytes";"compress/gzip";"io";"os";"strings";"testing")
func lr439Upstream(t *testing.T,name string)([]byte,[][]byte){
 t.Helper()
 compressed,e:=os.ReadFile("../../lr430/inputs/"+name+".tar.gz");mustOK(t,e)
 f,e:=os.Open("../../lr430/inputs/"+name+".tar.gz");mustOK(t,e);defer f.Close()
 gz,e:=gzip.NewReader(f);mustOK(t,e);defer gz.Close()
 tr:=tar.NewReader(gz)
 var files [][]byte
 var total int
 for total<6<<20 {
  h,e:=tr.Next();if e==io.EOF{break};mustOK(t,e)
  if h.Size<1024||h.Size>512<<10{continue}
  if !(strings.HasSuffix(h.Name,".c")||strings.HasSuffix(h.Name,".h")||strings.HasSuffix(h.Name,".md")||strings.HasSuffix(h.Name,".1")){continue}
  b,e:=io.ReadAll(tr);mustOK(t,e)
  files=append(files,b);total+=len(b)
 }
 if total<512<<10{t.Fatalf("missing source texts: %d",total)}
 return compressed,files
}
func TestLR439RepackProbeLayout(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,name:=range []string{"curl-8.14.1","nginx-1.28.0"}{
  gz,texts:=lr439Upstream(t,name)
  for _,order:=range []string{"front","back","interleave"}{
   t.Run(name+"/"+order,func(t *testing.T){
    dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    buf:=make([]byte,0,8<<20)
    for _,b:=range texts{buf=append(buf,b...)}
    portions:=8
    textBytes:=min(len(buf),3*len(gz)/5)
    gzParts:=make([][]byte,portions)
    textParts:=make([][]byte,portions)
    for j:=0;j<portions;j++{
      gzParts[j]=gz[j*len(gz)/portions:(j+1)*len(gz)/portions]
      textParts[j]=buf[j*textBytes/portions:(j+1)*textBytes/portions]
    }
    objs:=[][]byte{}
    for j:=0;j<portions;j++{
      if order=="interleave"{objs=append(objs,gzParts[j],textParts[j])}
    }
    if order=="front"{objs=append(append(objs,textParts...),gzParts...)}
    if order=="back"{objs=append(append(objs,gzParts...),textParts...)}
    _,e=s.PutObject("b","joined-upstream-stream",bytes.Join(objs,nil),"application/octet-stream",nil);mustOK(t,e)
    mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    live:=rr.liveSet();st:=s.packSnap()
    var p packUsage
    for _,u:=range s.packUsagesLive(live){if u.Size>p.Size{p=u}}
    if p.Size<1<<20{t.Fatalf("missing packed fixture: %d",p.Size)}
    _,es,e:=loadPackFile(st.packs[p.idx].path);mustOK(t,e)
    var h packHandles;defer h.close()
    c:=newBlockCompressor(true,0)
    rows,logical,saved:=0,0,0
    for _,r:=range es{
      if r.codec!=packCodecRaw||r.logical==0||!live.has(r.sha){continue}
      l:=packLoc{pack:p.idx,tier:p.tier,codec:r.codec,logical:r.logical,stored:r.stored,off:r.off}
      data,e:=st.readPackedH(r.sha,l,&h);mustOK(t,e)
      b,_:=c.encode(data)
      rows++;logical+=len(data);saved+=len(data)-len(b)
      t.Logf("record family=%s order=%s n=%d pos=%d size=%d saved=%d",name,order,rows,r.off,len(data),len(data)-len(b))
    }
    if rows<6{t.Fatal("insufficient pack sample",rows)}
    t.Logf("pack family=%s order=%s bytes=%d reclaimable=%d rows=%d logical=%d saved=%d",name,order,p.Size,p.Reclaimable,rows,logical,saved)
    report,e:=s.Verify(true);mustOK(t,e);if !report.OK(){t.Fatal(report.Issues)}
   })
  }
 }
}
