// RecordValueRangeReceipt identifies the selected bytes and the pinned native
// record descriptor. Selected chunk verification is distinct from verifying
// the complete value's digest.
type RecordValueRangeReceipt struct {
 Collection string `json:"collection"`
 Generation uint64 `json:"generation"`
 RootCommitment string `json:"root_commitment"`
 Contents string `json:"contents"`
 Record Record `json:"record"`
 Offset int64 `json:"offset"`
 Length int64 `json:"length"`
 SelectedSHA256 string `json:"selected_sha256"`
 VerifiedChunks int `json:"verified_chunks"`
 VerifiedChunkBytes int64 `json:"verified_chunk_bytes"`
 WholeValueVerified bool `json:"whole_value_verified"`
}
// GetRange reads exactly the requested range or returns an error. Its record
// descriptor is authenticated by the reader's pinned generation. A chunked
// partial value is verified through the touched CAS chunks, not the whole SHA.
func(rd *RecordsReader) GetRange(key string,off,length int64)([]byte,*RecordValueRangeReceipt,error){
 defer rd.s.beginRead()()
 if e:=recKeyOK(key);e!=nil{return nil,nil,e};v,ok,e:=rd.row(key);if e!=nil{return nil,nil,e};if !ok{return nil,nil,fmt.Errorf("%w: no such record",errRecords)}
 size:=v.length();if off<0||length<0||off>size||length>size-off{return nil,nil,fmt.Errorf("%w: record byte range",errRecords)}
 p:=&RecordValueRangeReceipt{Collection:rd.root.ID,Generation:rd.root.Gen,RootCommitment:fmt.Sprintf("%x",rd.root.commit),Contents:fmt.Sprintf("%x",rd.root.Contents()),Record:Record{Key:key,Size:size,SHA256:v.sum()},Offset:off,Length:length}
 var out []byte
 switch {
 case !v.chunked():
  out=bytes.Clone(v.inline[off:off+length]);p.WholeValueVerified=true
 case off==0&&length==size:
  out,e=rd.s.recValue(&v);if e!=nil{return nil,nil,e};p.VerifiedChunks=len(v.chunks);p.VerifiedChunkBytes=size;p.WholeValueVerified=true
 default:
  out=make([]byte,length)
  if length>0{var pos int64;end:=off+length
   for _,c:=range v.chunks{next:=pos+c.n
    if next>off&&pos<end{b,e:=rd.s.casReadH(c.sum,nil,nil);if e!=nil{return nil,nil,e};if int64(len(b))!=c.n{return nil,nil,fmt.Errorf("%w: record chunk size",errRecordsNode)}
     a,z:=max(pos,off),min(next,end);copy(out[a-off:z-off],b[a-pos:z-pos]);p.VerifiedChunks++;p.VerifiedChunkBytes+=c.n
    };pos=next;if pos>=end{break}
   }
  }
 }
 if p.WholeValueVerified&&off==0&&length==size{p.SelectedSHA256=fmt.Sprintf("%x",p.Record.SHA256)}else{p.SelectedSHA256=fmt.Sprintf("%x",sha256.Sum256(out))}
 return out,p,nil
}
func runRecordValueRange(args []string){
 f:=flag.NewFlagSet("records get-range",flag.ExitOnError);dir:=f.String("store","./zeros3-data","offline store");gen:=f.Uint64("gen",0,"generation");off:=f.Int64("offset",0,"value byte offset");n:=f.Int64("length",-1,"exact byte count (required)");meta:=f.Bool("receipt",false,"print JSON verification receipt instead of bytes")
 a:=recordsArgs(f,args);if len(a)!=2||*n<0{recordsFail(fmt.Errorf("collection, key and nonnegative -length are required"))}
 recordsFail(func()error{
  if _,e:=os.Stat(filepath.Join(*dir,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*dir,false);if e!=nil{return e};defer lock.release()
  s,e:=OpenStoreShared(*dir);if e!=nil{return e};defer s.Close();r,e:=s.RecordsOpen(a[0],*gen);if e!=nil{return e};defer r.Close();v,receipt,e:=r.GetRange(a[1],*off,*n);if e!=nil{return e}
  if *meta{return json.NewEncoder(os.Stdout).Encode(receipt)};w,e:=os.Stdout.Write(v);if e==nil&&w!=len(v){e=io.ErrShortWrite};return e
 }())
}
