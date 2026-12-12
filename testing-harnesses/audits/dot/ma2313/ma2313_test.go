//go:build linux

package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "slices"
 "testing"
)
func TestMA2313PackIndexGolden(t *testing.T){
 g1CDCSpecific(t,"layout")
 objs:=df83Workload(t,"json",2298)
 for _,f:=range []struct{name string;n int;v1 bool;sum string}{
  {"small-v2",31,false,"71b64392ebf9bf2a4915a850a8e0c409b5c3ab4aee6b883df012c39dfbe1f5f4"},
  {"threshold-v2",1024,false,"3c17d1e467cccd3c1e842e292af3b756c190a915bd2b0dae6673b69d75cfeb71"},
  {"large-v2",16384,false,"5cb9af43309a6f253af5f11a43cda5c74141f22922c22102dbd15ce1729c94dc"},
  {"large-v1",16384,true,"ca482060141395a252b7e243ed627da36be0d8b313aa9959c8a3ee0750f42124"},
 }{
  t.Run(f.name,func(t *testing.T){
   if f.v1{t.Setenv("ZEROS3_PACK_FORMAT","1")}
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   if !f.v1{mustOK(t,s.ensureFeature(packHeaderV2Feature))}
   p,e:=s.newPackBuilder(tierHot,nil,f.n);mustOK(t,e)
   for _,o:=range objs[:f.n]{p.Add(sha256.Sum256(o.body),o.body)}
   path,want,e:=p.Finish();mustOK(t,e);defer os.Remove(path)
   b,e:=os.ReadFile(path);mustOK(t,e)
   if digest:=fmt.Sprintf("%x",sha256.Sum256(b));digest!=f.sum{t.Fatalf("want stock pack SHA %s, got %s",f.sum,digest)}
   _,got,e:=verifyPackFile(path);mustOK(t,e)
   if !slices.Equal(want,got){t.Fatal("exact encoded index differs")}
  })
 }
}
