
// TypedParquetTreeRequest materializes fixed unsigned-integer key ranges in a
// dedicated local file tree. For reuse PriorCommitment must identify the exact
// current tree produced by an earlier successful materialization trusted by
// the caller. A footer or a user-authored manifest alone is not provenance.
type TypedParquetTreeRequest struct {
 Source string
 Generation uint64
 Tree string
 TreeGeneration uint64
 PriorCommitment string
 From,To,Width uint64
 Fields []string
 Compression string
 MaxShards int
 ScanBytes int64
}
type TypedParquetTreeStats struct {
 Root *FileTreeRoot
 Source *RecordsRoot
 ScannedRows,ScanBytes,LiteralBytes,NamedBytes,CopiedBytes int64
 Reused,Rewritten int
}
type typedPQTreeShard struct {
 Name string
 From,To uint64
 Rows int
 Bytes,Prefix,Aligned int64
 Whole,PrefixSHA,FooterSHA,Fields string
 HashState []byte
}
type typedPQTreeManifest struct {
 Version int
 Source,Commitment,Schema,Codec string
 Generation,From,To,Width uint64
 Fields []string
 AllFields bool
 Shards []typedPQTreeShard
}
func typedPQTreeBad(why string)error{return fmt.Errorf("%w: Parquet tree: %s",errRecords,why)}
func typedPQTreeHex(b []byte)string{return fmt.Sprintf("%x",sha256.Sum256(b))}
func typedPQTreeFooter(r io.ReaderAt,n int64)(int64,[]byte,error){
 if n<12{return 0,nil,typedPQTreeBad("short Parquet")}
 var h [4]byte;var tail [8]byte
 if _,e:=r.ReadAt(h[:],0);e!=nil||string(h[:])!="PAR1"{return 0,nil,typedPQTreeBad("header")}
 if _,e:=r.ReadAt(tail[:],n-8);e!=nil||string(tail[4:])!="PAR1"{return 0,nil,typedPQTreeBad("trailer")}
 l:=int64(binary.LittleEndian.Uint32(tail[:4]));if l<1||l>pqFooterMax||l>n-12{return 0,nil,typedPQTreeBad("footer length")}
 at:=n-8-l;b:=make([]byte,l);if got,e:=r.ReadAt(b,at);e!=nil||got!=len(b){return 0,nil,typedPQTreeBad("footer read")}
 return at,b,nil
}
func typedPQTreeParse(b []byte)(*tcFields,map[string]*tcFields,error){
 r:=&tcReader{b:b,most:1<<22};m:=r.fields(0)
 if len(b)==0||len(b)>pqFooterMax||r.err!=nil||len(r.b)!=0||!bytes.Equal(tcAppendFields(nil,m),b){return nil,nil,typedPQTreeBad("not canonical native footer")}
 seen:=map[int16]bool{};for _,f:=range *m{if seen[f.id]{return nil,nil,typedPQTreeBad("duplicate metadata")};seen[f.id]=true}
 if m.index(8)>=0{return nil,nil,typedPQTreeBad("encrypted metadata")}
 c,ok:=tcGet[[]byte](m,6);if !ok||string(c)!="ZeroS3 typed-parquet version 1"{return nil,nil,typedPQTreeBad("foreign producer")}
 l,ok:=tcGet[*tcList](m,5);if !ok{return nil,nil,typedPQTreeBad("missing metadata")}
 kv,ok:=tcStructs(l);if !ok{return nil,nil,typedPQTreeBad("malformed metadata")}
 out:=map[string]*tcFields{};for _,f:=range kv{k,kok:=tcGet[[]byte](f,1);v,vok:=tcGet[[]byte](f,2);if !kok||!vok||v==nil||out[string(k)]!=nil||len(*f)!=2{return nil,nil,typedPQTreeBad("malformed metadata entry")};out[string(k)]=f}
 return m,out,nil
}
func typedPQTreeRebind(footer []byte,prior *typedPQTreeManifest,sh typedPQTreeShard,head *RecordsRoot)([]byte,error){
 m,kv,e:=typedPQTreeParse(footer);if e!=nil{return nil,e}
 for k,v:=range map[string]string{"zeros3.commitment":prior.Commitment,"zeros3.generation":strconv.FormatUint(prior.Generation,10),"zeros3.schema_hash":prior.Schema,"zeros3.fields":sh.Fields,"zeros3.state_encoding":"0 missing;1 null;2 present"}{
  f:=kv[k];if f==nil{return nil,typedPQTreeBad("missing prior metadata")};b,ok:=tcGet[[]byte](f,2);if !ok||string(b)!=v{return nil,typedPQTreeBad("prior metadata differs")}
 }
 if typedPQTreeHex(footer)!=sh.FooterSHA{return nil,typedPQTreeBad("prior footer identity")}
 kv["zeros3.commitment"].set(2,tcBinary,[]byte(hex.EncodeToString(head.commit[:])))
 kv["zeros3.generation"].set(2,tcBinary,[]byte(strconv.FormatUint(head.Gen,10)))
 return tcAppendFields(nil,m),nil
}
func typedPQTreeReceipt(f io.ReaderAt,n int64,name string,lo,hi uint64,rows int)(typedPQTreeShard,error){
 sh:=typedPQTreeShard{Name:name,From:lo,To:hi,Rows:rows,Bytes:n}
 off,footer,e:=typedPQTreeFooter(f,n);if e!=nil{return sh,e}
 _,kv,e:=typedPQTreeParse(footer);if e!=nil{return sh,e};field:=kv["zeros3.fields"];if field==nil{return sh,typedPQTreeBad("missing fields")};fields,ok:=tcGet[[]byte](field,2);if !ok{return sh,typedPQTreeBad("missing fields")}
 sh.Prefix,sh.Aligned,sh.FooterSHA,sh.Fields=off,off/sha256.BlockSize*sha256.BlockSize,typedPQTreeHex(footer),string(fields)
 h:=sha256.New();if _,e=io.CopyN(h,io.NewSectionReader(f,0,sh.Aligned),sh.Aligned);e!=nil{return sh,e}
 sh.HashState,e=h.(encoding.BinaryMarshaler).MarshalBinary();if e!=nil{return sh,e}
 if _,e=io.CopyN(h,io.NewSectionReader(f,sh.Aligned,off-sh.Aligned),off-sh.Aligned);e!=nil{return sh,e};sh.PrefixSHA=hex.EncodeToString(h.Sum(nil))
 if _,e=io.CopyN(h,io.NewSectionReader(f,off,n-off),n-off);e!=nil{return sh,e};sh.Whole=hex.EncodeToString(h.Sum(nil));return sh,nil
}
func typedPQTreeSuffix(f io.ReaderAt,sh typedPQTreeShard,footer []byte)([]byte,string,error){
 if sh.Prefix<4||sh.Aligned!=sh.Prefix/sha256.BlockSize*sha256.BlockSize||sh.Bytes<=sh.Prefix{return nil,"",typedPQTreeBad("prior prefix geometry")}
 h:=sha256.New()
 if e:=h.(encoding.BinaryUnmarshaler).UnmarshalBinary(sh.HashState);e!=nil{return nil,"",e}
 if _,e:=io.CopyN(h,io.NewSectionReader(f,sh.Aligned,sh.Prefix-sh.Aligned),sh.Prefix-sh.Aligned);e!=nil{return nil,"",e}
 if hex.EncodeToString(h.Sum(nil))!=sh.PrefixSHA{return nil,"",typedPQTreeBad("prior hash state/prefix")}
 b:=append(bytes.Clone(footer),byte(0),byte(0),byte(0),byte(0));binary.LittleEndian.PutUint32(b[len(b)-4:],uint32(len(footer)));b=append(b,"PAR1"...)
 h.Write(b);return b,hex.EncodeToString(h.Sum(nil)),nil
}
// TypedParquetTree publishes the complete materialization in one FileTree commit.
// No publication is made on a failed scan, proof, compose, or stale writer.
func(s *Store) TypedParquetTree(req TypedParquetTreeRequest)(res TypedParquetTreeStats,err error){
 if req.Generation==0||req.TreeGeneration==0||req.From>=req.To||req.Width==0||req.Width>recScanMax||req.MaxShards<0||req.ScanBytes<0{return res,typedPQTreeBad("explicit generations and valid range/budgets required")}
 n:=(req.To-req.From-1)/req.Width+1
 maxShards:=cmp.Or(req.MaxShards,4096);if maxShards>math.MaxInt/4096||n>uint64(maxShards){return res,typedPQTreeBad("shard budget")}
 codec:=cmp.Or(req.Compression,"zstd")
 if codec!="zstd"&&codec!="none"&&codec!="snappy"{return res,typedPQTreeBad("compression")}
 rd,e:=s.TypedOpen(req.Source,req.Generation);if e!=nil{return res,e};defer rd.Close()
 head:=rd.Root();sc:=rd.Schema()
 if len(sc.key)!=1||sc.Fields[sc.key[0]].Type.Kind!=TypedUint64{return res,typedPQTreeBad("requires one uint64 primary key")}
 sel,e:=rd.pick(req.Fields,true);if e!=nil{return res,e}
 if _,e=typedParquetFields(rd,TypedScan{Fields:req.Fields});e!=nil{return res,e}
 pr,e:=s.FileTreeOpenReader(req.Tree,req.TreeGeneration);if e!=nil{return res,e};defer pr.Close()
 target:=pr.Root()
 live,e:=s.FileTreeRootAt(req.Tree,0);if e!=nil{return res,e};if live.Gen!=target.Gen||live.commit!=target.commit{return res,typedPQTreeBad("stale target generation")}
 var prior typedPQTreeManifest;changed:=make([]bool,int(n))
 for i:=range changed{changed[i]=true}
 if req.PriorCommitment=="" {
  if target.Counts.Files!=0||target.Counts.Links!=0||target.Counts.Dirs>1{return res,typedPQTreeBad("initial target must be empty")}
 }else{
  want,e:=decodeHexSHA256(req.PriorCommitment);if e!=nil||want!=target.commit{return res,typedPQTreeBad("prior target commitment")}
  f,e:=pr.Open("manifest.json");if e!=nil{return res,e}
  if f.Info.Size<1||f.Info.Size>int64(maxShards)*4096{return res,typedPQTreeBad("manifest size")}
  raw,e:=io.ReadAll(io.NewSectionReader(f,0,f.Info.Size));if e!=nil||int64(len(raw))!=f.Info.Size{return res,typedPQTreeBad("manifest read")}
  if e=exactJSON(raw,&prior);e!=nil{return res,e}
  if prior.Version!=1||prior.Source!=head.ID||prior.Generation==0||prior.Generation>head.Gen||prior.From!=req.From||prior.To!=req.To||prior.Width!=req.Width||prior.Codec!=codec||prior.AllFields!=(req.Fields==nil)||!slices.Equal(prior.Fields,req.Fields)||len(prior.Shards)!=int(n)||target.Counts.Files!=int64(n)+1||target.Counts.Links!=0||target.Counts.Dirs>1{return res,typedPQTreeBad("prior plan differs")}
  old,e:=s.RecordsRootAt(head.ID,prior.Generation);if e!=nil{return res,e}
  if hex.EncodeToString(old.commit[:])!=prior.Commitment||hex.EncodeToString(old.SchemaHash[:])!=prior.Schema{return res,typedPQTreeBad("prior source root")}
  for i,sh:=range prior.Shards{lo:=req.From+uint64(i)*req.Width;hi:=lo+min(req.Width,req.To-lo);if sh.Name!=fmt.Sprintf("part-%05d.parquet",i)||sh.From!=lo||sh.To!=hi||sh.Rows<0||uint64(sh.Rows)>hi-lo{return res,typedPQTreeBad("prior shard plan")}}
  if head.commit==old.commit {res.Root=target;res.Source=head;res.Reused=int(n);return res,nil}
  if old.SchemaHash==head.SchemaHash{
   clear(changed)
   a,b,e:=s.TypedDiff(old.ID,old.Gen,head.ID,head.Gen,req.Fields,true,func(ch *TypedRowChange)error{
    key,e:=sc.readTuple([]byte(ch.Tuple),nil);if e!=nil||len(key)!=1{return typedPQTreeBad("changed key")}
    k:=key[0].Uint();if k<req.From||k>=req.To{return nil}
    same:=ch.From!=nil&&ch.To!=nil
    if same{if len(ch.From.Values)!=len(sel.want)||len(ch.To.Values)!=len(sel.want){return typedPQTreeBad("changed projection")};for i,j:=range sel.want{if !sc.Fields[j].Type.equal(&ch.From.Values[i],&ch.To.Values[i]){same=false;break}}}
    if !same{changed[(k-req.From)/req.Width]=true};return nil
   })
   if e!=nil{return res,e};if a.commit!=old.commit||b.commit!=head.commit{return res,typedPQTreeBad("diff roots")}
  }
 }
 wr,e:=s.FileTreeOpen(req.Tree,req.TreeGeneration);if e!=nil{return res,e};defer wr.Close()
 now:=typedPQTreeManifest{Version:1,Source:head.ID,Commitment:hex.EncodeToString(head.commit[:]),Schema:hex.EncodeToString(head.SchemaHash[:]),Codec:codec,Generation:head.Gen,From:req.From,To:req.To,Width:req.Width,Fields:slices.Clone(req.Fields),AllFields:req.Fields==nil}
 for i,rewrite:=range changed{
  lo:=req.From+uint64(i)*req.Width;hi:=lo+min(req.Width,req.To-lo);name:=fmt.Sprintf("part-%05d.parquet",i)
  var sh typedPQTreeShard
  if rewrite{
   e:=func()error{
    f,e:=os.CreateTemp("","zeros3-parquet-shard-*");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
    st,e:=rd.WriteParquet(f,TypedScan{Fields:req.Fields,From:[]TypedValue{TypedUint(lo)},To:[]TypedValue{TypedUint(hi)},Limit:recScanMax,MaxBytes:cmp.Or(req.ScanBytes,int64(1<<30))},512,16<<20,codec);if e!=nil{return e}
    if st.Next!=""{return typedPQTreeBad("shard scan incomplete; reduce width or increase scan budget")}
    size,e:=f.Seek(0,io.SeekCurrent);if e!=nil{return e}
    sh,e=typedPQTreeReceipt(f,size,name,lo,hi,st.Rows);if e!=nil{return e}
    proof:=sha256.New();if e=wr.Apply(&FileTreeOp{Op:"put",Path:name,src:io.TeeReader(io.NewSectionReader(f,0,size),proof)});e!=nil{return e};if hex.EncodeToString(proof.Sum(nil))!=sh.Whole{return typedPQTreeBad("fresh shard changed during publication")}
    res.ScannedRows+=int64(st.Rows);res.ScanBytes+=st.RowBytes+st.LargeBytes;res.LiteralBytes+=size;res.Rewritten++;return nil
   }();if e!=nil{return res,e}
  }else{
   sh=prior.Shards[i];f,e:=pr.Open(name);if e!=nil{return res,e}
   off,footer,e:=typedPQTreeFooter(f,f.Info.Size);if e!=nil{return res,e};if off!=sh.Prefix||f.Info.Size!=sh.Bytes{return res,typedPQTreeBad("prior file geometry")}
   foot,e:=typedPQTreeRebind(footer,&prior,sh,head);if e!=nil{return res,e}
   suffix,sum,e:=typedPQTreeSuffix(f,sh,foot);if e!=nil{return res,e}
   from:=ComposeSource{Tree:target.Tree,Generation:target.Gen,Commitment:hex.EncodeToString(target.commit[:]),Path:name}
   if e=wr.Apply(&FileTreeOp{Op:"compose",Path:name,All:true,SHA256:sum,Ranges:[]RootRange{{From:&from,Length:&off},{Data:suffix}}});e!=nil{return res,e}
   sh.Bytes=off+int64(len(suffix));sh.Whole=sum;sh.FooterSHA=typedPQTreeHex(foot);res.Reused++;res.LiteralBytes+=int64(len(suffix))
  }
  now.Shards=append(now.Shards,sh)
 }
 raw,e:=json.Marshal(now);if e!=nil{return res,e}
 if int64(len(raw))>int64(maxShards)*4096{return res,typedPQTreeBad("manifest budget")}
 if e=wr.Apply(&FileTreeOp{Op:"put",Path:"manifest.json",Data:raw});e!=nil{return res,e}
 if wr.from!=nil{res.NamedBytes,res.CopiedBytes=wr.from.named,wr.from.copied}
 res.Root,e=wr.Commit();if e!=nil{return res,e};res.Source=head;return res,nil
}
