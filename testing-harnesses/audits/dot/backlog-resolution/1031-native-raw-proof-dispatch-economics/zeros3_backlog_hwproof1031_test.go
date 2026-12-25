package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestBacklogHWProof1031(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1031_ROOT")
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 files:=[]string{"wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt","elf116-corpus/rg-14.1.1.elf","dex111-corpus/kiss-228.dex"}
 for _,w:=range []int{1024,8192,65536,262144}{
  var records [][]byte;ids:=map[[32]byte]bool{};logBytes:=0
  for _,f:=range files{
   b,e:=os.ReadFile(filepath.Join(root,f));if e!=nil{t.Fatal(e)}
   limit:=min(len(b),3<<20)
   for off:=0;off+w<=limit;off+=w{p:=b[off:off+w];id:=sha256.Sum256(p);if ids[id]{continue};ids[id]=true;records=append(records,p);logBytes+=len(p)}
  }
  b,e:=s.newPackBuilderAs(tierWarm,nil,len(records),s.packRooted());if e!=nil{t.Fatal(e)}
  for _,record:=range records{id:=sha256.Sum256(record);b.Add(id,record)}
  path,entries,e:=b.Finish();if e!=nil{t.Fatal(e)}
  // Independent full native content verification of the actual staged file.
  seen:=map[[32]byte]bool{};_,_,e=verifyPackFileWhile(path,func(ent packEntry,body,raw []byte)bool{if sha256.Sum256(body)!=ent.sha||!ids[ent.sha]||!bytes.Equal(body,raw){t.Error("native raw record exact");return false};seen[ent.sha]=true;return true})
  if e!=nil||len(seen)!=len(records){t.Fatal("native full proof",e,len(seen),len(records))}
  for trial:=0;trial<5;trial++{
   for phase:=0;phase<2;phase++{
    arm:=(trial+phase)%2;mode:=packVerifyRaw;var tags []stagedTag;var construct time.Duration
    if arm==1{mode=packVerifyTags;st:=time.Now();tags=make([]stagedTag,len(records));for i,p:=range records{tags[i]=stagedTagOf(p)};construct=time.Since(st)}
    st:=time.Now();info,e:=verifyPackStaged(path,entries,b.sum,mode,tags);readback:=time.Since(st);if e!=nil{t.Fatal(e)}
    t.Logf("hwproof1031 dispatch=%q width=%d trial=%d arm=%d records=%d logical=%d physical=%d tag_construct_ns=%d verify_ns=%d total_ns=%d identity=%x",os.Getenv("GODEBUG"),w,trial,arm,len(records),logBytes,info.size,construct.Nanoseconds(),readback.Nanoseconds(),construct.Nanoseconds()+readback.Nanoseconds(),b.sum)
   }
  }
  if e=os.Remove(path);e!=nil{t.Fatal(fmt.Errorf("remove local stage: %w",e))}
 }
}
