package main

import (
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

func TestMA3416WindowFrames(t *testing.T){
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
 t.Logf("MA3416 exact: %d independently authenticated disk units, correct frame and tail after window reuse",len(got))
}
