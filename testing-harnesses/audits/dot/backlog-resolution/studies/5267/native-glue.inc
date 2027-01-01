type niNativeSource struct{r *FileTreeReader}
func(s niNativeSource)Size(p string)(int64,error){i,e:=s.r.Stat(p);if e!=nil{return 0,e};if i.Type!=0||i.Size<0{return 0,niErr("regular native file")};return i.Size,nil}
func(s niNativeSource)Read(p string,off,n int64)([]byte,error){f,e:=s.r.Open(p);if e!=nil{return nil,e};if off<0||n<0||n>math.MaxInt||off>f.Info.Size||n>f.Info.Size-off{return nil,niErr("native source range")};b:=make([]byte,int(n));if n==0{return b,nil};k,e:=f.ReadAt(b,off);if e!=nil||k!=len(b){return nil,errors.Join(e,io.ErrUnexpectedEOF)};return b,nil}
type NiftiReadOptions struct{From,To []int64;MaxInputBytes,MaxDecodedBytes,MaxResultBytes,MaxMetadataBytes,MaxRanges int64;ScaledFloat64 bool}
type NiftiReadReceipt struct{Tree string `json:"tree"`;TreeGeneration uint64 `json:"tree_generation"`;TreeCommitment string `json:"tree_commitment"`;Info niInfo;From,To []int64;RawSHA256,ResultSHA256,OutputRepresentation string;LogicalInputBytes,GzipDecodedBytes,MetadataBytes,ResultBytes,RangeReads int64}
func niScale(b []byte,m niInfo,lim int64)([]byte,error){
 w:=niWidth(m.DataType);if w==0||len(b)%w!=0||int64(len(b)/w)>lim/8||len(b)/w>math.MaxInt/8{return nil,niErr("scaled result budget")};out:=make([]byte,len(b)/w*8)
 for i:=0;i<len(b)/w;i++{p:=b[i*w:];var x float64
 switch m.DataType{case 2:x=float64(p[0]);case 256:x=float64(int8(p[0]));case 4:x=float64(int16(binary.LittleEndian.Uint16(p)));case 512:x=float64(binary.LittleEndian.Uint16(p));case 8:x=float64(int32(binary.LittleEndian.Uint32(p)));case 768:x=float64(binary.LittleEndian.Uint32(p));case 16:x=float64(math.Float32frombits(binary.LittleEndian.Uint32(p)));case 64:x=math.Float64frombits(binary.LittleEndian.Uint64(p));case 1024:x=float64(int64(binary.LittleEndian.Uint64(p)));case 1280:x=float64(binary.LittleEndian.Uint64(p))}
 if m.Slope!=1{x=float64(x*m.Slope)};if m.Inter!=0{x+=m.Inter};binary.LittleEndian.PutUint64(out[i*8:],math.Float64bits(x))
 };return out,nil
}
func(r *FileTreeReader) NiftiRead(p string,o NiftiReadOptions)([]byte,*NiftiReadReceipt,error){
 if o.MaxInputBytes==0{o.MaxInputBytes=128<<20};if o.MaxDecodedBytes==0{o.MaxDecodedBytes=256<<20};if o.MaxResultBytes==0{o.MaxResultBytes=64<<20};if o.MaxMetadataBytes==0{o.MaxMetadataBytes=16<<20};if o.MaxRanges==0{o.MaxRanges=65536}
 if o.MaxInputBytes<1||o.MaxDecodedBytes<1||o.MaxDecodedBytes>=math.MaxInt64||o.MaxResultBytes<1||o.MaxMetadataBytes<1||o.MaxRanges<1{return nil,nil,niErr("invalid budget")}
 core:=&niReader{src:niNativeSource{r},lim:niBudget{o.MaxInputBytes,o.MaxDecodedBytes,o.MaxResultBytes,o.MaxMetadataBytes,o.MaxRanges},cached:map[string][]byte{}}
 m,e:=core.open(p);if e!=nil{return nil,nil,e}
 if o.From==nil&&o.To==nil{o.From=make([]int64,len(m.Shape));o.To=append([]int64(nil),m.Shape...)}
 if o.ScaledFloat64&&len(o.From)==len(m.Shape)&&len(o.To)==len(m.Shape){shape:=make([]int64,len(m.Shape));for i:=range shape{if o.From[i]<0||o.To[i]<o.From[i]||o.To[i]>m.Shape[i]{return nil,nil,niErr("selection bounds")};shape[i]=o.To[i]-o.From[i]};n,e:=niProd(shape);if e!=nil||n>o.MaxResultBytes/8{return nil,nil,niErr("scaled result budget")}}
 b,e:=core.selection(m,o.From,o.To);if e!=nil{return nil,nil,e};raw:=sha256.Sum256(b);repr:="raw numeric C-order little-endian"
 if o.ScaledFloat64{b,e=niScale(b,m,o.MaxResultBytes);if e!=nil{return nil,nil,e};repr="scaled float64 C-order little-endian"}
 receipt:=&NiftiReadReceipt{Tree:r.root.Tree,TreeGeneration:r.root.Gen,TreeCommitment:fmt.Sprintf("%x",r.root.commit),Info:m,From:o.From,To:o.To,RawSHA256:fmt.Sprintf("%x",raw),ResultSHA256:fmt.Sprintf("%x",sha256.Sum256(b)),OutputRepresentation:repr,LogicalInputBytes:core.stats.Input,GzipDecodedBytes:core.stats.Decoded,MetadataBytes:core.stats.Metadata,ResultBytes:int64(len(b)),RangeReads:core.stats.Reads}
 return b,receipt,nil
}
func runNiftiRead(args []string){
 f:=flag.NewFlagSet("tree nifti-read",flag.ExitOnError);db:=f.String("store","./zeros3-data","offline native store");gen:=f.Uint64("gen",0,"pinned native generation");from:=f.String("from","","inclusive coordinates");to:=f.String("to","","exclusive coordinates");receipt:=f.Bool("receipt",false,"print receipt instead of voxel bytes")
 var o NiftiReadOptions;f.Int64Var(&o.MaxInputBytes,"max-input-bytes",0,"physical input budget");f.Int64Var(&o.MaxDecodedBytes,"max-decoded-bytes",0,"gzip decompressed budget");f.Int64Var(&o.MaxResultBytes,"max-result-bytes",0,"selected raw or scaled result budget");f.Int64Var(&o.MaxMetadataBytes,"max-metadata-bytes",0,"validated header/extension budget");f.Int64Var(&o.MaxRanges,"max-ranges",0,"physical read calls");f.BoolVar(&o.ScaledFloat64,"scaled-f64",false,"apply slope/intercept to float64, otherwise preserve raw voxel bits")
 av:=recordsArgs(f,args);if len(av)!=2{treeFail(niErr("provide TREE PATH"))}
 parse:=func(s string)([]int64,error){if s==""{return nil,niErr("coordinates")};p:=strings.Split(s,",");if len(p)>7{return nil,niErr("rank")};v:=make([]int64,len(p));for i,x:=range p{n,e:=strconv.ParseInt(x,10,64);if e!=nil{return nil,e};v[i]=n};return v,nil}
 if *from!=""||*to!=""{var e error;o.From,e=parse(*from);treeFail(e);o.To,e=parse(*to);treeFail(e)}
 treeFail(func()error{if _,e:=os.Stat(filepath.Join(*db,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*db,false);if e!=nil{return e};defer lock.release();s,e:=OpenStoreShared(*db);if e!=nil{return e};defer s.Close();r,e:=s.FileTreeOpenReader(av[0],*gen);if e!=nil{return e};defer r.Close();b,p,e:=r.NiftiRead(av[1],o);if e!=nil{return e};if *receipt{return ckShow(os.Stdout,p)};n,e:=os.Stdout.Write(b);if e==nil&&n!=len(b){return io.ErrShortWrite};return e}())
}
