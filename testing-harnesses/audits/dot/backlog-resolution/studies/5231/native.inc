// CheckpointCutReceipt binds a producer-declared complete byte set to one
// immutable native tree. It does not assert that the producer chose a
// semantically consistent training step or recorded every required input.
type CheckpointCutReceipt struct {
 Producer string `json:"producer"`
 Step uint64 `json:"step"`
 ManifestSHA256 string `json:"manifest_sha256"`
 Tree string `json:"tree"`
 Generation uint64 `json:"generation"`
 RootCommitment string `json:"root_commitment"`
 Parts int `json:"parts"`
 Files int `json:"files"`
 Bytes int64 `json:"bytes"`
}
type ckCutFile struct{Path string `json:"path"`;Bytes int64 `json:"bytes"`;SHA256 string `json:"sha256"`}
type ckCutPart struct{ID string `json:"id"`;Step *uint64 `json:"step"`;Files []ckCutFile `json:"files"`}
type ckCutManifest struct{Format string `json:"format"`;Version int `json:"version"`;Producer string `json:"producer"`;Step *uint64 `json:"step"`;Required []string `json:"required"`;Parts []ckCutPart `json:"parts"`}
type ckCutWant struct{size int64;sum [32]byte}
type ckCut struct{files map[string]ckCutWant;receipt CheckpointCutReceipt}
func ckCutErr(s string)error{return fmt.Errorf("checkpoint cut: %s",s)}
func ckCutJSON(d *json.Decoder,depth int)error{
 if depth>16{return ckCutErr("manifest nesting")}
 t,e:=d.Token();if e!=nil{return e};delim,ok:=t.(json.Delim);if !ok{return nil}
 if delim=='{'{seen:=map[string]bool{};for d.More(){k,e:=d.Token();if e!=nil{return e};name,ok:=k.(string);if !ok||seen[name]{return ckCutErr("duplicate or invalid JSON key")};switch name{case "format","version","producer","step","required","parts","id","files","path","bytes","sha256":default:return ckCutErr("noncanonical manifest field")};seen[name]=true;if e=ckCutJSON(d,depth+1);e!=nil{return e}};end,e:=d.Token();if e!=nil||end!=json.Delim('}'){return ckCutErr("JSON object")};return nil}
 if delim=='['{for d.More(){if e=ckCutJSON(d,depth+1);e!=nil{return e}};end,e:=d.Token();if e!=nil||end!=json.Delim(']'){return ckCutErr("JSON array")};return nil}
 return ckCutErr("JSON value")
}
func parseCheckpointCut(raw []byte)(*ckCut,error){
 if !utf8.Valid(raw){return nil,ckCutErr("manifest UTF-8")}
 d:=json.NewDecoder(bytes.NewReader(raw));d.UseNumber();if e:=ckCutJSON(d,0);e!=nil{return nil,e};if _,e:=d.Token();e!=io.EOF{return nil,ckCutErr("trailing manifest")}
 var m ckCutManifest;d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if e:=d.Decode(&m);e!=nil{return nil,e}
 if m.Format!="ZS3-CHECKPOINT-CUT"||m.Version!=1||m.Producer==""||m.Step==nil||len(m.Required)==0||len(m.Parts)!=len(m.Required){return nil,ckCutErr("manifest identity or required parts")}
 seen:=map[string]bool{};for _,id:=range m.Required{if id==""||seen[id]{return nil,ckCutErr("required part identity")};seen[id]=true}
 cut:=&ckCut{files:map[string]ckCutWant{},receipt:CheckpointCutReceipt{Producer:m.Producer,Step:*m.Step,ManifestSHA256:fmt.Sprintf("%x",sha256.Sum256(raw)),Parts:len(seen)}}
 for _,p:=range m.Parts{
  if p.Step==nil||*p.Step!=*m.Step||!seen[p.ID]||len(p.Files)==0{return nil,ckCutErr("missing, repeated or wrong-step part")};delete(seen,p.ID)
  for _,f:=range p.Files{if f.Path==""||f.Path=="."||path.IsAbs(f.Path)||path.Clean(f.Path)!=f.Path||strings.HasPrefix(f.Path,"../")||f.Path==".."||strings.ContainsAny(f.Path,"\\\x00")||f.Bytes<0{return nil,ckCutErr("invalid file path or length")}
   if _,ok:=cut.files[f.Path];ok{return nil,ckCutErr("duplicate file")};sum,e:=decodeHexSHA256(f.SHA256);if e!=nil{return nil,e}
   if f.Bytes>math.MaxInt64-cut.receipt.Bytes{return nil,ckCutErr("aggregate length overflow")};cut.receipt.Bytes+=f.Bytes
   cut.files[f.Path]=ckCutWant{f.Bytes,sum}
  }
 }
 if len(seen)!=0{return nil,ckCutErr("missing required part")};cut.receipt.Files=len(cut.files);return cut,nil
}
func(c *ckCut) host(f *ckFiles)error{
 if len(f.names)!=len(c.files){return ckCutErr("host file set differs from manifest")}
 seen:=map[string]bool{};for _,name:=range f.names{key:=filepath.ToSlash(name);w,ok:=c.files[key];if !ok||seen[key]||f.size[name]!=w.size{return ckCutErr("host file identity/size differs from manifest: "+key)};seen[key]=true};return nil
}
type ckCutOpen func(string)(io.ReaderAt,func()error,error)
func(c *ckCut) verify(walk func(string,func(FileTreeInfo)error)error,open ckCutOpen)error{
 seen:=map[string]bool{};var files []FileTreeInfo
 if e:=walk("",func(i FileTreeInfo)error{if i.Type==fs.ModeDir{return nil};if i.Type!=0{return ckCutErr("nonregular staged file: "+i.Path)};w,ok:=c.files[i.Path];if !ok||seen[i.Path]||w.size!=i.Size{return ckCutErr("staged file identity/size differs: "+i.Path)};seen[i.Path]=true;files=append(files,i);return nil});e!=nil{return e}
 if len(seen)!=len(c.files){return ckCutErr("staged file set incomplete")}
 buf:=make([]byte,128<<10)
 for _,i:=range files{
  f,close,e:=open(i.Path);if e!=nil{return e};h:=sha256.New()
  n,e:=io.CopyBuffer(h,io.NewSectionReader(f,0,i.Size),buf);ce:=close();if e!=nil||ce!=nil{return errors.Join(e,ce)}
  w:=c.files[i.Path];if n!=w.size||!bytes.Equal(h.Sum(nil),w.sum[:]){return ckCutErr("staged file digest differs: "+i.Path)}
 };return nil
}
func(c *ckCut) bound(r *FileTreeRoot)*CheckpointCutReceipt{out:=c.receipt;out.Tree=r.Tree;out.Generation=r.Gen;out.RootCommitment=fmt.Sprintf("%x",r.commit);return &out}
// CheckpointSaveCut validates the producer's exact file cut and publishes only
// after checking all staged native bytes. Existing CheckpointSave is unchanged.
func(s *Store) CheckpointSaveCut(dir,tree string,expect uint64,like []string,raw []byte)(CheckpointResult,error){
 cut,e:=parseCheckpointCut(raw);if e!=nil{return CheckpointResult{},e};return s.checkpointSaveIn(dir,tree,expect,like,false,true,cut)
}
// CheckpointVerifyCut verifies the supplied receipt against a pinned generation.
func(s *Store) CheckpointVerifyCut(tree string,gen uint64,raw []byte)(*CheckpointCutReceipt,error){
 cut,e:=parseCheckpointCut(raw);if e!=nil{return nil,e};r,e:=s.FileTreeOpenReader(tree,gen);if e!=nil{return nil,e};defer r.Close()
 if e=cut.verify(r.Walk,func(p string)(io.ReaderAt,func()error,error){f,e:=r.Open(p);return f,func()error{return nil},e});e!=nil{return nil,e};return cut.bound(r.root),nil
}
func runCheckpointCut(args []string,verify bool){
 f:=flag.NewFlagSet("checkpoint cut",flag.ExitOnError);dir:=f.String("store","./zeros3-data","offline store");gen:=f.Uint64("gen",0,"generation to verify");expect:=f.Uint64("expect",0,"expected save head");manifest:=f.String("manifest","","producer cut manifest JSON");maxManifest:=f.Int64("max-manifest-bytes",64<<20,"manifest byte budget");var like []string;f.Func("like","reference earlier tree generation (repeatable)",func(s string)error{like=append(like,s);return nil})
 av:=recordsArgs(f,args)
 die:=func(e error){if e!=nil{fmt.Fprintf(os.Stderr,"zeros3: %v\n",e);os.Exit(1)}}
 if *manifest==""||*maxManifest<=0||len(av)<1||verify&&len(av)!=1||!verify&&len(av)>2{die(ckCutErr("manifest and appropriate arguments required"))}
 in:=os.Stdin;if *manifest!="-"{var e error;in,e=os.Open(*manifest);die(e);defer in.Close()};raw,e:=readAllLimited(in,*maxManifest);die(e)
 die(func()error{lock,e:=acquireStoreLock(*dir,!verify);if e!=nil{return e};defer lock.release()
  if verify{if _,e=os.Stat(filepath.Join(*dir,"FORMAT.json"));e!=nil{return e};s,e:=OpenStoreShared(*dir);if e!=nil{return e};defer s.Close();p,e:=s.CheckpointVerifyCut(av[0],*gen,raw);if e!=nil{return e};return ckShow(os.Stdout,p)}
  s,e:=OpenStore(*dir);if e!=nil{return e};defer s.Close();tree:="";if len(av)==2{tree=av[1]};p,e:=s.CheckpointSaveCut(av[0],tree,*expect,like,raw);if e!=nil{return e};return ckShow(os.Stdout,p)
 }())
}
