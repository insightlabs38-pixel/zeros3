package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeJPEG2000Packets4436(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type packet struct{Seq int;Offset,Length,HeaderOffset,HeaderBytes,BodyOffset,BodyBytes int64;SHA,HeaderSHA,BodySHA string}
 var panel struct{Rows []struct{File,SourceSHA string;Study int;Tiles []struct{Tile,Part int;BodySHA string;Packets []packet}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4435/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 lim:=JPEG2000PhysicalLimits{SourceBytes:32<<20,HeaderBytes:4<<20,TilePartBytes:32<<20,ReadBytes:1<<20,VerifyBytes:32<<20,Tiles:65535,TileParts:20000,Markers:200000,Boxes:10000,Components:1000}
 n:=0;var packetBytes,selected int64
 for _,r:=range panel.Rows{env:="ZS4426_INPUT";if r.Study==4428{env="ZS4428_INPUT"};raw,e:=os.ReadFile(filepath.Join(os.Getenv(env),r.File));must(e);if sha256.Sum256(raw)!=id(r.SourceSHA){t.Fatal("source")};v,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(raw),int64(len(raw)),id(r.SourceSHA),lim);must(e)
  _,_,d:=v.Directory();if len(d.Parts)!=len(r.Tiles){t.Fatal("part count")}
  for i,q:=range r.Tiles{part:=d.Parts[i];if part.Tile!=q.Tile||part.Part!=q.Part||part.BodySHA!=id(q.BodySHA){t.Fatal("part identity")}
   pd,e:=v.PacketDirectory(ctx,i,len(q.Packets),part.BodyBytes);must(e);ps:=pd.Packets();if len(ps)!=len(q.Packets){t.Fatal("packet count")}
   for j,a:=range ps{w:=q.Packets[j];if a.Seq!=w.Seq||a.Offset!=w.Offset||a.Length!=w.Length||a.HeaderOffset!=w.HeaderOffset||a.HeaderBytes!=w.HeaderBytes||a.BodyOffset!=w.BodyOffset||a.BodyBytes!=w.BodyBytes||a.SHA!=id(w.SHA)||a.HeaderSHA!=id(w.HeaderSHA)||a.BodySHA!=id(w.BodySHA){t.Fatal("packet identity",r.File,i,j)}
    for _,body:=range []bool{false,true}{off,size:=a.Offset,a.Length;if body{off,size=a.BodyOffset,a.BodyBytes};lo:=size/2;k:=min(int64(13),size-lo);z,e:=pd.Read(ctx,j,body,lo,k);must(e);if !bytes.Equal(z,raw[off+lo:off+lo+k]){t.Fatal("selected packet")};selected+=k}
    n++;packetBytes+=a.Length
   }
   if len(ps)>0{ps[0].Offset=-1;if pd.Packets()[0].Offset<0{t.Fatal("mutable directory")};if a,e:=v.PacketDirectory(ctx,i,len(ps)-1,part.BodyBytes);e==nil||a!=nil{t.Fatal("packet budget")}}
  }
  must(v.Close())
 }
 if n!=1392||packetBytes!=458568||len(panel.Rows)!=10{t.Fatal("inventory",n,packetBytes)}
 b,e=os.ReadFile(filepath.Join(os.Getenv("ZS4425_INPUT"),"0-0.j2k"));must(e);v,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(b),int64(len(b)),sha256.Sum256(b),lim);must(e);if a,e:=v.PacketDirectory(ctx,0,100,1<<20);e==nil||a!=nil{t.Fatal("undeclared markers")}
 t.Logf("actual declared physical packets=%d packet bytes=%d selected verified bytes=%d",n,packetBytes,selected)
}
