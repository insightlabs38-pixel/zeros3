package main

import (
 "bytes"
 "os"
 "testing"
)
func TestMA1132PricedRootIncarnation(t *testing.T){
 useLooseLayout(t,"use the production manifest-backed root-file reader")
 l:=newAuthLab(t)
 l.s.setRepMode(repModePrefer)
 defer l.close()
 x:=ma1127PublishRoots(t,l.s,5,128)
 read:=gf2SignedReader(t,l)
 cache:=l.s.repCache()
 cache.mu.Lock();old:=cache.max;cache.max=37200;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=old;cache.mu.Unlock()}()
 fallback:=l.s.rep.fallbacks.Load()
 iRead:=func(i,off int){
  if b:=read(x[i].key,off,4096);!bytes.Equal(b,x[i].source[off:off+4096]){t.Fatal("signed bytes changed",i,off)}
 }
 iRead(0,13)
 iRead(1,17)
 before,e:=os.Stat(l.s.repRootPath(x[0].uuid));mustOK(t,e)
 root,e:=l.s.loadRepRoot(x[0].uuid);mustOK(t,e)
 mustOK(t,l.s.publishRepRoot(root))
 after,e:=os.Stat(l.s.repRootPath(x[0].uuid));mustOK(t,e)
 if repFileSig(before)==repFileSig(after){t.Fatal("replacement did not change real file signature")}
 iRead(0,19)
 for i:=2;i<len(x);i++{iRead(i,23+i*131)}
 cache.mu.Lock()
 newer,newerOK:=cache.roots[x[0].uuid]
 _,olderOK:=cache.roots[x[1].uuid]
 total,count:=cache.cost,len(cache.roots)
 cache.mu.Unlock()
 if count!=4||total>37200||l.s.rep.fallbacks.Load()!=fallback{t.Fatal("setup did not yield the intended real root trace",count,total)}
 if newerOK&&newer.sig!=repFileSig(after){t.Fatal("cache left wrong root signature")}
 if !newerOK||olderOK{t.Fatal("wrong live signature evicted",newerOK,olderOK)}
 if newer.cost!=8804||total!=37008{t.Fatal("combined charge did not stay scoped",newer.cost,total)}
 t.Logf("signed=8 replacement_retained=%v oldest_live_retained=%v roots=%d total=%d fallbacks=0",newerOK,olderOK,count,total)
 iRead(0,203)
 iRead(1,207)
 l.verifyOK("actual root file replacement")
}
