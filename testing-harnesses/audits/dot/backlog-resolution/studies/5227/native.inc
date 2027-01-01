// RecordsRangeProofOptions describes a complete ordered metadata range, not
// pagination. Zero budgets select bounded defaults. Raw proof pages can include
// neighboring inline values and descriptors; the proof is NOT a privacy boundary.
type RecordsRangeProofOptions struct {
 From, To, Prefix string
 MaxBytes int64
 MaxNodes, MaxRows int
}
type RecordsRangeProofReceipt struct {
 Contents [32]byte
 Rows []Record
 ProofBytes int64
 Nodes int
 OutsideRows, OutsideInlineBytes int64
}
func recRangeProofOptions(o RecordsRangeProofOptions)(RecordsRangeProofOptions,error){
 if len(o.From)>recMaxKey||len(o.To)>recMaxKey||len(o.Prefix)>recMaxKey||o.To!=""&&o.From>o.To{return o,fmt.Errorf("%w: proof range",errRecords)}
 o.From,o.To=(&RecordsScan{From:o.From,To:o.To,Prefix:o.Prefix}).bounds()
 if o.MaxBytes==0{o.MaxBytes=64<<20};if o.MaxNodes==0{o.MaxNodes=1<<16};if o.MaxRows==0{o.MaxRows=recScanMax}
 if o.MaxBytes<40||o.MaxNodes<1||o.MaxRows<1{return o,fmt.Errorf("%w: proof budget",errRecords)}
 return o,nil
}
func recRangeProofOverlap(a,b,lo,hi string)bool{return (hi==""||a<hi)&&(b==""||b>lo)&&(hi==""||lo<hi)}
// ProveRange returns a complete native Contents-root proof for the selected
// metadata. No value bodies except inline bytes already in raw proof pages.
func(rd *RecordsReader) ProveRange(opt RecordsRangeProofOptions)([]byte,error){
 o,e:=recRangeProofOptions(opt);if e!=nil{return nil,e}
 defer rd.s.beginRead()()
 root:=rd.root.tree;b:=append([]byte("NRP1"),root.sum[:]...);b=binary.LittleEndian.AppendUint32(b,0)
 if root.n==0{return b,nil};nodes,rows:=0,0
 var walk func(volRef,string,string)error
 walk=func(ref volRef,low,high string)error{
  if ref.level==volRunLevel||nodes>=o.MaxNodes||int64(ref.n)+4>o.MaxBytes-int64(len(b)){return fmt.Errorf("%w: proof node or byte budget",errRecords)}
  raw,e:=rd.s.volLoad(ref,nil);if e!=nil{return e};n,e:=recMap.parse(raw,ref.level);if e!=nil{return e}
  if sha256.Sum256(raw)!=ref.sum||len(n.keys)==0||low!=""&&n.keys[0]!=low||high!=""&&n.keys[len(n.keys)-1]>=high{return fmt.Errorf("%w: proof node identity or interval",errRecordsNode)}
  nodes++;b=binary.LittleEndian.AppendUint32(b,uint32(len(raw)));b=append(b,raw...)
  if n.kids==nil{for _,k:=range n.keys{if k>=o.From&&(o.To==""||k<o.To){if rows>=o.MaxRows{return fmt.Errorf("%w: proof row budget",errRecords)};rows++}};return nil}
  for i,k:=range n.keys{end:=high;if i+1<len(n.keys){end=n.keys[i+1]};if recRangeProofOverlap(k,end,o.From,o.To){if e:=walk(n.kids[i],k,end);e!=nil{return e}}};return nil
 }
 if e=walk(root,"","");e!=nil{return nil,e};if uint64(nodes)>math.MaxUint32{return nil,fmt.Errorf("%w: proof node count",errRecords)};binary.LittleEndian.PutUint32(b[36:40],uint32(nodes));return b,nil
}
// VerifyRecordsRangeProof recomputes the complete selected metadata against
// caller-trusted native Contents. It does not authenticate the caller's root
// source or verify chunked bodies. Query and budgets come from the caller.
func VerifyRecordsRangeProof(raw []byte,contents [32]byte,opt RecordsRangeProofOptions)(*RecordsRangeProofReceipt,error){
 o,e:=recRangeProofOptions(opt);if e!=nil{return nil,e};bad:=fmt.Errorf("%w: incomplete or invalid range proof",errRecordsNode)
 if len(raw)<40||int64(len(raw))>o.MaxBytes||string(raw[:4])!="NRP1"||!bytes.Equal(raw[4:36],contents[:]){return nil,bad}
 count:=uint64(binary.LittleEndian.Uint32(raw[36:40]));b:=raw[40:]
 if count>uint64(o.MaxNodes)||count>uint64(len(b)/4){return nil,bad}
 p:=&RecordsRangeProofReceipt{Contents:contents,Rows:[]Record{},ProofBytes:int64(len(raw)),Nodes:int(count)}
 if contents==([32]byte{}){if count!=0||len(b)!=0{return nil,bad};return p,nil}
 if count==0||len(b)<9{return nil,bad}
 n:=uint64(binary.LittleEndian.Uint32(b));if n<ftNodeHeader||n>uint64(len(b)-4)||n>cdcMaxChunkSize{return nil,bad}
 root:=volRef{sum:contents,n:uint32(n),level:b[8]};if root.level==volRunLevel{return nil,bad}
 var used uint64
 var walk func(volRef,string,string)error
 walk=func(ref volRef,low,high string)error{
  if used>=count||len(b)<4||ref.level==volRunLevel{return bad};n:=uint64(binary.LittleEndian.Uint32(b));b=b[4:];if n!=uint64(ref.n)||n>uint64(len(b)){return bad};raw:=b[:n];b=b[n:];used++
  if sha256.Sum256(raw)!=ref.sum{return bad};x,e:=recMap.parse(raw,ref.level);if e!=nil||len(x.keys)==0||low!=""&&x.keys[0]!=low||high!=""&&x.keys[len(x.keys)-1]>=high{return bad}
  for i,k:=range x.keys{
   if x.kids!=nil{end:=high;if i+1<len(x.keys){end=x.keys[i+1]};if recRangeProofOverlap(k,end,o.From,o.To){if e=walk(x.kids[i],k,end);e!=nil{return e}};continue}
   v,e:=recDecode(x.vals[i]);if e!=nil{return e}
   if k>=o.From&&(o.To==""||k<o.To){if len(p.Rows)>=o.MaxRows||len(p.Rows)>0&&p.Rows[len(p.Rows)-1].Key>=k{return bad};p.Rows=append(p.Rows,Record{Key:k,Size:v.length(),SHA256:v.sum()})}else{p.OutsideRows++;if !v.chunked(){p.OutsideInlineBytes+=v.length()}}
  };return nil
 }
 if e=walk(root,"","");e!=nil||used!=count||len(b)!=0{return nil,bad};return p,nil
}
func runRecordsRangeProof(args []string,verify bool){
 f:=flag.NewFlagSet("records range proof",flag.ExitOnError);dir:=f.String("store","./zeros3-data","offline store (prove only)");gen:=f.Uint64("gen",0,"generation (prove only)");expected:=f.String("root-sha","","caller trusted Records Contents, required to verify")
 var o RecordsRangeProofOptions
 f.StringVar(&o.From,"from","","inclusive first key");f.StringVar(&o.To,"to","","exclusive upper key");f.StringVar(&o.Prefix,"prefix","","key prefix")
 f.Int64Var(&o.MaxBytes,"max-bytes",0,"proof byte budget");f.IntVar(&o.MaxNodes,"max-nodes",0,"proof node budget");f.IntVar(&o.MaxRows,"max-rows",0,"complete result row budget")
 av:=recordsArgs(f,args);if len(av)!=1{recordsFail(fmt.Errorf("one collection or proof path required"))}
 if verify{
  if *expected==""{recordsFail(fmt.Errorf("trusted -root-sha is required"))};b,e:=hex.DecodeString(*expected);if e!=nil||len(b)!=32{recordsFail(fmt.Errorf("invalid Contents digest"))};var root [32]byte;copy(root[:],b)
  limits,e:=recRangeProofOptions(o);recordsFail(e);in:=os.Stdin;if av[0]!="-"{in,e=os.Open(av[0]);recordsFail(e);defer in.Close()}
  raw,e:=readAllLimited(in,limits.MaxBytes);recordsFail(e);receipt,e:=VerifyRecordsRangeProof(raw,root,o);recordsFail(e);enc:=json.NewEncoder(os.Stdout);for _,r:=range receipt.Rows{recordsFail(enc.Encode(r))};return
 }
 recordsFail(func()error{
  if _,e:=os.Stat(filepath.Join(*dir,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*dir,false);if e!=nil{return e};defer lock.release()
  s,e:=OpenStoreShared(*dir);if e!=nil{return e};defer s.Close();rd,e:=s.RecordsOpen(av[0],*gen);if e!=nil{return e};defer rd.Close()
  if *expected!=""{b,e:=hex.DecodeString(*expected);c:=rd.root.Contents();if e!=nil||len(b)!=32||!bytes.Equal(b,c[:]){return fmt.Errorf("pinned Contents mismatch")}}
  raw,e:=rd.ProveRange(o);if e!=nil{return e};n,e:=os.Stdout.Write(raw);if e==nil&&n!=len(raw){e=io.ErrShortWrite};return e
 }())
}
