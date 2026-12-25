package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestBacklogKinCopy1525(t *testing.T){
 p:=rsDefaultParams()
 paths:=[]string{"/tmp/zs-base195/zeros3.go","/usr/bin/git","/usr/bin/python3","/usr/bin/bash",filepath.Join(runtime.GOROOT(),"bin/go")}
 var sketches []kinSketch;var fs [][]rsFeat;var lv []uint8
 for _,path:=range paths{
  b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
  for k:=0;k<8;k++{
   a:=k*len(b)/8;z:=(k+1)*len(b)/8;if z-a<kinMin{continue}
   f,l:=p.features(b[a:z]);if len(f)==0{continue}
   h:=sha256.Sum256(b[a:z]);sketches=append(sketches,newKinSketch(h,f,l));fs=append(fs,f);lv=append(lv,l)
  }
 }
 if len(sketches)<8{t.Fatal("insufficient real sketch controls")}
 for _,co:=range []struct{name,mode string;n int;cap int64}{{"real-noop","noop",len(sketches),64<<20},{"real-append","append",len(sketches),64<<20},{"scale-noop","noop",120000,64<<20},{"scale-append","append",120000,64<<20},{"cap-rewrite","append",3000,1014800},{"large-cap-rewrite","append",120000,40584200},{"truncated","corrupt",3000,64<<20},{"whole-prune","whole",3000,64<<20},{"many-frames-append","append",120000,64<<20},{"many-frames-rewrite","append",120000,1}}{
  t.Run(co.name,func(t *testing.T){
   old:=kinBytes;kinBytes=co.cap;defer func(){kinBytes=old}()
   var payload []byte;many:=co.name=="many-frames-append"||co.name=="many-frames-rewrite";var framed []byte;if many{framed=[]byte(kinMagic)}
   for i:=0;i<co.n;i++{
    k:=sketches[i%len(sketches)]
    if i>=len(sketches){var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k.sha=sha256.Sum256(id[:])}
    if many{framed=kinFrame(framed,k.append(nil))}else{payload=k.append(payload)}
   }
   frame:=kinFrame([]byte(kinMagic),payload);if many{frame=framed};if co.name=="many-frames-rewrite"{kinBytes=int64(len(frame)+100)}
   payload=nil
   if co.mode=="corrupt"{frame=append(frame,0xff,0xff,0xff,0x7f,0)}
   node:=&rgNode{sha:sketches[0].sha,live:true,size:kinMin*2}
   if co.mode=="append"||co.mode=="corrupt"{node.sha=sha256.Sum256([]byte("native arrival 1522"))}
   pol:=OptimizePolicy{scopes:[]optScope{{Bucket:"b",Prefix:"p/"}}}
   if co.mode=="whole"{pol.scopes=nil}
   dir:=t.TempDir();path:=filepath.Join(dir,kinFile)
   var want []byte
   for rep:=0;rep<3;rep++{
    arms:=[]string{"stock","candidate"};if rep&1!=0{slices.Reverse(arms)}
    for _,arm:=range arms{
     if e:=os.WriteFile(path,frame,0644);e!=nil{t.Fatal(e)}
     g:=&rgGraph{s:&Store{root:dir},pol:pol,nodes:[]*rgNode{node},rs:&rsIndex{feats:[][]rsFeat{fs[0]},lvl:[]uint8{lv[0]}},pc:&rgPlanCache{dir:dir}}
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
     if arm=="stock"{g.keepKinStock1525()}else{g.keepKin()}
     dt:=time.Since(start);runtime.ReadMemStats(&b)
     got,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
     if want==nil {want=got}else if !bytes.Equal(want,got){t.Fatal("exact final native cache bytes differ")}
     present:=false;if !kinEach(got,func(k kinSketch,_ []byte){if k.sha==node.sha{present=true}}) || !present {t.Fatal("invalid final native kin cache or new sketch missing")}
     if co.name=="cap-rewrite"||co.name=="large-cap-rewrite"||co.name=="many-frames-rewrite"{if len(got)>=len(frame)||int64(len(got))>kinBytes{t.Fatal("true cap rewrite not exercised",len(got),len(frame))}}
     t.Logf("kin1525 cohort=%s arm=%s rep=%d old=%d new=%d ns=%d alloc=%d sha=%x",co.name,arm,rep,len(frame),len(got),dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,sha256.Sum256(got))
    }
   }
  })
 }
}
