package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"io";"net/http/httptest";"os";"path/filepath";"reflect";"slices";"testing")
type projectionRef2382 struct{First []byte;MetaAt,MetaN,ValueAt,ValueN int64;MetaSHA,ValueSHA [32]byte}
func TestBacklogNativeStateProjection2382(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};ctx:=t.Context()
 dir:="/tmp/zs-resume/studies/2329";b,e:=os.ReadFile(filepath.Join(dir,"large-manifest.json"));must(e);var m struct{EventsSHA256 string `json:"events_sha256"`};must(json.Unmarshal(b,&m))
 events,e:=os.ReadFile(filepath.Join(dir,"large-events.jsonl"));must(e);if fmt.Sprintf("%x",sha256.Sum256(events))!=m.EventsSHA256{t.Fatal("source fixture")}
 source,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(source))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{t.Fatal("owner fixture")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("events"));hold:=s.maintRun.hold();defer hold()
 cred:=Credentials{AccessKeyID:"LOCAL2382",SecretAccessKey:"NativeStateProjectionFixture"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer srv.Close()
 cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
 client:=func()*streamStateClient{sc,e:=newStreamClient(cfg,"s3://events/actual");must(e);c,e:=newStreamStateClient(sc,"latest");must(e);return c}
 sc,e:=newStreamClient(cfg,"s3://events/actual");must(e);cut:=len(events)/2+bytes.IndexByte(events[len(events)/2:],'\n')+1
 _,e=sc.append(ctx,bytes.NewReader(events[:cut]),StreamAppendConfig{Rule:streamRule{Time:"t",TimeFormat:"unix"},At:-1});must(e)
 sp:=&StreamStateSpec{Kind:"latest",Key:"key",ID:"id",Op:"op",Order:"time"};_,e=client().build(ctx,StreamStateBuild{Spec:sp});must(e)
 _,e=sc.append(ctx,bytes.NewReader(events[cut:]),StreamAppendConfig{At:-1});must(e);_,e=client().build(ctx,StreamStateBuild{});must(e)
 c:=client();cat,e:=c.catalog(ctx);must(e);g:=cat.newest();if g.Gen!=2{t.Fatal("actual generations")}
 for _,n:=range []uint64{1,2}{v,e:=client().verify(ctx,n);must(e);if !v.Rebuilt||len(v.Problems)>0{t.Fatal("native state proof",v)}}
 winners:=map[string][]byte{}
 for i:=len(g.Runs)-1;i>=0;i--{ix,raw,e:=c.whole(ctx,g.Runs[i]);must(e);for _,b:=range ix.blocks{must(stateBlockEntries(raw[b.off:b.off+b.size],func(k,v []byte)error{if k[0]!='k'{return nil};if old,ok:=winners[string(k)];ok{v,e=stateMerge(sp,k,old,v);if e!=nil{return e}};winners[string(k)]=bytes.Clone(v);return nil}))}}
 sorted:=make([]string,0,len(winners));for k:=range winners{sorted=append(sorted,k)};slices.Sort(sorted);if len(sorted)!=5290{t.Fatal("actual winner coverage",len(sorted))}
 // Actual stock public query rows equal the recovered native run values, including deletions.
 got,_,_,e:=client().query(ctx,StateQuery{Deleted:true});must(e);var expected []StateEntry;for _,k:=range sorted{r,e:=stateEntryOf(sp,[]byte(k),winners[k]);must(e);expected=append(expected,r)};if !reflect.DeepEqual(got,expected){t.Fatal("native latest rows")}
 originalBlockBytes:=stateBlockBytes;defer func(){stateBlockBytes=originalBlockBytes}()
 put:=func(c *streamStateClient,key string,p []byte){_,e:=c.put(ctx,key,p,map[string]string{"If-None-Match":"*"});must(e)}
 get:=func(c *streamStateClient,key string,off,n int64,hash [32]byte)[]byte{p,_,ok,e:=c.get(ctx,key,off,n);must(e);if !ok||sha256.Sum256(p)!=hash||(n>=0&&int64(len(p))!=n){t.Fatal("exact signed component proof")};return p}
 encode:=func(k,v []byte)[]byte{p:=binary.AppendUvarint(nil,uint64(len(k)));p=append(p,k...);p=binary.AppendUvarint(p,uint64(len(v)));return append(p,v...)}
 for _,wide:=range []bool{false,true}{for _,cap:=range []int{8192,65536}{
  stateBlockBytes=cap;w:=newStateRunWriter()
  for _,k:=range sorted{v:=winners[k];if wide{r,e:=decodeStateLatest(v);must(e);sum:=sha256.Sum256(v);at:=binary.LittleEndian.Uint64(sum[:8])%uint64(len(source)-4096);r.val=source[at:at+4096];v=r.encode()};must(w.add([]byte(k),v))}
  raw,r:=w.finish();r.Written=uint64(cap);if wide{r.Written++};prep:=client();must(prep.putRun(ctx,raw,r));ix,e:=parseStateRunIndex(r,raw[r.IndexAt:]);must(e)
  var refs []projectionRef2382;var split []byte
  for _,br:=range ix.blocks{
   var meta,vals []byte;must(stateBlockEntries(raw[br.off:br.off+br.size],func(k,v []byte)error{l,e:=decodeStateLatest(v);if e!=nil{return e};value:=l.val;l.val=nil;mv:=binary.AppendUvarint(l.encode(),uint64(len(value)));meta=append(meta,encode(k,mv)...);vals=append(vals,value...);return nil}))
   x:=projectionRef2382{First:bytes.Clone(br.first),MetaAt:int64(len(split)),MetaN:int64(len(meta)),MetaSHA:sha256.Sum256(meta),ValueN:int64(len(vals)),ValueSHA:sha256.Sum256(vals)};split=append(split,meta...);x.ValueAt=int64(len(split));split=append(split,vals...);refs=append(refs,x)
  }
  // Compact binary directory: authenticate layout and first-key fence, each separate component.
  var di []byte;di=binary.AppendUvarint(di,uint64(len(refs)));for _,x:=range refs{di=binary.AppendUvarint(di,uint64(len(x.First)));di=append(di,x.First...);di=binary.AppendUvarint(di,uint64(x.MetaN));di=binary.AppendUvarint(di,uint64(x.ValueN));di=append(di,x.MetaSHA[:]...);di=append(di,x.ValueSHA[:]...)}
  key:=fmt.Sprintf("%sprojection-study/%t-%d",prep.prefix,wide,cap);put(prep,key,split);put(prep,key+"-dir",di)
  parseDir:=func(p []byte)[]projectionRef2382{d:=streamDecoder{b:p};n:=d.uvarint();var out []projectionRef2382;var off int64;for range n{x:=projectionRef2382{First:bytes.Clone(d.take(d.uvarint())),MetaAt:off,MetaN:int64(d.uvarint()),ValueN:int64(d.uvarint())};copy(x.MetaSHA[:],d.take(32));copy(x.ValueSHA[:],d.take(32));off+=x.MetaN;x.ValueAt=off;off+=x.ValueN;out=append(out,x)};if d.bad||len(d.b)!=0||off!=int64(len(split))||!reflect.DeepEqual(out,refs){t.Fatal("directory proof")};return out}
  decode:=func(meta,values []byte,full bool)[]byte{var out []byte;at:=0;must(stateBlockEntries(meta,func(k,v []byte)error{if len(v)==0{return errStateRun};d:=streamDecoder{b:v[1:]};_ = d.uvarint();_ = d.varint();prefix:=v[:len(v)-len(d.b)];n:=int(d.uvarint());if d.bad||len(d.b)!=0||n<0{return errStateRun};if full{if n>len(values)-at{return errStateRun};prefix=append(bytes.Clone(prefix),values[at:at+n]...)};at+=n;out=append(out,encode(k,prefix)...);return nil}));if full&&at!=len(values){t.Fatal("unconsumed value")};return out}
  for _,n:=range []int{1,8,64,len(sorted)}{
   wanted:=map[int]bool{};for i:=range n{j:=ix.blockOf([]byte(sorted[(i*7919)%len(sorted)]));if j<0{t.Fatal("index")};wanted[j]=true};if n==len(sorted){for j:=range ix.blocks{wanted[j]=true}}
   for _,full:=range []bool{false,true}{stock,ref:=client(),client();six,e:=stock.index(ctx,r);must(e);rd:=parseDir(get(ref,key+"-dir",0,-1,sha256.Sum256(di)));var expected,actual []byte
    for i:=range six.blocks{if !wanted[i]{continue};p,e:=stock.block(ctx,six,i);must(e);x:=rd[i];mb:=get(ref,key,x.MetaAt,x.MetaN,x.MetaSHA);var vb []byte;if full&&x.ValueN>0{vb=get(ref,key,x.ValueAt,x.ValueN,x.ValueSHA)};part:=decode(mb,vb,full);actual=append(actual,part...)
     if full{expected=append(expected,p...)}else{must(stateBlockEntries(p,func(k,v []byte)error{l,e:=decodeStateLatest(v);if e!=nil{return e};l.val=nil;expected=append(expected,encode(k,l.encode())...);return nil}))}
    }
    if !bytes.Equal(expected,actual){t.Fatal("exact native projection",wide,cap,n,full)}
    t.Logf("wide=%t cap=%d keys=%d full=%t blocks=%d ordinary_stored=%d split_stored=%d ordinary_requests=%d split_requests=%d ordinary_bytes=%d split_bytes=%d",wide,cap,n,full,len(wanted),len(raw),len(split)+len(di),stock.stats.Requests,ref.stats.Requests,stock.stats.StateBytes,ref.stats.StateBytes)
   }
  }
 }}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
