type CiftiReadOptions struct{Selectors []CiftiSelector;MaxInputBytes,MaxDecodedBytes,MaxResultBytes,MaxMetadataBytes,MaxRanges,MaxRunProducts int64;ScaledFloat64,InspectOnly bool}
type CiftiAxisRun struct{Start,End,OutputStart int64}
type CiftiReadReceipt struct{
 Tree string `json:"tree"`;TreeGeneration uint64 `json:"tree_generation"`;TreeCommitment string `json:"tree_commitment"`
 Nifti niInfo;MatrixShape,ResultShape []int64;Intent int32;XMLSHA256 string;XMLBytes int;Axes []map[string]any;SelectedAxisRuns [][]CiftiAxisRun
 OutputRepresentation,RawSHA256,ResultSHA256 string;LogicalInputBytes,GzipDecodedBytes,MetadataBytes,ResultBytes,RangeReads int64
}
func cAxisPlanNative(axis map[string]any,s CiftiSelector,maxN int64)([]cRun,int64,error){
 n,ok:=axis["size"].(int64);if !ok||n<0{return nil,0,cErr("axis size")}
 contiguous:=func(lo,hi int64)([]cRun,int64,error){if lo<0||hi<lo||hi>n||hi-lo>maxN{return nil,0,cErr("projection size")};if lo==hi{return []cRun{},0,nil};return []cRun{{lo,hi,0}},hi-lo,nil}
 if s.Kind=="all"{return contiguous(0,n)}
 if s.Kind=="series"{
  start,ok:=axis["start"].(float64);step,k:=axis["step"].(float64);var lo,hi float64
  if !ok||!k||json.Unmarshal(s.Lo,&lo)!=nil||json.Unmarshal(s.Hi,&hi)!=nil||!niFinite(lo)||!niFinite(hi)||hi<lo||!niFinite(start)||!niFinite(step){return nil,0,cErr("series selector")}
  if n==0{return contiguous(0,0)};at:=func(i int64)float64{return start+float64(i)*step};if !niFinite(at(n-1)){return nil,0,cErr("series extent")}
  if step==0{if lo<=start&&start<hi{return contiguous(0,n)};return contiguous(0,0)}
  search:=func(pred func(float64)bool)int64{l,h:=int64(0),n;for l<h{i:=l+(h-l)/2;if pred(at(i)){h=i}else{l=i+1}};return l}
  if step>0{return contiguous(search(func(v float64)bool{return v>=lo}),search(func(v float64)bool{return v>=hi}))}
  return contiguous(search(func(v float64)bool{return v<hi}),search(func(v float64)bool{return v<lo}))
 }
 positions,e:=cPositions(axis,s,maxN);if e!=nil{return nil,0,e};return cRuns(positions),int64(len(positions)),nil
}
func cProjectNative(r *niReader,m cInfo,selectors []CiftiSelector,maxProducts int64)([]int64,[][]CiftiAxisRun,[]byte,error){
 rank:=len(m.Shape);if len(selectors)==0{selectors=make([]CiftiSelector,rank);for i:=range selectors{selectors[i].Kind="all"}};if len(selectors)!=rank{return nil,nil,nil,cErr("selector rank")}
 w:=int64(niWidth(m.Nifti.DataType));maxN:=min(r.lim.Output/w,int64(math.MaxInt));shape:=make([]int64,rank);runs:=make([][]cRun,rank);receipts:=make([][]CiftiAxisRun,rank);count:=make([]int64,rank)
 for i:=range rank{var e error;runs[i],shape[i],e=cAxisPlanNative(m.Axes[i],selectors[i],maxN);if e!=nil{return nil,nil,nil,e};receipts[i]=make([]CiftiAxisRun,0,len(runs[i]));for _,a:=range runs[i]{receipts[i]=append(receipts[i],CiftiAxisRun{a.lo,a.hi,a.dst})};count[i]=int64(len(runs[i]))}
 if slices.Contains(shape,int64(0)){return shape,receipts,[]byte{},nil}
 n,e:=niProd(shape);if e!=nil||n>maxN{return nil,nil,nil,cErr("projection output bound")}
 products,e:=niProd(count);if e!=nil||products>maxProducts{return nil,nil,nil,cErr("projection product budget")}
 bounds:=func(selected []cRun)([]int64,[]int64,[]int64){lo,hi:=[]int64{0,0,0,0},[]int64{1,1,1,1};size:=make([]int64,rank);for i,a:=range selected{lo=append(lo,a.lo);hi=append(hi,a.hi);size[i]=a.hi-a.lo};return lo,hi,size}
 if products==1{one:=make([]cRun,rank);for i:=range rank{one[i]=runs[i][0]};lo,hi,_:=bounds(one);b,e:=r.selection(m.Nifti,lo,hi);return shape,receipts,b,e}
 out:=make([]byte,n*w);selected:=make([]cRun,0,rank);var visit func(int)error
 visit=func(i int)error{if i<rank{for _,a:=range runs[i]{selected=append(selected,a);if e:=visit(i+1);e!=nil{return e};selected=selected[:len(selected)-1]};return nil}
  lo,hi,size:=bounds(selected);b,e:=r.selection(m.Nifti,lo,hi);if e!=nil{return e};at:=make([]int64,rank);zero:=make([]int64,rank);src:=int64(0)
  for{dst:=int64(0);for j,a:=range selected{dst=dst*shape[j]+a.dst+at[j]};copy(out[dst*w:dst*w+w],b[src:src+w]);src+=w;if !niNext(at,zero,size){break}};return nil
 }
 if e=visit(0);e!=nil{return nil,nil,nil,e};return shape,receipts,out,nil
}
func(r *FileTreeReader) CiftiRead(p string,o CiftiReadOptions)([]byte,*CiftiReadReceipt,error){
 if o.MaxInputBytes==0{o.MaxInputBytes=128<<20};if o.MaxDecodedBytes==0{o.MaxDecodedBytes=256<<20};if o.MaxResultBytes==0{o.MaxResultBytes=64<<20};if o.MaxMetadataBytes==0{o.MaxMetadataBytes=16<<20};if o.MaxRanges==0{o.MaxRanges=65536};if o.MaxRunProducts==0{o.MaxRunProducts=65536}
 if o.MaxInputBytes<1||o.MaxDecodedBytes<1||o.MaxDecodedBytes>=math.MaxInt64||o.MaxResultBytes<1||o.MaxMetadataBytes<1||o.MaxRanges<1||o.MaxRunProducts<1||o.InspectOnly&&(len(o.Selectors)>0||o.ScaledFloat64){return nil,nil,cErr("invalid query or budget")}
 core:=&niReader{src:niNativeSource{r},lim:niBudget{o.MaxInputBytes,o.MaxDecodedBytes,o.MaxResultBytes,o.MaxMetadataBytes,o.MaxRanges},cached:map[string][]byte{}}
 m,e:=cOpen(core,p);if e!=nil{return nil,nil,e};receipt:=&CiftiReadReceipt{Tree:r.root.Tree,TreeGeneration:r.root.Gen,TreeCommitment:fmt.Sprintf("%x",r.root.commit),Nifti:m.Nifti,MatrixShape:m.Shape,Intent:m.Intent,XMLSHA256:m.XMLSHA,XMLBytes:m.XMLBytes,Axes:m.Axes}
 var data []byte
 if o.InspectOnly{receipt.OutputRepresentation="semantic axis metadata only"}else{
  if o.ScaledFloat64{w:=int64(niWidth(m.Nifti.DataType));core.lim.Output=min(core.lim.Output,o.MaxResultBytes/8*w)}
  shape,positions,b,e:=cProjectNative(core,m,o.Selectors,o.MaxRunProducts);if e!=nil{return nil,nil,e};receipt.ResultShape=shape;receipt.SelectedAxisRuns=positions;receipt.RawSHA256=fmt.Sprintf("%x",sha256.Sum256(b));data=b;receipt.OutputRepresentation="raw numeric matrix C-order little-endian"
  if o.ScaledFloat64{data,e=niScale(b,m.Nifti,o.MaxResultBytes);if e!=nil{return nil,nil,e};receipt.OutputRepresentation="scaled float64 matrix C-order little-endian"};receipt.ResultSHA256=fmt.Sprintf("%x",sha256.Sum256(data))
 }
 receipt.LogicalInputBytes,receipt.GzipDecodedBytes,receipt.MetadataBytes,receipt.ResultBytes,receipt.RangeReads=core.stats.Input,core.stats.Decoded,core.stats.Metadata,int64(len(data)),core.stats.Reads
 return data,receipt,nil
}
func runCiftiRead(args []string){
 f:=flag.NewFlagSet("tree cifti-read",flag.ExitOnError);db:=f.String("store","./zeros3-data","offline native store");gen:=f.Uint64("gen",0,"pinned native generation");sel:=f.String("selectors","","JSON axis selectors");receipt:=f.Bool("receipt",false,"print receipt instead of matrix bytes");var o CiftiReadOptions
 f.BoolVar(&o.InspectOnly,"inspect",false,"inspect semantic axis metadata without matrix output");f.BoolVar(&o.ScaledFloat64,"scaled-f64",false,"explicit float64 scale");f.Int64Var(&o.MaxInputBytes,"max-input-bytes",0,"physical input budget");f.Int64Var(&o.MaxDecodedBytes,"max-decoded-bytes",0,"gzip decoded budget");f.Int64Var(&o.MaxResultBytes,"max-result-bytes",0,"selected output budget");f.Int64Var(&o.MaxMetadataBytes,"max-metadata-bytes",0,"header/XML metadata budget");f.Int64Var(&o.MaxRanges,"max-ranges",0,"physical range calls");f.Int64Var(&o.MaxRunProducts,"max-run-products",0,"Cartesian region count budget")
 av:=recordsArgs(f,args);if len(av)!=2{treeFail(cErr("provide TREE PATH"))};if *sel!=""{treeFail(json.Unmarshal([]byte(*sel),&o.Selectors))}
 treeFail(func()error{if _,e:=os.Stat(filepath.Join(*db,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*db,false);if e!=nil{return e};defer lock.release();s,e:=OpenStoreShared(*db);if e!=nil{return e};defer s.Close();r,e:=s.FileTreeOpenReader(av[0],*gen);if e!=nil{return e};defer r.Close();b,p,e:=r.CiftiRead(av[1],o);if e!=nil{return e};if *receipt||o.InspectOnly{return ckShow(os.Stdout,p)};n,e:=os.Stdout.Write(b);if e==nil&&n!=len(b){return io.ErrShortWrite};return e}())
}
