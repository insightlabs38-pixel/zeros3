package main
import("bytes";"crypto/sha256";"fmt";"os";"runtime";"slices";"sync/atomic";"syscall";"testing")
var ma1190Mode atomic.Int64
func ma1193CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func ma1188Pack(t *testing.T,dir string,rows,size int,compress bool)(string,[]packEntry){
 f,e:=os.CreateTemp(dir,"case-*.tmp");mustOK(t,e)
 b:=&packBuilder{f:f,path:f.Name(),w:newPackWriter(f),entries:make([]packEntry,0,rows),off:packHeaderSize,v2:true}
 var hdr [packHeaderSize]byte;putPackHeaderV(hdr[:],true);b.w.Write(hdr[:])
 c:=newBlockCompressor(compress,0)
 for j:=0;j<rows;j++{
  n:=size
  if n>4096{n=n-((rows-j-1)%7)*(n/12)}
  var raw []byte
  if !compress{raw=genRandomBytes(int64(118800+j),n)}else{
   var z bytes.Buffer
   for z.Len()<n{fmt.Fprintf(&z,"fixture=%d cursor=%d event=write complete segment size=%d\n",j,z.Len(),n)}
   raw=z.Bytes()[:n]
  }
  data,codec:=c.encode(raw)
  b.addEncoded(sha256.Sum256(raw),n,data,codec)
 }
 path,entries,e:=b.Finish();mustOK(t,e)
 info,_,e:=statPackFile(path);mustOK(t,e)
 final:=dir+"/"+info.id+packFileSuffix;mustOK(t,os.Rename(path,final))
 return final,entries
}

func TestMA1193VerifierKernel(t *testing.T){
 type pack struct{name,path string;entries []packEntry}
 var seq []pack
 for _,f:=range []struct{label string;rows,size int;compress bool}{
  {"small-raw",1024,1024,false},{"wide-raw",96,256<<10,false},
  {"small-compressed",1024,1024,true},{"wide-compressed",96,256<<10,true},
 }{
  path,e:=ma1188Pack(t,t.TempDir(),f.rows,f.size,f.compress)
  seq=append(seq,pack{f.label,path,e})
 }
 cases:=[][]pack{{seq[0]},{seq[1]},{seq[2]},{seq[3]},{seq[1],seq[0],seq[3],seq[2],seq[0]}}
 for _,ps:=range cases{
  name:=ps[0].name;if len(ps)>1{name="wide-small-oscillation"}
  t.Run(name,func(t *testing.T){
   for rep,order:=range [][3]int{{0,1,2},{1,2,0},{2,0,1},{0,2,1},{2,1,0},{1,0,2}}{
    for _,mode:=range order{
     var w *ma1190Scratch
     if mode!=0{w=&ma1190Scratch{shareReader:mode==2}}
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=ma1193CPU()
     for i:=0;i<4;i++{
      for _,p:=range ps{
       info,es,e:=verifyPackFileSeedWork(p.path,nil,nil,false,w);mustOK(t,e)
       if !slices.Equal(p.entries,es)||info.records!=len(es){t.Fatal("verified rows changed",mode)}
      }
     }
     c:=ma1193CPU()-start;runtime.ReadMemStats(&b)
     retained:=0
     if w!=nil{retained=cap(w.payload)+cap(w.decoded);if w.reader!=nil{retained+=w.reader.Size()}}
     for _,p:=range ps{
      n:=0
      _,_,e:=verifyPackFileSeedWork(p.path,func(row packEntry,data,wire []byte)bool{
       if sha256.Sum256(data)!=row.sha||len(wire)!=int(row.stored){t.Fatal("verified callback changed",mode)}
       n++;return n<7
      },nil,false,w)
      if n!=7||e!=errPackNeedsRewrite{t.Fatal("early verified stop changed",n,e)}
     }
     t.Logf("family=%s pair=%d variant=%d cpu=%d alloc=%d retained=%d checks=%d",name,rep,mode,c,b.TotalAlloc-a.TotalAlloc,retained,4*len(ps))
    }
   }
  })
 }
}
