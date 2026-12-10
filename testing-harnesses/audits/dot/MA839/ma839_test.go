package main
import("bytes";"crypto/sha256";"os";"strings";"runtime";"syscall";"testing";"time")
func ma839CPU()int64{var u syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&u);e!=nil{panic(e)};return (u.Utime.Sec+u.Stime.Sec)*1000000+u.Utime.Usec+u.Stime.Usec}
func TestMA839NativeGitBuild(t *testing.T){
 name:=os.Getenv("MA839_FIXTURE");if name==""{t.Skip("native build benchmark invocation only")}
 b,e:=os.ReadFile("testing-harnesses/z3/gitz3/testdata/"+name+".pack");mustOK(t,e)
 l:=newAuthLab(t);l.put("scope.pack",b);man:=l.man("scope.pack")
 runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a);w,c:=time.Now(),ma839CPU()
 root,_,e:=l.s.repConstructAt(man,nil,nil,0,true)
 wall,cpu:=time.Since(w),ma839CPU()-c
 runtime.ReadMemStats(&z);mustOK(t,e)
 src:=l.s.newRepSource(root.Descs,nil)
 call,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
 if call.Rep.Kind!=repKindGit{t.Fatal("native Git recognition not exercised")}
 src.close()
 dig:=sha256.Sum256(b)
 mustOK(t,l.s.authPublish(&authRecord{SHA:dig,Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
 got:=l.read("scope.pack",byteRange{0,int64(len(b))-1})
 if !bytes.Equal(got,b){t.Fatal("native constructed representation changed bytes")}
 t.Logf("MA839 fixture=%s rep=%x descs=%d cpu=%d wall=%d B=%d N=%d",name,root.Rep,len(root.Descs),cpu,wall.Microseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
}

func TestMA839TinyResolve(t *testing.T) {
 name:=os.Getenv("MA839_FIXTURE")
 if !strings.HasPrefix(name,"sha") { t.Skip("scope: pinned tiny Git packs") }
 b,e:=os.ReadFile("testing-harnesses/z3/gitz3/testdata/"+name+".pack");mustOK(t,e)
 algo:=repGTSHA1
 if strings.HasPrefix(name,"sha256-"){algo=repGTSHA256}
 p,e:=repGTParsePackAt(bytes.NewReader(b),int64(len(b)),algo,repGTDefaultLimits());mustOK(t,e)
 resolve:=func()(*repGTPack,repGTResolveStats) {
  v:=*p
  v.Entries=append([]repGTEntry(nil),p.Entries...)
  st,e:=v.Resolve();mustOK(t,e)
  return &v,st
 }
 want,st:=resolve()
 for range 16 {resolve()}
 var a,z runtime.MemStats
 runtime.ReadMemStats(&a)
 w,c:=time.Now(),ma839CPU()
 var got *repGTPack
 for range 384 {
  var v repGTResolveStats
  got,v=resolve()
  if v!=st {t.Fatal("tiny statistics changed")}
 }
 wall,cpu:=time.Since(w),ma839CPU()-c
 runtime.ReadMemStats(&z)
 id:=sha256.New()
 for i,en:=range got.Entries{
  if !bytes.Equal(en.ID,want.Entries[i].ID){t.Fatal("tiny exact ID changed")}
  id.Write(en.ID)
 }
 t.Logf("MA839 TINY fixture=%s ids=%x cpu=%d wall=%d B=%d N=%d",name,id.Sum(nil),cpu,wall.Microseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
}
