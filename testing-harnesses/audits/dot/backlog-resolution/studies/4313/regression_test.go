package main
import("context";"crypto/sha256";"encoding/json";"encoding/hex";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeJPEGLS4313(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{File,Raw,RawSHA,WireSHA string;Width,Height,Bits,RawBytes,WireBytes int}
 type reference struct{File string;Shape []int;EntropyBytes,Bits,Regular,Runs,Interruptions int}
 var src struct{Rows []row};var refs struct{Rows []reference}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4311/out/result.json");must(e);must(json.Unmarshal(b,&src));b,e=os.ReadFile("/tmp/zs-resume/studies/4312/out/result.json");must(e);must(json.Unmarshal(b,&refs))
 if len(src.Rows)!=42||len(refs.Rows)!=42{t.Fatal("inventory")}
 var sum JPEGLSExactStats;raw,wire:=0,0
 for i,r:=range src.Rows{
  q:=refs.Rows[i];if q.File!=r.File||q.Shape[0]!=r.Width||q.Shape[1]!=r.Height{t.Fatal("reference geometry")}
  z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4311_INPUT"),r.File));must(e);a,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4311_INPUT"),r.Raw));must(e)
  if fmt.Sprintf("%x",sha256.Sum256(z))!=r.WireSHA||fmt.Sprintf("%x",sha256.Sum256(a))!=r.RawSHA{t.Fatal("original identity")}
  want:=sha256.Sum256(a);p,e:=hex.DecodeString(r.RawSHA);must(e);if string(p)!=string(want[:]){t.Fatal("expected")}
  decoded,st,e:=DecodeExactJPEGLS(ctx,z,r.Width,r.Height,r.Bits/8,want,int64(r.RawBytes),int64(r.WireBytes));must(e)
  if string(decoded)!=string(a)||st!=(JPEGLSExactStats{q.Shape[2],q.EntropyBytes,q.Bits,q.Regular,q.Runs,q.Interruptions}){t.Fatal("raw/stats",r.File,st,q)}
  raw+=len(a);wire+=len(z);sum.RegularSamples+=st.RegularSamples;sum.Runs+=st.Runs;sum.Interruptions+=st.Interruptions;sum.EntropyBits+=st.EntropyBits
  if r.File=="MR_small.original.jls"{
   bad:=func(b []byte,w,h,word int,d [32]byte,mb,mw int64){got,s,e:=DecodeExactJPEGLS(ctx,b,w,h,word,d,mb,mw);if e==nil||got!=nil||s!=(JPEGLSExactStats{}){t.Fatal("invalid accepted")}}
   for _,n:=range []int{0,1,8,24,len(z)/2,len(z)-3,len(z)-2}{bad(z[:n],r.Width,r.Height,r.Bits/8,want,int64(len(a)),int64(len(z)))}
   bad(z,r.Width+1,r.Height,r.Bits/8,want,int64(len(a))+1024,int64(len(z)));bad(z,r.Width,r.Height,r.Bits/8,want,int64(len(a))-1,int64(len(z)));bad(z,r.Width,r.Height,r.Bits/8,want,int64(len(a)),int64(len(z))-1)
   d:=want;d[0]^=1;bad(z,r.Width,r.Height,r.Bits/8,d,int64(len(a)),int64(len(z)))
   z2:=append([]byte(nil),z...);z2[len(z2)-1]=0x41;bad(z2,r.Width,r.Height,r.Bits/8,want,int64(len(a)),int64(len(z2)))
   cancel,stop:=context.WithCancel(ctx);stop();if got,s,e:=DecodeExactJPEGLS(cancel,z,r.Width,r.Height,r.Bits/8,want,int64(len(a)),int64(len(z)));e==nil||got!=nil||s!=(JPEGLSExactStats{}){t.Fatal("cancel")}
  }
 }
 if raw!=25010375||wire!=3396844{t.Fatal("byte inventory",raw,wire)}
 t.Logf("actual producer files=%d raw=%d original wire=%d regular=%d runs=%d interruptions=%d entropyBits=%d",len(src.Rows),raw,wire,sum.RegularSamples,sum.Runs,sum.Interruptions,sum.EntropyBits)
}
