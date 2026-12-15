package main

import (
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA3412ReadAuthenticatedUnits(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 defer ma3412UnitTrial.Store(0)
 d:=t.TempDir()
 s,e:=OpenStore(d);mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 n:=1536;if os.Getenv("MA3412_RACE")=="1"{n=256}
 for j:=0;j<n;j++{
    body:=[]byte(fmt.Sprintf("b-%06d",j))
    if j%128==0{body=genRandomBytes(int64(341200+j),310<<10)}
    _,e:=s.PutObject("b",fmt.Sprintf("key-%06d",j),body,"text/plain",nil);mustOK(t,e)
 }
 folder:=filepath.Join(d,segDirName)
 es,e:=os.ReadDir(folder);mustOK(t,e)
 var path string
 var sc segScan
 for _,it:=range es{
    if _,_,ok:=parseSegName(it.Name());!ok||it.IsDir(){continue}
    p:=filepath.Join(folder,it.Name())
    v,e:=scanSegmentFile(p);mustOK(t,e)
    if !v.sealed&&len(v.units)>len(sc.units){sc,path=v,p}
 }
 if path==""||len(sc.units)<n/2{t.Fatalf("need live segment candidate units: %d",len(sc.units))}
 key,e:=loadTxnKey(d);mustOK(t,e)
 tag:=txnStoreTag(s.formatSnapshot().StoreID)
 ma3412UnitTrial.Store(0)
 reference,e:=readTxnUnits(path,sc.entries,sc.units,key,tag);mustOK(t,e)
 if len(reference)!=len(sc.units){t.Fatalf("fixture real units %d vs %d",len(reference),len(sc.units))}
 for r:=0;r<5;r++{for visit:=0;visit<4;visit++{
    mode:=int32((r+visit)%4)
    ma3412UnitTrial.Store(mode)
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    start:=time.Now()
    out,e:=readTxnUnits(path,sc.entries,sc.units,key,tag)
    dt:=time.Since(start)
    runtime.ReadMemStats(&b)
    mustOK(t,e)
    if !reflect.DeepEqual(out,reference){t.Fatalf("exact returned frames changed for mode %d",mode)}
    t.Logf("MA3412 units=%d round=%d mode=%d ns=%d allocB=%d allocs=%d",len(out),r,mode,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
 }}
 t.Log("MA3412 exact: authenticated units and returned frame lifetimes across windows")
}

func TestMA3412SharedControls(t *testing.T){
 defer ma3412UnitTrial.Store(0)
 for mode:=int32(0);mode<4;mode++{
   t.Run(fmt.Sprint(mode),func(t *testing.T){
      ma3412UnitTrial.Store(mode)
      TestDF104SharedUnits(t)
   })
 }
 t.Log("MA3412 exact: original independent shared-open and contradiction controls")
}
