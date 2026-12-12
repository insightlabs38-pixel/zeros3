//go:build linux

package main

import (
 "bytes"
 "fmt"
 "slices"
 "testing"
)

func TestMA2380RemoteSpanDescriptorLifecycle(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 backend:=newDF22Remote(t)
 dir,objects:=df22Store(t,16,1_200_000)
 df22Init(t,dir,backend,"ma2380")
 s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
 opt:=DefaultRemoteOffloadOptions();opt.Apply=true
 rep,e:=s.remoteOffload(opt);mustOK(t,e)
 if rep.Packs==0||rep.VerifyBytes!=rep.ObjectBytes{t.Fatal("fixture backend traffic not verified")}
 var key,path,id string
 var body *remoteBody
 ks:=make([]string,0,len(objects));for k:=range objects{ks=append(ks,k)};slices.Sort(ks)
 for _,k:=range ks{
  _,m,e:=s.headServed("b",k);mustOK(t,e)
  st:=s.packSnap();l,ok:=st.lookup(m.sum(0))
  if !ok||m.length(0)<16<<10{continue}
  p:=st.packs[l.pack];b:=remoteBodyAt(p.path)
  if b!=nil&&b.side.ReadIndexBytes>0{key,path,id,body=k,p.path,p.id,b;break}
 }
 if body==nil{t.Fatal("no verified remote first span")}
 const lo,hi=1601,5696
 want:=objects[key][lo:hi+1]
 read:=func()error{
  _,_,got,e:=s.GetObjectRange("b",key,byteRange{lo,hi})
  if e!=nil{return e}
  if !bytes.Equal(got,want){return fmt.Errorf("read mismatch for %s",key)}
  return nil
 }
 for range 5{mustOK(t,read())}
 held,e:=s.fds.get(path);mustOK(t,e)
 if held.f.body!=body{t.Fatal("pre-recall descriptor is not the looked-up stub generation")}
 _,e=s.remoteRecall(nil,true);mustOK(t,e);mustOK(t,s.reloadPacks())
 if remoteBodyAt(path)!=nil{t.Fatal("recall did not publish local pack")}
 d,e:=s.fds.get(path);mustOK(t,e)
 if d==held||d.f.body!=nil||!held.dead{t.Fatal("descriptor cache did not retire old stub generation")}
 s.fds.put(d)
 s.fds.put(held)
 mustOK(t,read())
 _,e=s.remoteCollect(0,true);mustOK(t,e)
 opt.IDs=[]string{id}
 out,e:=s.remoteOffload(opt);mustOK(t,e)
 if b:=remoteBodyAt(path);b==nil||b==body||out.Packs!=1||out.VerifyBytes!=out.ObjectBytes{t.Fatalf("unverified new stub generation: %+v",out)}
 errs:=make(chan error,32)
 for range 8{go func(){for range 4{errs<-read()}}()}
 for range 32{mustOK(t,<-errs)}
 d,e=s.fds.get(path);mustOK(t,e)
 if d.f.body!=remoteBodyAt(path){t.Fatal("cache retained a mismatched body identity")}
 s.fds.put(d)
}
