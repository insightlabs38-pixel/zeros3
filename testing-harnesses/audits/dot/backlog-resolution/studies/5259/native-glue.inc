func n5XZDecode(p []byte,want int64)([]byte,error){
 if want<0||want>math.MaxInt{return nil,xzBad}
 f,e:=xzParse(p,int(want),patchMaxDict,4096);if e!=nil{return nil,e}
 out:=make([]byte,0,int(want))
 for _,b:=range f.blocks{
  z:=patchXZ{dict:b.dict}
  data,e:=z.decode(p[b.start:b.end-1],int64(b.decoded))
  if e!=nil||!xzCheck(f.kind,data,b.check){return nil,xzBad}
  out=append(out,data...)
 }
 return out,nil
}
type n5NativeSource struct{r *FileTreeReader;dir string}
func (s n5NativeSource)Read(p string,maxBytes int64)([]byte,error){
 if s.dir!=""{p=s.dir+"/"+p}
 i,e:=s.r.Stat(p);if e!=nil{return nil,e}
 if i.Type!=0||i.Size<0||i.Size>maxBytes||i.Size>math.MaxInt{return nil,errors.New("N5 physical file or input budget")}
 f,e:=s.r.Open(p);if e!=nil{return nil,e};b:=make([]byte,int(i.Size));if len(b)==0{return b,nil}
 n,e:=f.ReadAt(b,0);if e!=nil||n!=len(b){return nil,errors.Join(e,io.ErrUnexpectedEOF)};return b,nil
}
type N5ReadOptions struct{From,To []int64;MaxInputBytes,MaxDecodedBytes,MaxResultBytes,MaxChunks int64;RequireStored bool}
type N5ReadReceipt struct{
 Tree string `json:"tree"`;TreeGeneration uint64 `json:"tree_generation"`;TreeCommitment string `json:"tree_commitment"`
 DataType,Compression string;Dimensions,BlockShape,From,To []int64
 MetadataBytes,EncodedBytes,DecodedBytes,ResultBytes,Chunks,MissingChunks int64
 ResultSHA256 string
}
func (r *FileTreeReader) N5Read(dir string,o N5ReadOptions)([]byte,*N5ReadReceipt,error){
 if dir!=""&&(path.IsAbs(dir)||path.Clean(dir)!=dir||dir=="."||dir==".."||strings.HasPrefix(dir,"../")||strings.ContainsAny(dir,"\\\x00")){return nil,nil,errors.New("N5 directory")}
 if o.MaxInputBytes==0{o.MaxInputBytes=128<<20};if o.MaxDecodedBytes==0{o.MaxDecodedBytes=256<<20};if o.MaxResultBytes==0{o.MaxResultBytes=64<<20};if o.MaxChunks==0{o.MaxChunks=65536}
 if o.MaxInputBytes<1||o.MaxDecodedBytes<1||o.MaxDecodedBytes>=int64(math.MaxInt)-(1<<20)||o.MaxResultBytes<1||o.MaxChunks<1{return nil,nil,errors.New("N5 invalid budget")}
 m,b,s,e:=n5Select(n5NativeSource{r,dir},o.From,o.To,n5ReadBudget{o.MaxInputBytes,o.MaxDecodedBytes,o.MaxResultBytes,o.MaxChunks,o.RequireStored});if e!=nil{return nil,nil,e}
 if o.From==nil&&o.To==nil{o.From=make([]int64,len(m.Dimensions));o.To=m.Dimensions}
 p:=&N5ReadReceipt{Tree:r.root.Tree,TreeGeneration:r.root.Gen,TreeCommitment:fmt.Sprintf("%x",r.root.commit),DataType:m.DataType,Compression:m.Compression.Type,Dimensions:m.Dimensions,BlockShape:m.Block,From:o.From,To:o.To,MetadataBytes:s.Metadata,EncodedBytes:s.Encoded,DecodedBytes:s.Decoded,ResultBytes:int64(len(b)),Chunks:s.Chunks,MissingChunks:s.Missing,ResultSHA256:fmt.Sprintf("%x",sha256.Sum256(b))}
 if m.Compression.Type=="gzip"&&m.Compression.UseZlib{p.Compression="zlib"}
 return b,p,nil
}
func runN5Read(args []string){
 f:=flag.NewFlagSet("tree n5-read",flag.ExitOnError);db:=f.String("store","./zeros3-data","offline native store");gen:=f.Uint64("gen",0,"pinned native generation");from:=f.String("from","","inclusive coordinates");to:=f.String("to","","exclusive coordinates")
 var o N5ReadOptions
 f.Int64Var(&o.MaxInputBytes,"max-input-bytes",0,"metadata plus encoded input budget");f.Int64Var(&o.MaxDecodedBytes,"max-decoded-bytes",0,"aggregate decoded chunk bytes");f.Int64Var(&o.MaxResultBytes,"max-result-bytes",0,"selected result budget");f.Int64Var(&o.MaxChunks,"max-chunks",0,"selected grid positions budget");f.BoolVar(&o.RequireStored,"require-stored",false,"reject missing selected chunks");receipt:=f.Bool("receipt",false,"print receipt instead of C-order little-endian bytes")
 av:=recordsArgs(f,args);if len(av)<1||len(av)>2{treeFail(errors.New("provide TREE [PATH]"))};dir:="";if len(av)==2{dir=av[1]}
 parse:=func(s string)([]int64,error){if s==""{return nil,errors.New("N5 coordinates")};p:=strings.Split(s,",");if len(p)>16{return nil,errors.New("N5 rank")};v:=make([]int64,len(p));for i,x:=range p{n,e:=strconv.ParseInt(x,10,64);if e!=nil{return nil,e};v[i]=n};return v,nil}
 if *from!=""||*to!=""{var e error;o.From,e=parse(*from);treeFail(e);o.To,e=parse(*to);treeFail(e)}
 treeFail(func()error{if _,e:=os.Stat(filepath.Join(*db,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*db,false);if e!=nil{return e};defer lock.release();s,e:=OpenStoreShared(*db);if e!=nil{return e};defer s.Close();r,e:=s.FileTreeOpenReader(av[0],*gen);if e!=nil{return e};defer r.Close();b,p,e:=r.N5Read(dir,o);if e!=nil{return e};if *receipt{return ckShow(os.Stdout,p)};n,e:=os.Stdout.Write(b);if e==nil&&n!=len(b){return io.ErrShortWrite};return e}())
}
