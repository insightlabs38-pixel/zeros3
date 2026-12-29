package main
import("crypto/sha256";"fmt";"io";"os";"runtime";"testing";"time")
type narCountScratch3603 struct{r io.ReaderAt;n,c int64}
func(r *narCountScratch3603)ReadAt(p []byte,o int64)(int,error){n,e:=r.r.ReadAt(p,o);r.n+=int64(n);r.c++;return n,e}
func TestNARParserScratch3603(t *testing.T){
 base:="/workspace/scratch/59970b1bf780/zs-nar3543/"
 for _,tag:=range []string{"original","holdout","listing3588-fixtures/valid","listing3588-fixtures/raw-name"}{
  f,e:=os.Open(base+tag+".nar");if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)}
  a,e:=OpenNAR(f,st.Size(),0,0);if e!=nil{t.Fatal(e)};b,e:=OpenNARScratch3603(f,st.Size(),0,0);if e!=nil||a.NodeCount()!=b.NodeCount(){t.Fatal(e)}
  paths:=make([]string,a.NodeCount());qs:=[]string{}
  for i:=0;i<a.NodeCount();i++{x,e:=a.Node(i);if e!=nil{t.Fatal(e)};y,e:=b.Node(i);if e!=nil||x!=NARNode(y){t.Fatal(tag,i,x,y,e)};n,e:=a.Name(i);if e!=nil{t.Fatal(e)};m,e:=b.Name(i);if e!=nil||n!=m{t.Fatal("name",i,e)}
   if i>0{paths[i]=paths[x.Parent]+"/"+n}else{paths[i]=""}
   if x.Kind=="symlink"{l,e:=a.Readlink(i);if e!=nil{t.Fatal(e)};r,e:=b.Readlink(i);if e!=nil||l!=r{t.Fatal("link",i,e)}}
   if x.Kind=="regular"&&x.Size>0{qs=append(qs,paths[i]);fa,e:=a.OpenFile(i);if e!=nil{t.Fatal(e)};fb,e:=b.OpenFile(i);if e!=nil{t.Fatal(e)};n:=min(x.Size,int64(512));p,q:=make([]byte,n),make([]byte,n);_,e=fa.ReadAt(p,x.Size-n);if e!=nil{t.Fatal(e)};_,e=fb.ReadAt(q,x.Size-n);if e!=nil||sha256.Sum256(p)!=sha256.Sum256(q){t.Fatal("raw",i,e)}}
  }
  type stats struct{Bytes,Calls int64;Alloc uint64;Wall time.Duration}
  run:=func(opt,lookup bool)stats{rr:=&narCountScratch3603{r:f};runtime.GC();var x,y runtime.MemStats;runtime.ReadMemStats(&x);start:=time.Now()
   if opt{q:=b;if lookup{copy:=*b;copy.r=rr;q=&copy;for _,p:=range qs{if _,e:=q.Lookup(p);e!=nil{t.Fatal(e)}}}else{if _,e:=OpenNARScratch3603(rr,st.Size(),0,0);e!=nil{t.Fatal(e)}}}else{q:=a;if lookup{copy:=*a;copy.r=rr;q=&copy;for _,p:=range qs{if _,e:=q.Lookup(p);e!=nil{t.Fatal(e)}}}else{if _,e:=OpenNAR(rr,st.Size(),0,0);e!=nil{t.Fatal(e)}}}
   runtime.ReadMemStats(&y);return stats{rr.n,rr.c,y.TotalAlloc-x.TotalAlloc,time.Since(start)}
  }
  var opOld,opNew,lookOld,lookNew []stats;for i:=0;i<4;i++{if i%2==0{opOld=append(opOld,run(false,false));opNew=append(opNew,run(true,false));lookOld=append(lookOld,run(false,true));lookNew=append(lookNew,run(true,true))}else{opNew=append(opNew,run(true,false));opOld=append(opOld,run(false,false));lookNew=append(lookNew,run(true,true));lookOld=append(lookOld,run(false,true))}}
  for i:=range opOld{if opOld[i].Bytes!=opNew[i].Bytes||opOld[i].Calls!=opNew[i].Calls||lookOld[i].Bytes!=lookNew[i].Bytes||lookOld[i].Calls!=lookNew[i].Calls{t.Fatal("exact read geometry changed")}}
  fmt.Printf("actual %s nodes=%d lookups=%d open-old=%+v open-new=%+v lookup-old=%+v lookup-new=%+v\n",tag,a.NodeCount(),len(qs),opOld,opNew,lookOld,lookNew)
  f.Close()
 }
}
