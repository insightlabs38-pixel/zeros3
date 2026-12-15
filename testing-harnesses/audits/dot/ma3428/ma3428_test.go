package main

import (
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "slices"
 "testing"
)

func TestMA3428FirstRepeatedRow(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 old:=segTargetBytes;segTargetBytes=64<<20;defer func(){segTargetBytes=old}()
 for _,shape:=range []string{"tiny","alternating","tiny-first","wide-first"}{
  t.Run(shape,func(t *testing.T){
     d:=t.TempDir()
     s,e:=OpenStore(d);mustOK(t,e);defer s.Close()
     mustOK(t,s.CreateBucket("b"))
     n:=1024;if os.Getenv("MA3428_RACE")=="1"{n=192}
     for j:=0;j<n;j++{
       size:=128
       if shape=="alternating"&&j%16==0||
          shape=="tiny-first"&&j>=n*3/4||
          shape=="wide-first"&&j<n/4 {size=19<<10}
       data:=genRandomBytes(int64(342800+j),size)
       _,e:=s.PutObject("b",fmt.Sprintf("k/%06d",j),data,"text/plain",nil);mustOK(t,e)
     }
     folder:=filepath.Join(d,segDirName)
     infos,e:=os.ReadDir(folder);mustOK(t,e)
     var live segScan
     var p string
     for _,d:=range infos{
       if _,_,ok:=parseSegName(d.Name());!ok||d.IsDir(){continue}
       at:=filepath.Join(folder,d.Name())
       got,e:=scanSegmentFile(at);mustOK(t,e)
       if !got.sealed&&len(got.entries)>len(live.entries){live,p=got,at}
     }
     if len(live.entries)<n||p==""{t.Fatal("need sufficiently wide native segment")}
     // Duplicate early, with many valid records after it: both scanners
     // must cut at the exact same first repeated digest and trim units.
     b,e:=os.ReadFile(p);mustOK(t,e)
     rh:=packRecHdr(live.v2)
     first:=live.entries[0]
     at:=int64(live.entries[len(live.entries)/3].off)-rh
     orig:=b[int64(first.off)-rh:int64(first.off)+int64(first.stored)]
     fixture:=filepath.Join(t.TempDir(),filepath.Base(p))
     data:=slices.Concat(b[:at],orig,b[at:])
     mustOK(t,os.WriteFile(fixture,data,0600))
     got,e:=scanSegmentFile(fixture);mustOK(t,e)
     rows:=len(live.entries)/3
     if got.valid!=at||len(got.entries)!=rows||got.sealed||got.badHdr||got.v2!=live.v2{t.Fatalf("repeat did not cut exactly: got=%d want=%d rows=%d",got.valid,at,len(got.entries))}
     k:=0
     for k<len(live.units)&&int(live.units[k])<rows{k++}
     if !reflect.DeepEqual(live.entries[:rows],got.entries)||!slices.Equal(live.units[:k],got.units){t.Fatal("valid rows or original unit roster changed")}
  })
 }
 t.Log("MA3428 exact: four genuine segment shapes and first-repeat truncation controls")
}
