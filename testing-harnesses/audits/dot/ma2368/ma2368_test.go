//go:build linux

package main

import (
 "fmt"
 "maps"
 "testing"
)

func TestMA2368MetadataThreshold(t *testing.T){
 g1CDCSpecific(t,"layout")
 dir:=t.TempDir()
 const n=8192
 df18Fixture(t,dir,df18Spec{Records:n,PackRecords:512,DupPermille:60,Seed:2368})
 df21Resident(t,0)
 for _,persist:=range []bool{false,true}{
  if persist{locResidentRecords=512}
  t.Run(fmt.Sprintf("runs-%t",persist),func(t *testing.T){
   s:=df21Open(t,dir);defer s.Close()
   st:=s.packSnap();stats:=s.LocatorStats()
   if (stats.Runs>0)!=persist{t.Fatalf("unexpected locator mode: %+v",stats)}
   live:=&liveSet{chunks:newDigestTable(n)}
   for i:=range n{live.chunks.put(df18Digest(i),8)}
   d:=remoteDirectManifestLimit
   for _,nMan:=range []int{0,1,d-1,d,d+1,n/2}{
    live.manifests=newDigestTable(nMan)
    for i:=range nMan{live.manifests.put(df18Digest((1733*i+3003)&(n-1)),0)}
    want:=map[string]bool{}
    for _,u:=range packUsagesForState(st,live){if u.LiveManifestRecords>0{want[u.ID]=true}}
    got:=offloadMetadataPacks(st,live)
    if !maps.Equal(got,want){t.Fatal("metadata decisions changed across threshold",nMan)}
   }
  })
 }
}
