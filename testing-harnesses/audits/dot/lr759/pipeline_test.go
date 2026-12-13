package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "slices"
 "testing"
)
type cut759 struct{lo,hi int;off int64}
type slot759 struct{ data []byte; cuts []cut759 }
func pipeline759(r io.Reader,size,nslot int)([]rescanned758,error){
 if size<cdcMaxChunkSize||nslot<2{return nil,fmt.Errorf("pipeline bounds")}
 free:=make(chan *slot759,nslot)
 ready:=make(chan *slot759,nslot-1)
 done:=make(chan []rescanned758,1)
 for range nslot{
  free<-&slot759{make([]byte,size),make([]cut759,0,size/cdcMinChunkSize+1)}
 }
 go func(){
  var result []rescanned758
  for s:=range ready{
   for _,c:=range s.cuts{result=append(result,rescanned758{sha256.Sum256(s.data[c.lo:c.hi]),c.off,c.hi-c.lo})}
   s.cuts=s.cuts[:0];free<-s
  }
  done<-result
 }()
 finish:=func(err error)([]rescanned758,error){
  close(ready)
  out:=<-done
  if err!=nil{return nil,err};return out,nil
 }
 s:=<-free
 a,b,scan,empty:=0,0,0,0
 var hash uint64
 var off int64
 eof:=false
 for{
  view:=s.data[a:min(b,a+cdcMaxChunkSize)]
  n,ns,nh:=cdcCut(view,scan,hash)
  if n==0&&eof{
   if len(view)==0{if len(s.cuts)>0{ready<-s};return finish(nil)}
   n,ns=len(view),0
  }
  scan,hash=ns,nh
  if n>0{
   s.cuts=append(s.cuts,cut759{a,a+n,off});a+=n;off+=int64(n)
   continue
  }
  if b==len(s.data){
   next:=<-free
   b=copy(next.data,s.data[a:b]); a=0
   ready<-s;s=next
  }
  m,e:=r.Read(s.data[b:]);b+=m
  if e==io.EOF{eof=true;continue}
  if e!=nil{return finish(e)}
  if m>0{empty=0}else{empty++;if empty==100{return finish(io.ErrNoProgress)}}
 }
}
func TestLR759PipelineEdge(t *testing.T){
 data:=make([]byte,9<<20)
 var x uint64=0xb053
 for i:=range data{x=x*6364136223846793005+1;data[i]=byte(x>>56)}
 for _,n:=range []int{0,1,cdcMinChunkSize,cdcTargetChunkSize-1,cdcMaxChunkSize,512<<10,513<<10,2<<20,len(data)}{
  want,e:=stock758(bytes.NewReader(data[:n]));if e!=nil{t.Fatal(e)}
  for _,frag:=range []int{17,4093,1<<20}{
   for _,sz:=range []int{cdcMaxChunkSize,2*cdcMaxChunkSize}{
    got,e:=pipeline759(split758{bytes.NewReader(data[:n]),frag},sz,2)
    if e!=nil||!slices.Equal(want,got){t.Fatal("changed streaming plan",n,frag,sz,e)}
   }
  }
 }
 if d,e:=pipeline759(noProgress758{},cdcMaxChunkSize,2);d!=nil||e!=io.ErrNoProgress{t.Fatal("stalled source",e)}
}
