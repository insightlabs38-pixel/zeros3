package main
import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)

func TestBacklogJournal73(t *testing.T){
 for _,mode:=range []string{"growth","fixed","rotating","jump"}{t.Run(mode,func(t *testing.T){
  path:=filepath.Join(t.TempDir(),"visibility.log")
  id:=newUUIDv7();if e:=os.WriteFile(path,journalGroupFileHeader(id),0644);e!=nil{t.Fatal(e)}
  j,applyErr,e:=openJournalOpts(path,journalOpenOpts{grouped:true,storeID:id})
  if e!=nil||applyErr!=nil{t.Fatalf("group writer %v %v",e,applyErr)}
  want:=sha256.New();total:=0
  for g:=0;g<32;g++{
   n:=128*(g+1)
   switch mode{case "fixed":n=2048;case "rotating":n=128*(1+(g*11)%32);case "jump":n=128;if g==16||g==31{n=4096}}
   recs:=make([]journalFrameIn,0,n)
   for i:=range n{
    id:=newUUIDv7();k:=fmt.Sprintf("object/%05d/%05d/%s",g,i,strings.Repeat("part/",64))
    v:=journalPutPayload{Bucket:"bench",Key:k,ManifestUUID:id,ManifestSHA256:fmt.Sprintf("%x",sha256.Sum256([]byte(k))),Size:64<<10,ETag:"0123456789abcdef0123456789abcdef",ContentType:"application/octet-stream",VersionID:id}
    p,e:=json.Marshal(v);if e!=nil{t.Fatal(e)}
    recs=append(recs,journalFrameIn{recType:recordTypePutObjectRoot,payload:p})
    want.Write(binary.LittleEndian.AppendUint64(nil,uint64(total+1)));want.Write(p);total++
   }
   if _,e=j.appendFrames(recs);e!=nil{t.Fatal(e)}
  }
  if e=j.close();e!=nil{t.Fatal(e)}
  f,e:=os.Open(path);if e!=nil{t.Fatal(e)};defer f.Close()
  st,e:=f.Stat();if e!=nil{t.Fatal(e)}
  for trial:=0;trial<4;trial++{
   got:=sha256.New();seqScratch:=make([]byte,8);count:=0
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);at:=time.Now()
   sc,pos,app,e:=scanJournalGroups(f,0,st.Size(),0,false,func(r journalRecord)error{
    count++;binary.LittleEndian.PutUint64(seqScratch,r.seq);got.Write(seqScratch);got.Write(r.payload)
    return nil
   })
   elapsed:=time.Since(at);runtime.ReadMemStats(&b)
   if e!=nil||app!=nil||sc.Damage!=nil||sc.ValidEnd!=st.Size()||pos.sequence!=uint64(total)||count!=total||!bytes.Equal(got.Sum(nil),want.Sum(nil)){t.Fatalf("exact replay count=%d/%d valid=%d/%d err=%v apply=%v",count,total,sc.ValidEnd,st.Size(),e,app)}
   t.Logf("mode=%s trial=%d records=%d journal=%d alloc=%d elapsed=%s",mode,trial,total,st.Size(),b.TotalAlloc-a.TotalAlloc,elapsed)
  }
 })}
}
