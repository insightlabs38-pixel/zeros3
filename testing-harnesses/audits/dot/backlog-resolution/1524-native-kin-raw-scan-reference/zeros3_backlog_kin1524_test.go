package main
import("bytes";"crypto/sha256";"encoding/binary";"os";"path/filepath";"runtime";"slices";"testing";"time")
func TestBacklogKinRaw1524(t *testing.T){
 p:=rsDefaultParams();var ks []kinSketch
 for _,name:=range []string{"/tmp/zs-base195/zeros3.go","/usr/bin/git","/usr/bin/python3","/usr/bin/bash",filepath.Join(runtime.GOROOT(),"bin/go")}{
  b,e:=os.ReadFile(name);if e!=nil{t.Fatal(e)}
  for i:=0;i<8;i++{a,z:=i*len(b)/8,(i+1)*len(b)/8;if z-a<kinMin{continue};f,l:=p.features(b[a:z]);if len(f)>0{ks=append(ks,newKinSketch(sha256.Sum256(b[a:z]),f,l))}}
 }
 var payload []byte
 for i:=0;i<120000;i++{k:=ks[i%len(ks)];if i>=len(ks){var h [8]byte;binary.LittleEndian.PutUint64(h[:],uint64(i));k.sha=sha256.Sum256(h[:])};payload=k.append(payload)}
 b:=kinFrame([]byte(kinMagic),payload)
 payload=nil
 // For the real header-presence workload check exact SHA/level/raw length.
 type summary struct { count int; fold uint64; ok bool }
 run:=func(raw,sel bool,x []byte)summary{
  var v summary
  fn:=func(k kinSketch,rawBytes []byte){
   v.count++;v.fold+=binary.LittleEndian.Uint64(k.sha[:])+uint64(k.lvl)+uint64(len(rawBytes))
   if sel&&k.sha[0]<26{
    if raw{for i:=0;i<int(rawBytes[33]);i++{r:=rawBytes[34+6*i:];v.fold+=uint64(binary.LittleEndian.Uint32(r))|uint64(binary.LittleEndian.Uint16(r[4:]))<<32}}else{for _,f:=range k.fps{v.fold+=f}}
   }
  }
  if raw{v.ok=kinEachRaw1524(x,fn)}else{v.ok=kinEach(x,fn)};return v
 }
 for _,sel:=range []bool{false,true}{
  want:=run(false,sel,b);if !want.ok||run(true,sel,b)!=want{t.Fatal("exact raw/select summary")}
  for rep:=0;rep<4;rep++{arms:=[]bool{false,true};if rep&1!=0{slices.Reverse(arms)}
   for _,raw:=range arms{runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();got:=run(raw,sel,b);dt:=time.Since(st);runtime.ReadMemStats(&z);if got!=want{t.Fatal("exact summary")};t.Logf("kin1524 selective=%t raw=%t rep=%d bytes=%d sketches=%d ns=%d alloc=%d checksum=%d",sel,raw,rep,len(b),got.count,dt.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,got.fold)}
  }
 }
 exact:=func(raw bool,x []byte)([32]byte,bool){
  h:=sha256.New();fn:=func(k kinSketch,row []byte){h.Write(row);if k.sha[0]<26{var f [8]byte;if raw{for i:=0;i<int(row[33]);i++{r:=row[34+6*i:];binary.LittleEndian.PutUint64(f[:],uint64(binary.LittleEndian.Uint32(r))|uint64(binary.LittleEndian.Uint16(r[4:]))<<32);h.Write(f[:])}}else{for _,v:=range k.fps{binary.LittleEndian.PutUint64(f[:],v);h.Write(f[:])}}}}
  var ok bool;if raw{ok=kinEachRaw1524(x,fn)}else{ok=kinEach(x,fn)};var sum [32]byte;copy(sum[:],h.Sum(nil));return sum,ok
 }
 if a,ok:=exact(false,b);!ok{t.Fatal("stock exact digest")}else if q,r:=exact(true,b);!r||q!=a{t.Fatal("raw ordered bytes digest")}
 // Malformed controls: valid frame CRC but shortened record count, corrupted
 // CRC, truncated framing, concatenated valid prefix before bad frame.
 f:=ks[0].append(nil);valid:=kinFrame([]byte(kinMagic),f);bad:=bytes.Clone(f);bad[33]=255;mal:=kinFrame([]byte(kinMagic),bad)
 flipped:=bytes.Clone(valid);flipped[16]^=1
 cases:=[][]byte{nil,[]byte("BAD!"),valid[:len(valid)-1],valid[:8],flipped,mal,append(bytes.Clone(valid),mal[4:]...),append(bytes.Clone(valid),1,2,3)}
 // Explicit CRC-valid malformed record with trailing incomplete header.
 x:=append(bytes.Clone(f),1,2,3);cases=append(cases,kinFrame([]byte(kinMagic),x))
 for i,b:=range cases{
  if run(false,true,b)!=run(true,true,b){t.Fatal("partial prefix/malformed mismatch",i)};a,ok:=exact(false,b);q,r:=exact(true,b);if a!=q||ok!=r{t.Fatal("ordered malformed prefix",i)}
 }
}
