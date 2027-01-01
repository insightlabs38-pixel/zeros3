func runTypedParquetTree(args []string){
 f:=flag.NewFlagSet("typed parquet-tree",flag.ExitOnError)
 dir:=f.String("store","./zeros3-data","offline store")
 gen:=f.Uint64("gen",0,"explicit retained source generation")
 source:=f.String("source-commitment","","expected source commitment")
 tree:=f.String("tree","","dedicated existing file tree")
 treeGen:=f.Uint64("tree-gen",0,"expected current target generation")
 prior:=f.String("prior","","verified prior output tree commitment")
 from:=f.Uint64("from",0,"first uint64 key (inclusive)")
 to:=f.Uint64("to",0,"last uint64 key (exclusive)")
 width:=f.Uint64("width",4096,"key interval per shard")
 fields:=f.String("fields","","comma-separated projection; omitted: all")
 codec:=f.String("compression","zstd","none, zstd or snappy")
 maxShards:=f.Int("max-shards",4096,"maximum materialized shards")
 scanBytes:=f.Int64("scan-bytes",1<<30,"maximum logical source scan per shard")
 arg:=recordsArgs(f,args)
 if len(arg)!=1||*tree==""||*gen==0||*treeGen==0{fmt.Fprintln(os.Stderr,"zeros3: typed parquet-tree ID -gen N -tree ID -tree-gen N -from U -to U -width U");os.Exit(2)}
 recordsFail(func()error{
  if _,e:=os.Stat(filepath.Join(*dir,"FORMAT.json"));e!=nil{return e}
  lock,e:=acquireStoreLock(*dir,true);if e!=nil{return e};defer lock.release()
  s,e:=OpenStore(*dir);if e!=nil{return e};defer s.Close()
  req:=TypedParquetTreeRequest{Source:arg[0],Generation:*gen,SourceCommitment:*source,Tree:*tree,TreeGeneration:*treeGen,PriorCommitment:*prior,From:*from,To:*to,Width:*width,Compression:*codec,MaxShards:*maxShards,ScanBytes:*scanBytes}
  if *fields!=""{req.Fields=strings.Split(*fields,",")}
  v,e:=s.TypedParquetTree(req);if e!=nil{return e}
  volPrint(v);return nil
 }())
}
