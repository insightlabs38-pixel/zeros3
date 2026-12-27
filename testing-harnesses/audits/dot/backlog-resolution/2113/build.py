from pathlib import Path
import hashlib,difflib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func runDataset(args []string) {')
code=r'''// DatasetTreeSource identifies what the local catalog operation resolved.
// Catalog URI strings are labels only; this code never opens external URLs.
type DatasetTreeSource struct {
 URI string `json:"uri"`
 Source ComposeSource `json:"source"`
 Resolved ComposeResolved `json:"resolved"`
}

type DatasetTreeResult struct {
 Tree string `json:"tree"`
 Generation uint64 `json:"generation"`
 Commitment string `json:"commitment"`
 References int `json:"references"`
 Bytes int64 `json:"bytes"`
 Named int64 `json:"named_bytes"`
 Copied int64 `json:"copied_bytes"`
 Sources []DatasetTreeSource `json:"sources"`
}

// DatasetTree publishes a local catalog as one new immutable file-tree
// generation. Local s3:// labels name objects in this Store; an explicit
// binding can instead select any existing supported immutable local source.
// Every referenced range and tree path is checked before a writer is opened.
func (s *Store) DatasetTree(ctx context.Context,id string,catalog []byte,bindings map[string]ComposeSource)(*DatasetTreeResult,error){
 refs,err:=datasetCatalog(catalog);if err!=nil{return nil,err}
 if len(refs)==0{return nil,errors.New("catalog: no references")}
 if id==""{id=newUUIDv7()}
 defer s.beginOp()()
 xs:=s.rootSources()
 transferred:=false
 defer func(){if !transferred{xs.held.close()}}()
 paths:=make(map[string]bool,len(refs));for _,r:=range refs{paths[r.key]=true}
 sources:=map[string]ComposeSource{}
 result:=&DatasetTreeResult{Tree:id,References:len(refs)}
 for _,r:=range refs{
  if err:=ctx.Err();err!=nil{return nil,err}
  for q:=path.Dir(r.key);q!=".";q=path.Dir(q){if paths[q]{return nil,fmt.Errorf("catalog: %q is both file and directory",q)}}
  n:=int64(len(r.data))
  if r.url!=""{
   src,ok:=sources[r.url]
   if !ok{
    if src,ok=bindings[r.url];!ok{
     bucket,key,e:=parseS3URI(r.url);if e!=nil{return nil,fmt.Errorf("catalog: %q needs an explicit local source binding",r.url)}
     src=ComposeSource{Bucket:bucket,Key:key}
    }
    if _,err:=xs.open(src);err!=nil{return nil,fmt.Errorf("catalog: %q: %w",r.url,err)}
    sources[r.url]=src
    result.Sources=append(result.Sources,DatasetTreeSource{r.url,src,xs.res[src]})
   }
   in:=xs.in[src]
   if r.off<0||r.off>in.size{return nil,fmt.Errorf("catalog: %q lies outside its source",r.key)}
   n=in.size-r.off
   if r.n>=0{if r.n>n{return nil,fmt.Errorf("catalog: %q lies outside its source",r.key)};n=r.n}
  }
  if n>ftMaxFile||n>math.MaxInt64-result.Bytes{return nil,fmt.Errorf("catalog: %q exceeds tree size accounting",r.key)}
  result.Bytes+=n
 }
 t,err:=s.fileTreeNewOnly(id);if err!=nil{return nil,err}
 defer t.Close()
 t.from=xs;transferred=true
 for _,r:=range refs{
  if err:=ctx.Err();err!=nil{return nil,err}
  if dir:=path.Dir(r.key);dir!="."{if err:=t.MkdirAll(dir,0755);err!=nil{return nil,err}}
  op:=FileTreeOp{Op:"put",Path:r.key,Data:r.data}
  if r.url!=""{
   src:=sources[r.url]
   rng:=RootRange{From:&src,Offset:r.off}
   if r.n>=0{n:=r.n;rng.Length=&n}
   op=FileTreeOp{Op:"compose",Path:r.key,Ranges:[]RootRange{rng},least:tableChunk}
  }else if len(r.data)==0{empty:="";op.Data=nil;op.Text=&empty}
  if err:=t.Apply(&op);err!=nil{return nil,err}
 }
 if err:=ctx.Err();err!=nil{return nil,err}
 root,err:=t.Commit();if err!=nil{return nil,err}
 result.Generation,result.Commitment=root.Gen,hex.EncodeToString(root.commit[:])
 result.Named,result.Copied=xs.named,xs.copied
 return result,nil
}

func runDatasetTree(args []string){
 f:=flag.NewFlagSet("dataset zarr-tree",flag.ExitOnError)
 dir:=f.String("store","./zeros3-data","existing offline store")
 id:=f.String("tree","","ID of a new tree (default generated)")
 f.Usage=func(){fmt.Fprintln(f.Output(),"usage: zeros3 dataset zarr-tree [-store DIR] [-tree NEW-ID] CATALOG.json")}
 f.Parse(args);if f.NArg()!=1{f.Usage();os.Exit(2)}
 fail:=func(e error){if e!=nil{fmt.Fprintf(os.Stderr,"zeros3: dataset zarr-tree: %v\n",e);os.Exit(1)}}
 file,err:=os.Open(f.Arg(0));fail(err)
 b,err:=readAllLimited(file,1<<30);err=errors.Join(err,file.Close());fail(err)
 _,err=os.Stat(filepath.Join(*dir,"FORMAT.json"));fail(err)
 lock,err:=acquireStoreLock(*dir,true);fail(err);defer lock.release()
 store,err:=OpenStore(*dir);fail(err);defer store.Close()
 result,err:=store.DatasetTree(context.Background(),*id,b,nil);fail(err)
 volPrint(result)
}

'''
# actual Python raw source backticks escaped in heredoc by JS interpolation, normalize
code=code.replace('\\`','`')
t=s[:a]+code+s[a:]
t=t.replace('func runDataset(args []string) {\n','func runDataset(args []string) {\n\tif len(args)>0&&args[0]=="zarr-tree"{runDatasetTree(args[1:]);return}\n',1)
t=t.replace('       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/\n','       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/\n       zeros3 dataset zarr-tree [-store DIR] CATALOG.json\n',1)
d=Path(__file__).parent;(d/'candidate.go').write_text(t)
