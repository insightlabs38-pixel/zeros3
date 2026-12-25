package main
import("bytes";"crypto/sha256";"io";"os";"path/filepath";"runtime";"slices";"syscall";"testing";"time")
func cpu570() time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second+time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond}
func TestBacklogCLRDecode570(t *testing.T){
 files,e:=filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_570_ROOT"),"*.dll"));if e!=nil||len(files)<5{t.Fatal("genuine pinned CLR corpus required",e)}
 for _,p:=range files{t.Run(filepath.Base(p),func(t *testing.T){
 raw,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};r:=bytes.NewReader(raw);f,e:=repCLParse(r,int64(len(raw)),repCLLimits{});if e!=nil{t.Fatal(e)}
 count:=0;for k,tb:=range f.Tables{for _,cd:=range repCLschema[k]{if cd.K!=repCLKConst{count+=int(tb.Rows)}}}
 funcs:=[]func(*repCLFile,[]byte,[]repCLSlot)([]repCLSlot,error){repCLcompactTableSlots,repCLcompactTableSlots570}
 gold,e:=funcs[0](f,raw,make([]repCLSlot,0,count));if e!=nil{t.Fatal(e)}
 for rep:=0;rep<8;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;dst:=make([]repCLSlot,0,count);var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);cpu,start:=cpu570(),time.Now()
 got,e:=funcs[arm](f,raw,dst);wall:=time.Since(start);cpu=cpu570()-cpu;runtime.ReadMemStats(&m1)
 if e!=nil||!slices.Equal(gold,got){t.Fatal("exact table slots",e)}
 t.Logf("slot arm=%d rep=%d count=%d allocation=%d cpu=%s wall=%s",arm,rep,count,m1.TotalAlloc-m0.TotalAlloc,cpu,wall)
 }}
 var components [][]byte
 encoded,e:=repCLEncodeAt(f,r,repCLStreamConfig{Auto:12,TempDir:t.TempDir(),Cut:func(r io.ReaderAt,s []repIXSec)([]int,error){return repMCUnitCutAt(r,s,4096)},Emit:func(b []byte)error{components=append(components,bytes.Clone(b));return nil}})
 if e!=nil{t.Fatal(e)}
 for rep:=0;rep<6;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;clrDecode570TestMode=arm==1
 var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);cpu,start:=cpu570(),time.Now()
 got,e:=repCLDecodeFrom(encoded.Meta,len(components),func(i int)([]byte,error){return components[i],nil})
 wall:=time.Since(start);cpu=cpu570()-cpu;runtime.ReadMemStats(&m1)
 if e!=nil||!bytes.Equal(raw,got){t.Fatal("native full original identity",e)}
 t.Logf("decode arm=%d rep=%d groups=%d raw=%d sha=%x allocation=%d cpu=%s wall=%s",arm,rep,len(components),len(raw),sha256.Sum256(got),m1.TotalAlloc-m0.TotalAlloc,cpu,wall)
 }}
 clrDecode570TestMode=false
 })}
}
