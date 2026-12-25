package main
import("bytes";"crypto/sha256";"encoding/binary";"os";"path/filepath";"runtime";"slices";"testing";"time")
func compareSelected1528(b []byte, threshold byte, candidate bool)([32]byte,bool,int){
 h:=sha256.New();n:=0
 fn:=func(k kinSketch,raw []byte){n++;h.Write(raw);var a [8]byte;for _,f:=range k.fps{binary.LittleEndian.PutUint64(a[:],f);h.Write(a[:])}}
 pred:=func(k kinSketch)bool{return k.sha[0]<=threshold}
 var ok bool
 if candidate&&n<=120000/2{ok=kinEachSelected(b,fn,nil,pred)}else if candidate{ok=kinEach(b,func(k kinSketch,raw []byte){if pred(k){fn(k,raw)}})}else{ok=kinEachStock1528(b,func(k kinSketch,raw []byte){if pred(k){fn(k,raw)}})}
 var sum [32]byte;copy(sum[:],h.Sum(nil));return sum,ok,n
}
func FuzzKinSelected1528(f *testing.F){
 k:=kinSketch{lvl:9,fps:[]uint64{1<<20|9,77<<30|11}}
 f.Add(kinFrame([]byte(kinMagic),k.append(nil)),byte(127));f.Add([]byte(kinMagic),byte(255));f.Add([]byte{1,2,3},byte(0))
 f.Fuzz(func(t *testing.T,b []byte,threshold byte){if len(b)>1<<20{return};for _,x:=range [][]byte{b,kinFrame([]byte(kinMagic),b)}{a,z,n:=compareSelected1528(x,threshold,false);c,d,m:=compareSelected1528(x,threshold,true);if a!=c||z!=d||n!=m{t.Fatal("exact selected prefix/status")}}})
}
func TestBacklogKinAdaptiveScan1529(t *testing.T){
 p:=rsDefaultParams();var ks []kinSketch
 for _,name:=range []string{"/tmp/zs-base195/zeros3.go","/usr/bin/git","/usr/bin/python3","/usr/bin/bash",filepath.Join(runtime.GOROOT(),"bin/go")}{
  b,e:=os.ReadFile(name);if e!=nil{t.Fatal(e)};for i:=0;i<8;i++{a,z:=i*len(b)/8,(i+1)*len(b)/8;if z-a<kinMin{continue};f,l:=p.features(b[a:z]);if len(f)>0{ks=append(ks,newKinSketch(sha256.Sum256(b[a:z]),f,l))}}
 }
 var payload []byte
 for i:=0;i<120000;i++{k:=ks[i%len(ks)];if i>=len(ks){var h [8]byte;binary.LittleEndian.PutUint64(h[:],uint64(i));k.sha=sha256.Sum256(h[:])};payload=k.append(payload)}
 b:=kinFrame([]byte(kinMagic),payload);payload=nil
 // Full ordered raw/fingerprint result equality outside measured local scan.
 for _,th:=range []byte{255,127,63,25,0}{a,z,n:=compareSelected1528(b,th,false);c,d,m:=compareSelected1528(b,th,true);if a!=c||z!=d||n!=m{t.Fatal("exact selected rows")}
  for rep:=0;rep<4;rep++{arms:=[]bool{false,true};if rep&1!=0{slices.Reverse(arms)}
   for _,candidate:=range arms{runtime.GC();var x,y runtime.MemStats;runtime.ReadMemStats(&x);start:=time.Now();var fold uint64;count:=0
    fn:=func(k kinSketch,_ []byte){count++;fold+=binary.LittleEndian.Uint64(k.sha[:]);for _,f:=range k.fps{fold+=f}}
    pred:=func(k kinSketch)bool{return k.sha[0]<=th}
    var ok bool;if candidate&&n<=120000/2{ok=kinEachSelected(b,fn,nil,pred)}else if candidate{ok=kinEach(b,func(k kinSketch,raw []byte){if pred(k){fn(k,raw)}})}else{ok=kinEachStock1528(b,func(k kinSketch,raw []byte){if pred(k){fn(k,raw)}})}
    dt:=time.Since(start);runtime.ReadMemStats(&y);if !ok||count!=n{t.Fatal("count/status")}
    t.Logf("kin1529 threshold=%d candidate=%t rep=%d selected=%d bytes=%d ns=%d alloc=%d checksum=%d",th,candidate,rep,count,len(b),dt.Nanoseconds(),y.TotalAlloc-x.TotalAlloc,fold)
   }
  }
 }
 // Explicit malformed valid-prefix tail
 x:=append(bytes.Clone(ks[0].append(nil)),1,2,3);z:=kinFrame([]byte(kinMagic),x)
 a,bok,n:=compareSelected1528(z,255,false);c,dok,m:=compareSelected1528(z,255,true);if a!=c||bok!=dok||n!=m{t.Fatal("malformed")}
}
