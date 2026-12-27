package main
import("bytes";"crypto/sha256";"encoding/binary";"fmt";"io";"math/rand";"os";"slices";"testing";"time")
type exeMeter2387 struct{io.ReaderAt;bytes,calls int64}
func(m *exeMeter2387) ReadAt(p []byte,off int64)(int,error){n,e:=m.ReaderAt.ReadAt(p,off);m.bytes+=int64(n);m.calls++;return n,e}
func TestBacklogExeRestartSpacing2387(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 root:="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/"
 files:=[]struct{name,path,sum string}{{"gofmt","bin/gofmt","fe5c6dadec9921086c88f00a9b27dfd130b45c4bd331d7aed45ac20f41b77b8b"},{"link","pkg/tool/linux_amd64/link","8a4b726d6e4a303289febe748c9296d02fae59bf9c4b06d0cc30d61edcf9788c"},{"go","bin/go","1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8"}}
 for _,f:=range files{t.Run(f.name,func(t *testing.T){
  raw,e:=os.ReadFile(root+f.path);must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!=f.sum{t.Fatal("producer")}
  s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
  man:=manifestV1{ManifestUUID:"ma69-2387",TotalLength:int64(len(raw)),ObjectSHA256:f.sum};rr,c,e:=s.repConstructCanon(man,bytes.NewReader(raw),0,nil,true);must(e);defer c.close()
  body:=&exeMeter2387{ReaderAt:c.File};env:=&repEnv{Src:s.newRepSource(rr.Descs,nil),Limits:repProdLimits,Cache:newRepReadCache(64<<20),Body:func(h [32]byte,n int64)(io.ReaderAt,error){if h!=c.SHA||n!=c.Size{return nil,errRepMissing};return body,nil}}
  call,e:=env.open(rr.Rep);must(e);tab,_,e:=exeLoad(call);must(e)
  found:=0;for ri,r:=range tab.regions{if !r.code||r.size<8*exeBlock{continue};found++
   // Independently observe native inverse scanner's exact changed instructions in canonical body.
   body.bytes,body.calls=0,0;start:=time.Now();b:=make([]byte,r.size);must(repReadFullAt(body,b,r.off));var spans [][2]int64
   for i:=int64(0);i<r.size;{slot,bias,ok:=exeCandidate(b,0,i,r.size);if !ok||slot+4>r.size{i++;continue};v:=binary.LittleEndian.Uint32(b[slot:]);if tab.except[r.off+slot]{i++;continue};va,ok:=tab.units[v];if !ok&&exeRIPByte(b[i]){va,ok=tab.secTarget(v)};if !ok{i++;continue};binary.LittleEndian.PutUint32(b[slot:],uint32(int32(int64(va)-int64(r.va+uint64(slot)+4+uint64(bias)))));spans=append(spans,[2]int64{i,slot+4});i=slot+4}
   if !bytes.Equal(b,raw[r.off:r.off+r.size]){t.Fatal("full inverse code proof")}
   stock:=exeRestarts(spans,r.size);if !slices.Equal(stock,tab.restart[ri]){t.Fatal("stock64KiB exact span/restart identity")}
   deriveBytes,deriveWall:=body.bytes,time.Since(start)
   rng:=rand.New(rand.NewSource(2387));random:=make([]int64,256);local:=make([]int64,256);for i:=range random{random[i]=rng.Int63n(r.size-4096);local[i]=min(r.size-4096,2*exeBlock+int64(i%32)*1024+int64((i/32)%2)*128)}
   for _,spacing:=range []int64{4096,16384,32768,65536}{
    // Existing restart witness rule, parameterized only for reference geometry.
    var points []int64;var encoded []byte;encoded=binary.AppendUvarint(encoded,uint64(spacing));encoded=binary.AppendUvarint(encoded,uint64((r.size+spacing-1)/spacing));j:=0
    for blk:=int64(0);blk<r.size;blk+=spacing{p:=blk;for{for j<len(spans)&&spans[j][1]+exeLookBack<=p{j++};if j<len(spans)&&spans[j][0]<p{p=spans[j][1]+exeLookBack;continue};break};if p-blk>65535{t.Fatal("restart offset exceeds current proof")};points=append(points,min(p,r.size));encoded=binary.AppendUvarint(encoded,uint64(p-blk))}
    if spacing==exeBlock{for i,p:=range points{if p!=min(int64(i)*exeBlock+int64(stock[i]),r.size){t.Fatal("stock point")}}}
    d:=streamDecoder{b:encoded};if int64(d.uvarint())!=spacing||int(d.uvarint())!=len(points){t.Fatal("directory")};for i,p:=range points{if min(int64(i)*spacing+int64(d.uvarint()),r.size)!=p{t.Fatal("directory roundtrip")}};if d.bad||len(d.b)!=0{t.Fatal("directory tail")}
    for _,lane:=range []struct{name string;qs []int64}{{"random",random},{"clustered",local}}{
     body.bytes,body.calls=0,0;start:=time.Now()
     for _,lo:=range lane.qs{hi:=lo+4096;k:=min(int(lo/spacing),len(points)-1);for k>0&&points[k]>lo{k--};p:=points[k];if p>lo{t.Fatal("restart before request")};q:=r.size;for j:=k+1;j<len(points);j++{if points[j]>=hi{q=points[j];break}};base:=max(0,p-exeLookBack);limit:=min(q,hi+8);buf:=make([]byte,limit-base);must(repReadFullAt(body,buf,r.off+base));must(tab.exeRestore(ri,buf,base,p,hi));if !bytes.Equal(buf[lo-base:hi-base],raw[r.off+lo:r.off+hi]){t.Fatal("exact restart range",spacing,lo)}}
     t.Logf("fixture=%s region_bytes=%d span_count=%d spacing=%d serialized_directory=%d derive_bytes=%d derive_wall=%s lane=%s calls=%d body_bytes=%d wall=%s",f.name,r.size,len(spans),spacing,len(encoded),deriveBytes,deriveWall,lane.name,body.calls,body.bytes,time.Since(start))
    }
   }
  }
  if found==0{t.Fatal("no authentic code regions")};n,sum,e:=env.reconstruct(rr.Rep,io.Discard);must(e);if n!=int64(len(raw))||sum!=sha256.Sum256(raw){t.Fatal("native whole")}
 })}
}
