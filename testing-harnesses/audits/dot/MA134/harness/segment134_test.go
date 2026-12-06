package main

import(
 "bytes"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestMA134Namespace(t *testing.T){
 dir:=t.TempDir(); stats:=&remoteStats{}
 a:=remoteDiskName("fixture","a","immutable"); b:=remoteDiskName("fixture","b","immutable")
 page:=int(remotePageBytes)
 old,tail:=bytes.Repeat([]byte{41},page),bytes.Repeat([]byte{74},page-9)
 c:=openRemoteDiskCache(dir,64<<20,stats)
 c.put(a,0,old);c.close()
 c=openRemoteDiskCache(dir,64<<20,stats);c.regionPages=4
 if _,ok:=c.get(a,0,page);ok{t.Fatal("legacy namespace was reused")}
 for _,x:=range []struct{key string; slot int64; data []byte}{{a,0,old},{a,37,tail},{b,37,tail}}{c.put(x.key,x.slot,x.data)}
 if got,ok:=c.get(a,37,len(tail));!ok||!bytes.Equal(got,tail){t.Fatal("segmented tail")}
 c.close()
 c=openRemoteDiskCache(dir,64<<20,stats); c.regionPages=4
 if got,ok:=c.get(a,37,len(tail));!ok||!bytes.Equal(got,tail){t.Fatal("restart tail")}
 c.drop(a,0)
 if _,ok:=c.get(a,0,len(old));ok{t.Fatal("drop left a whole slot readable")}
 if _,ok:=c.get(a,37,len(tail));!ok{t.Fatal("drop removed another region")}
 c.forget(a)
 if _,ok:=c.get(b,37,len(tail));!ok{t.Fatal("forget removed other object")}
 entries,err:=os.ReadDir(dir);if err!=nil{t.Fatal(err)}
 for _,e:=range entries{
  if strings.HasPrefix(e.Name(),strings.TrimSuffix(a,".rpc")){t.Fatal("forgotten file still exists",e.Name())}
  st,e1:=os.Stat(filepath.Join(dir,e.Name()));if e1!=nil{t.Fatal(e1)}
  if st.Size()>4*c.slot(){t.Fatal("nonlocal write offset",st.Size())}
 }
 c.close()
}
func TestMA134SingleObjectReclaim(t *testing.T){
 const w=8
 c:=openRemoteDiskCache(t.TempDir(),36*(remotePageBytes+8),&remoteStats{})
 defer c.close()
 c.regionPages=w
 a:=remoteDiskName("fixture","a","immutable")
 one,two:=bytes.Repeat([]byte{41},int(remotePageBytes)),bytes.Repeat([]byte{74},int(remotePageBytes))
 for i:=range 6*w{d:=one;if i>=5*w{d=two};c.put(a,int64(i),d)}
 if c.stats.DiskEvictions.Load()==0{t.Fatal("no group reclaimed")}
 if got,ok:=c.get(a,6*w-1,len(two));!ok||!bytes.Equal(got,two){t.Fatal("same object stopped admitting new regions")}
 if c.bytes()>36*c.slot(){t.Fatal("local disk budget exceeded",c.bytes())}
}
