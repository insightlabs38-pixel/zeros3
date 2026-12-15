package main
import (
 "fmt"
 "net/http/httptest"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"

)
func TestMA3424SignedTail(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 d:=t.TempDir()
 s,e:=OpenStore(d);mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 for i:=0;i<15;i++{
   _,e=s.PutObject("b",fmt.Sprintf("k%d",i),[]byte(fmt.Sprintf("body%d",i)),"text/plain",nil);mustOK(t,e)
 }
 for i:=0;i<40;i++{
   k:=fmt.Sprintf("mpu/%d",i)
   id,e:=s.CreateMultipartUpload("b",k,"text/plain",map[string]string{"label":strings.Repeat("a",1536)})
   mustOK(t,e);mustOK(t,s.AbortMultipartUpload("b",k,id))
 }
 u,e:=txnUnitsOf(d,s.formatSnapshot(),true,nil);mustOK(t,e)
 if len(u)!=15{t.Fatalf("units=%d",len(u))}
 v:=s.journal.end.Load()
 old:=max(int64(len(u[0].frames)),min(txnReadWindow,v-u[0].off))
 used:=txnCoveredReadSize(u,0,v)
 if used!=u[len(u)-1].end()-u[0].off||4*used>=old {t.Fatalf("wanted shorter covered tail: stock=%d trim=%d",old,used)}
 r,e:=OpenStoreShared(d);mustOK(t,e);defer r.Close()
 if r.txnPending!=0{t.Fatalf("unexpected pending %d",r.txnPending)}
 creds:=Credentials{AccessKeyID:"audit",SecretAccessKey:"audit-secret"}
 const region="us-east-1"
 ts:=httptest.NewServer(NewServer(r,creds,region));defer ts.Close()
 for i:=0;i<15;i++{
   if got:=getSyncObjectBytes(t,ts,creds,region,"b",fmt.Sprintf("k%d",i));string(got)!=fmt.Sprintf("body%d",i){t.Fatalf("wrong signed key %d",i)}
 }
 t.Logf("MA3424 exact: shared signed bytes, fully checked intervals, original tail %d trimmed %d",old,used)
}

func TestMA3424WindowFrames(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 for i:=0;i<384;i++{
   payload:=[]byte(fmt.Sprintf("small-%05d",i))
   if i%128==0{payload=genRandomBytes(int64(341600+i),330<<10)}
   _,e:=s.PutObject("b",fmt.Sprintf("k/%04d",i),payload,"text/plain",nil);mustOK(t,e)
 }
 folder:=filepath.Join(dir,segDirName)
 entries,e:=os.ReadDir(folder);mustOK(t,e)
 var snapshot segScan
 var path string
 for _,d:=range entries {
   if _,_,ok:=parseSegName(d.Name());!ok||d.IsDir(){continue}
   p:=filepath.Join(folder,d.Name())
   sc,e:=scanSegmentFile(p);mustOK(t,e)
   if !sc.sealed&&len(sc.units)>len(snapshot.units){snapshot,path=sc,p}
 }
 if len(snapshot.units)<192{t.Fatal("fixture needs real verified units")}
 key,e:=loadTxnKey(dir);mustOK(t,e)
 tag:=txnStoreTag(s.formatSnapshot().StoreID)
 want:=make([]txnUnit,0,len(snapshot.units))
 f,e:=os.Open(path);mustOK(t,e);defer f.Close()
 for _,id:=range snapshot.units{
    r:=snapshot.entries[id]
    byteview:=make([]byte,r.stored)
    _,e:=f.ReadAt(byteview,int64(r.off));mustOK(t,e)
    u,ok:=decodeTxnUnit(key,tag,byteview)
    if !ok{t.Fatal("reference unit did not authenticate")}
    want=append(want,u)
 }
 got,e:=readTxnUnits(path,snapshot.entries,snapshot.units,key,tag);mustOK(t,e)
 if !reflect.DeepEqual(got,want){t.Fatal("released frame or tail differs from independent reads")}
 for _,u:=range got{
    if cap(u.tail)!=len(u.tail)||cap(u.frames)!=len(u.frames){t.Fatal("arena slices may grow into a neighbor")}
 }
 t.Logf("MA3424 exact: %d independently authenticated disk units, correct frame and tail after window reuse",len(got))
}
