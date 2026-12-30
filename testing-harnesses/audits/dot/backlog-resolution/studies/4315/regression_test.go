package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeJPEGLSEncode4315(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type srcRow struct{File,Raw,RawSHA,WireSHA string;Width,Height,Bits,RawBytes,WireBytes int}
 type refRow struct{File,SourceSHA,RawSHA,GeneratedSHA string;Exact bool;Shape []int;Preset []int;OriginalEntropyBytes,GeneratedEntropyBytes,Bits,PrefixBytes,SuffixBytes int;Stats []int}
 var src struct{Rows []srcRow};var refs struct{Rows []refRow}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4311/out/result.json");must(e);must(json.Unmarshal(b,&src));b,e=os.ReadFile("/tmp/zs-resume/studies/4314/out/result.json");must(e);must(json.Unmarshal(b,&refs))
 if len(src.Rows)!=42||len(refs.Rows)!=42{t.Fatal("inventory")}
 raw,wire,entropy,envelope:=0,0,0,0
 for i,s:=range src.Rows{
  q:=refs.Rows[i];if s.File!=q.File||!q.Exact||q.SourceSHA!=q.GeneratedSHA||s.WireSHA!=q.SourceSHA||s.RawSHA!=q.RawSHA{t.Fatal("reference identity")}
  z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4311_INPUT"),s.File));must(e);a,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4311_INPUT"),s.Raw));must(e)
  rawSHA,wireSHA:=sha256.Sum256(a),sha256.Sum256(z)
  if fmt.Sprintf("%x",rawSHA)!=s.RawSHA||fmt.Sprintf("%x",wireSHA)!=s.WireSHA{t.Fatal("source")}
  p:=JPEGLSExactRecipe{Width:s.Width,Height:s.Height,WordBytes:s.Bits/8,Precision:q.Shape[2],Prefix:append([]byte(nil),z[:q.PrefixBytes]...),Suffix:append([]byte(nil),z[len(z)-q.SuffixBytes:]...)}
  if len(q.Preset)!=0{if len(q.Preset)!=5{t.Fatal("preset")};copy(p.Preset[:],q.Preset)}
  got,st,e:=EncodeExactJPEGLS(ctx,a,p,rawSHA,wireSHA,int64(len(a)),int64(len(z)));must(e)
  if string(got)!=string(z)||st!=(JPEGLSExactStats{q.Shape[2],q.OriginalEntropyBytes,q.Bits,q.Stats[0],q.Stats[1],q.Stats[2]}){t.Fatal(s.File,st,q)}
  raw+=len(a);wire+=len(got);entropy+=st.EntropyBytes;envelope+=len(p.Prefix)+len(p.Suffix)
  if s.File=="MR_small.original.jls"{
   bad:=func(c context.Context,r JPEGLSExactRecipe,rh,wh [32]byte,maxRaw,maxWire int64){z,st,e:=EncodeExactJPEGLS(c,a,r,rh,wh,maxRaw,maxWire);if e==nil||z!=nil||st!=(JPEGLSExactStats{}){t.Fatal("accepted invalid recipe")}}
   wrong:=wireSHA;wrong[0]^=1;bad(ctx,p,rawSHA,wrong,int64(len(a)),int64(len(z)))
   wrong=rawSHA;wrong[0]^=1;bad(ctx,p,wrong,wireSHA,int64(len(a)),int64(len(z)))
   bad(ctx,p,rawSHA,wireSHA,int64(len(a))-1,int64(len(z)));bad(ctx,p,rawSHA,wireSHA,int64(len(a)),int64(len(z))-1)
   q:=p;q.Prefix=append([]byte(nil),p.Prefix...);q.Prefix[0]^=1
   // With attacker-supplied matching wire hash, the independent envelope
   // validation must still reject a syntactically invalid marker.
   mutated:=append([]byte(nil),z...);mutated[0]^=1;bad(ctx,q,rawSHA,sha256.Sum256(mutated),int64(len(a)),int64(len(z)))
   q=p;q.Preset=[5]int{1,1,1,1,64};bad(ctx,q,rawSHA,wireSHA,int64(len(a)),int64(len(z)))
   c,stop:=context.WithCancel(ctx);stop();bad(c,p,rawSHA,wireSHA,int64(len(a)),int64(len(z)))
  }
 }
 if raw!=25010375||wire!=3396844||entropy!=3395635||envelope!=1209{t.Fatal(raw,wire,entropy,envelope)}
 t.Logf("42 complete original codestreams reproduced exactly from %d raw bytes plus %d retained envelope bytes; %d scan bytes regenerated",raw,envelope,entropy)
}
