package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "math/rand"
 "os"
 "testing"
)
func TestMA892ExactScratchPredictorBoundaries(t *testing.T) {
 widths:=[]int{31,15,16,17,24,32,47,48,63,64,127,128,191,255,256,257,511,512,1023,1024,1031,2047,2048,4095,4096,8192,16383,16384,32768,65521,65535,65536,1,2,3,0}
 rng:=rand.New(rand.NewSource(99212))
 var stash repSNPredictScratch
 for _,n:=range widths{for f:=range 4 {
  b:=make([]byte,n)
  for i:=range b{switch f{case 0:b[i]=0;case 1:b[i]=byte(i%251);case 2:b[i]=byte(rng.Intn(16));case 3:b[i]=byte(rng.Intn(256))}}
  w14,w15:=repSNEncodeCPP(b),repSNEncodeCPP15(b)
  if !bytes.Equal(w14,repSNencodeCPPOwned(b,14,&stash)) || !bytes.Equal(w15,repSNencodeCPPOwned(b,15,&stash)) {t.Fatalf("exact boundary changed n=%d family=%d",n,f)}
 }}
}
func TestMA892NativePredictorIDs(t *testing.T) {
 cases:=map[string]string{
  "wide_snappy":"f488f240154c04b3f746dc1f4b8e47af101f9921c0409c18fd7c814ff94a1119",
  "curl_curl-8_15_0_4096":"088bb7007b6d25a49851d1123183ee9f514a36089456dedfddb7fcee69143069",
  "jq_jq-1.7_16384":"4bc2bf5fb99d3a5906bdea71b32dcc01dedeb74cf6734920f5ef362fa7070f9a",
  "nginx_release-1.28.0_16384":"6a09feb4b1c01a373165f44262d62cb97b0873930510435e1894bce4cf6659f7",
 }
 for _,name:=range []string{"wide_snappy","curl_curl-8_15_0_4096","jq_jq-1.7_16384","nginx_release-1.28.0_16384"}{
  t.Run(name,func(t *testing.T){
   b,e:=os.ReadFile("../data/"+name+".sst");mustOK(t,e)
   l:=newAuthLab(t)
   l.s.rep.hardCodecs.Store(true)
   l.put("x",b)
   root,_,e:=l.s.repConstructAt(l.man("x"),nil,nil,0,true);mustOK(t,e)
   if fmt.Sprintf("%x",root.Rep)!=cases[name]{t.Fatalf("incumbent recipe identity changed: %x",root.Rep)}
   d:=sha256.Sum256(b)
   mustOK(t,l.s.authPublish(&authRecord{SHA:d,Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
   l.exact("predictor constructor exact")
   l.verifyOK("predictor constructor deep")
  })
 }
}
