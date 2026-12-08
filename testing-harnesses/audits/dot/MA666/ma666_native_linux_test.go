package main

import (
 "bytes"
 "os"
 "path/filepath"
 "testing"
)

func TestMA666TailChargeInNativeStock(t *testing.T) {
 var r remoteStore
 r.disk=openRemoteDiskCache(t.TempDir(),2<<20,&r.stats)
 if r.disk==nil {t.Fatal("disk cache unavailable")}
 defer r.disk.close()
 const key="owned-object"
 const name="owned.rpc"
 r.names.Store(key,name)
 full:=genRandomBytes(666,int(remotePageBytes))
 tail:=genRandomBytes(667,91)
 r.disk.put(name,0,full)
 r.disk.put(name,2,tail)
 path:=filepath.Join(r.disk.dir,name)
 before,paid:=allocatedBytes(path),r.disk.bytes()
 MA666_INVALIDATE
 after,charge:=allocatedBytes(path),r.disk.bytes()
 got,tailHit:=r.disk.get(name,2,len(tail))
 t.Logf("MA666 before=%d after=%d paid=%d charge=%d tail_hit=%t",before,after,paid,charge,tailHit)
 if fullGot,ok:=r.disk.get(name,0,len(full));!ok||!bytes.Equal(fullGot,full){t.Fatal("neighbor was modified")}
 if _,ok:=r.disk.get(name,1,len(full));ok{t.Fatal("sparse hole read as present")}
 if os.Getenv("MA666_NATIVE_REFERENCE")=="1" {
    if !tailHit||!bytes.Equal(got,tail)||after<=before||charge>=paid {t.Fatal("expected pinned native behavior not reproduced")}
    return
 }
 if tailHit||after!=before||charge!=paid {t.Fatal("tail invalidation failed or manufactured byte quota")}
 r.disk.put(name,2,tail)
 if got,ok:=r.disk.get(name,2,len(tail));!ok||!bytes.Equal(got,tail)||r.disk.bytes()!=paid {t.Fatal("tail refill failed or double-charged")}
}
