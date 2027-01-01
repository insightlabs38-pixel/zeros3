type NeuroglancerPointsOptions struct{Scale int;MaxPoints,MaxQueryInputBytes,MaxDecodedChunkBytes,MaxResultBytes,MaxCacheBytes int64;CacheMode string;RequireStored bool}
type NeuroglancerPointsReceipt struct{
 Tree string `json:"tree"`;TreeGeneration uint64 `json:"tree_generation"`;TreeCommitment string `json:"tree_commitment"`
 Scale int;ScaleKey,DType,Encoding,CacheMode,Scope string;Origin [3]int64;Channels int64;Points int
 InfoBytes,QueryInputBytes,ResultBytes,IndexCacheBytes,EncodedCacheBytes,DecodedCacheBytes int64
 RangeReads,MissingPoints,ExactCacheHits,DecodedCacheHits int;ResultSHA256 string
}
func(r *FileTreeReader) NeuroglancerPoints(dir string,positions [][3]int64,o NeuroglancerPointsOptions)([]byte,*NeuroglancerPointsReceipt,error){
 access,e:=r.ngNativeSource(dir);if e!=nil{return nil,nil,e}
 if o.MaxPoints==0{o.MaxPoints=65536};if o.MaxQueryInputBytes==0{o.MaxQueryInputBytes=128<<20};if o.MaxDecodedChunkBytes==0{o.MaxDecodedChunkBytes=64<<20};if o.MaxResultBytes==0{o.MaxResultBytes=64<<20};if o.MaxCacheBytes==0{o.MaxCacheBytes=16<<20};if o.CacheMode==""{o.CacheMode="encoded-freeze"}
 if o.MaxPoints<1||int64(len(positions))>o.MaxPoints||o.MaxQueryInputBytes<1||o.MaxDecodedChunkBytes<1||o.MaxDecodedChunkBytes>=math.MaxInt64||o.MaxResultBytes<1||o.MaxCacheBytes<0{return nil,nil,ngErr("point budget")}
 switch o.CacheMode{case "none":o.MaxCacheBytes=0;case "encoded-freeze","encoded-lru","decoded":default:return nil,nil,ngErr("point cache mode")}
 d,e:=openNG(access,o.Scale,o.MaxQueryInputBytes);if e!=nil{return nil,nil,e};d.decodeLimit=o.MaxDecodedChunkBytes;d.resultLimit=o.MaxResultBytes
 width,e:=mulNG(d.elem,d.channels);if e!=nil||width>math.MaxInt||width>o.MaxResultBytes{return nil,nil,ngErr("point width")}
 size,e:=mulNG(width,int64(len(positions)));if e!=nil||size>math.MaxInt||size>o.MaxResultBytes{return nil,nil,ngErr("point result budget")}
 // Validate all bounds before allocating or reading selected physical data.
 for _,p:=range positions{for i:=range 3{if p[i]<0||p[i]>=d.scale.Size[i]{return nil,nil,ngErr("point bounds")}}}
 indexCap:=o.MaxCacheBytes/2;dataCap:=o.MaxCacheBytes-indexCap;d.cacheLimit=indexCap
 p:=newPointsNG(d,dataCap,dataCap);p.encodedOnly=o.CacheMode!="decoded";p.freeze=o.CacheMode=="encoded-freeze"
 out:=make([]byte,0,int(size));for _,pos:=range positions{x,e:=p.point(pos);if e!=nil{return nil,nil,e};if int64(len(x))!=width{return nil,nil,ngErr("point size")};if o.RequireStored&&d.stats.Missing>0{return nil,nil,ngErr("missing selected point")};out=append(out,x...)}
 if p.rawPeak+p.decodedPeak+d.cacheCharge>o.MaxCacheBytes{return nil,nil,ngErr("point cache charge")}
 scope:="selected verified source ranges only";if d.scale.Sharding!=nil&&d.scale.Sharding.DataCodec=="gzip"{scope="complete selected gzip chunk decode"}
 receipt:=&NeuroglancerPointsReceipt{Tree:r.root.Tree,TreeGeneration:r.root.Gen,TreeCommitment:fmt.Sprintf("%x",r.root.commit),Scale:o.Scale,ScaleKey:d.scale.Key,DType:d.dtype,Encoding:d.scale.Encoding,CacheMode:o.CacheMode,Scope:scope,Origin:d.scale.Offset,Channels:d.channels,Points:len(positions),InfoBytes:d.infoBytes,QueryInputBytes:d.stats.Bytes,ResultBytes:int64(len(out)),IndexCacheBytes:d.cacheCharge,EncodedCacheBytes:p.rawPeak,DecodedCacheBytes:p.decodedPeak,RangeReads:d.stats.Reads,MissingPoints:d.stats.Missing,ExactCacheHits:p.rawHits,DecodedCacheHits:p.decodedHits,ResultSHA256:fmt.Sprintf("%x",sha256.Sum256(out))}
 return out,receipt,nil
}
func runNeuroglancerPoints(args []string){
 f:=flag.NewFlagSet("tree neuroglancer-points",flag.ExitOnError);db:=f.String("store","./zeros3-data","offline native store");gen:=f.Uint64("gen",0,"pinned native generation");positions:=f.String("points","","JSON coordinate array");receipt:=f.Bool("receipt",false,"print receipt instead of ordered raw point values")
 var o NeuroglancerPointsOptions;f.IntVar(&o.Scale,"scale",0,"external scale index");f.Int64Var(&o.MaxPoints,"max-points",0,"point count budget");f.Int64Var(&o.MaxQueryInputBytes,"max-input-bytes",0,"query physical input budget");f.Int64Var(&o.MaxDecodedChunkBytes,"max-decoded-bytes",0,"per decoded chunk/index budget");f.Int64Var(&o.MaxResultBytes,"max-result-bytes",0,"point output budget");f.Int64Var(&o.MaxCacheBytes,"max-cache-bytes",0,"estimated total cache budget");f.StringVar(&o.CacheMode,"cache-mode","","none, encoded-freeze, encoded-lru, decoded");f.BoolVar(&o.RequireStored,"require-stored",false,"reject virtual points")
 av:=recordsArgs(f,args);if len(av)<1||len(av)>2||*positions==""{treeFail(ngErr("provide TREE [PATH] and -points JSON"))};dir:="";if len(av)==2{dir=av[1]}
 // Dynamic slices prevent the fixed-array JSON decoder from silently padding or dropping coordinate fields.
 var rows [][]int64;treeFail(json.Unmarshal([]byte(*positions),&rows));q:=make([][3]int64,len(rows));for i,v:=range rows{if len(v)!=3{treeFail(ngErr("point coordinate triple"))};copy(q[i][:],v)}
 treeFail(func()error{if _,e:=os.Stat(filepath.Join(*db,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*db,false);if e!=nil{return e};defer lock.release();s,e:=OpenStoreShared(*db);if e!=nil{return e};defer s.Close();r,e:=s.FileTreeOpenReader(av[0],*gen);if e!=nil{return e};defer r.Close();b,p,e:=r.NeuroglancerPoints(dir,q,o);if e!=nil{return e};if *receipt{return ckShow(os.Stdout,p)};n,e:=os.Stdout.Write(b);if e==nil&&n!=len(b){return io.ErrShortWrite};return e}())
}
