package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"testing";"time")
type countReader3668 struct{*bytes.Reader; calls,read int64}
func(r *countReader3668) ReadAt(p []byte,off int64)(int,error){n,e:=r.Reader.ReadAt(p,off);r.calls++;r.read+=int64(n);return n,e}
func TestParquetPageGeometry3668(t *testing.T){
for _,m:=range []string{"3639/out/producers.json","3640/out/medium.json","3640/out/holdouts.json","3665/out/mixed.json"}{
 b,e:=os.ReadFile("/tmp/zs-resume/studies/"+m);if e!=nil{t.Fatal(e)};var rows []struct{Name,Path,SHA string;Physical,Footer,Rowgroups,Cols int};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 for _,p:=range rows{t.Run(p.Name,func(t *testing.T){
 raw,e:=os.ReadFile(p.Path);if e!=nil{t.Fatal(e)};if fmt.Sprintf("%x",sha256.Sum256(raw))!=p.SHA{t.Fatal("source mismatch")}
 lim:=repStructuredParquetLimits();lim.Thrift.MaxValues=1<<24
 reader:=&countReader3668{Reader:bytes.NewReader(raw)}
 f,e:=repPQOpen(reader,int64(len(raw)),lim);if e!=nil{t.Fatal(e)};reader.calls=0;reader.read=0
 var pages,zstd,headers,payload,uncomp,largest,mapped int64;now:=time.Now()
 for ri:=range f.RowGroups{for ci:=range f.RowGroups[ri].Chunks{c:=&f.RowGroups[ri].Chunks[ci];var bytesInChunk int64
 e=f.Pages(reader,c,func(pg *repPQPage,hdr []byte)error{pages++;if c.Codec==repPQCodecZstd{zstd++};n:=int64(len(hdr));headers+=n;payload+=int64(pg.Comp);uncomp+=int64(pg.Uncomp);bytesInChunk+=n+int64(pg.Comp);if n>largest{largest=n};return nil});if e!=nil{t.Fatal(e)};if bytesInChunk!=c.End-c.Start{t.Fatal("native page partition not exact")};mapped+=bytesInChunk}}
 if payload+headers!=mapped||payload>int64(len(raw)){t.Fatal("native inspection byte accounting")}
 inspect:=int64(len(raw))-payload+uncomp
 t.Logf("footer=%d chunks=%d pages=%d headers=%d maxHeader=%d comp=%d uncomp=%d inspect=%d actual page-probe calls=%d bytes=%d zstdFrames=%d existing global page/header/zstd bound %v/%v/%v wall=%v",p.Footer,p.Cols*p.Rowgroups,pages,headers,largest,payload,uncomp,inspect,reader.calls,reader.read,zstd,pages<=int64(lim.MaxPages),headers<=16<<20,zstd<=1024,time.Since(now))
 })}
}}
