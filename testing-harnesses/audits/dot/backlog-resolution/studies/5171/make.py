from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='7c384b52bbbc49550602dde879e97b9899482a2f'
s=b.decode()
a=s.index('type RecordsExportStats struct {');z=s.index('\n}',a)+2
x=s[a:z];assert 'ChunkBytes int64' in x
x=x.replace('\n}', '\n KnownChunks int `json:"known_chunks,omitempty"`\n KnownBytes int64 `json:"known_bytes,omitempty"`\n}')
s=s[:a]+x+s[z:]
a=s.index('// RecordsExport writes the generations');z=s.index('func (s *Store) RecordsExport(',a)
defs=r'''// RecordsKnownInventory is a receipt for content named by one explicit local
// records root. The entries are strictly ascending by digest. The receipt is
// neither a global store inventory nor an authorization/presence API.
type RecordsKnownChunk struct {
 SHA [32]byte
 Length int64
}
type RecordsKnownInventory struct {
 Version int `json:"version"`
 ID string `json:"id"`
 Generation uint64 `json:"generation"`
 Commitment string `json:"commitment"`
 Count int `json:"count"`
 Chunks []RecordsKnownChunk `json:"-"`
}
const recordsKnownMagic = "ZRCI1\n"

func (v *RecordsKnownInventory) valid() error {
 if v==nil || v.Version!=1 || v.Generation==0 || v.Count!=len(v.Chunks) || v.Count<0 {return fmt.Errorf("%w: invalid known inventory header",errRecords)}
 if _,ok:=nsParseUUID(v.ID);!ok{return fmt.Errorf("%w: invalid inventory root ID",errRecords)}
 if d,err:=decodeHexSHA256(v.Commitment);err!=nil||hex.EncodeToString(d[:])!=v.Commitment{return fmt.Errorf("%w: invalid inventory root commitment",errRecords)}
 for i,x:=range v.Chunks{if x.Length<=0||i>0&&bytes.Compare(v.Chunks[i-1].SHA[:],x.SHA[:])>=0{return fmt.Errorf("%w: invalid inventory chunk order or length",errRecords)}}
 return nil
}

// RecordsInventory verifies the content components of a selected retained local
// collection root. It never enumerates another root's or the store's global CAS.
func(s *Store) RecordsInventory(id string,gen uint64)(*RecordsKnownInventory,error){
 rd,err:=s.RecordsOpen(id,gen);if err!=nil{return nil,err};defer rd.Close()
 defer s.beginRead()()
 v:=&RecordsKnownInventory{Version:1,ID:rd.root.ID,Generation:rd.root.Gen,Commitment:hex.EncodeToString(rd.root.commit[:])}
 if err=s.recNames(rd.root.tree,map[[32]byte]bool{},true,true,func(kind byte,sum [32]byte,b []byte){
  if kind==recExChunk {v.Chunks=append(v.Chunks,RecordsKnownChunk{sum,int64(len(b))})}
 });err!=nil{return nil,err}
 slices.SortFunc(v.Chunks,func(a,b RecordsKnownChunk)int{return bytes.Compare(a.SHA[:],b.SHA[:])})
 v.Count=len(v.Chunks);return v,v.valid()
}

func writeRecordsKnownInventory(w io.Writer,v *RecordsKnownInventory) error {
 if err:=v.valid();err!=nil{return err}
 h:=sha256.New()
 put:=func(b []byte)error{n,e:=w.Write(b);if e==nil&&n!=len(b){e=io.ErrShortWrite};if e==nil{h.Write(b)};return e}
 head,e:=json.Marshal(v);if e!=nil{return e}
 if e=put([]byte(recordsKnownMagic));e!=nil{return e}
 if e=put(append(head,'\n'));e!=nil{return e}
 var row [40]byte
 for _,c:=range v.Chunks{copy(row[:32],c.SHA[:]);binary.LittleEndian.PutUint64(row[32:],uint64(c.Length));if e=put(row[:]);e!=nil{return e}}
 trailer:=h.Sum(nil);n,e:=w.Write(trailer);if e==nil&&n!=len(trailer){e=io.ErrShortWrite};return e
}

func readRecordsKnownInventory(r io.Reader)(*RecordsKnownInventory,error){
 br:=bufio.NewReader(r);h:=sha256.New()
 bad:=func(why string)(*RecordsKnownInventory,error){return nil,fmt.Errorf("%w: known inventory: %s",errRecords,why)}
 magic:=make([]byte,len(recordsKnownMagic));if _,e:=io.ReadFull(br,magic);e!=nil||string(magic)!=recordsKnownMagic{return bad("magic")};h.Write(magic)
 // Only the fixed version, UUID, generation, commitment and count occur here.
 head,e:=br.ReadSlice('\n');if e!=nil{return bad("header")};h.Write(head)
 var v RecordsKnownInventory
 if e=exactJSON(head[:len(head)-1],&v);e!=nil||v.Version!=1||v.Count<0||v.Generation==0{return bad("header fields")}
 canon,e:=json.Marshal(&v);if e!=nil||!bytes.Equal(canon,head[:len(head)-1]){return bad("noncanonical header")}
 if _,ok:=nsParseUUID(v.ID);!ok{return bad("root ID")}
 if _,e=decodeHexSHA256(v.Commitment);e!=nil{return bad("root commitment")}
 var row [40]byte
 for i:=0;i<v.Count;i++{if _,e=io.ReadFull(br,row[:]);e!=nil{return bad("short entries")};h.Write(row[:])
  length:=binary.LittleEndian.Uint64(row[32:]);if length==0||length>math.MaxInt64{return bad("length")}
  c:=RecordsKnownChunk{SHA:[32]byte(row[:32]),Length:int64(length)}
  if i>0&&bytes.Compare(v.Chunks[i-1].SHA[:],c.SHA[:])>=0{return bad("entry ordering")}
  // Do not preallocate from an untrusted claimed count.
  v.Chunks=append(v.Chunks,c)
 }
 var digest [32]byte;if _,e=io.ReadFull(br,digest[:]);e!=nil||!bytes.Equal(digest[:],h.Sum(nil)){return bad("checksum")}
 if _,e=br.ReadByte();e!=io.EOF{return bad("trailing bytes")}
 return &v,v.valid()
}

'''
s=s[:a]+defs+s[a:]
old='_, x.err = x.w.Write(b)\n\tx.n += int64(len(b))'
assert s.count(old)==1
s=s.replace(old,'n, err := x.w.Write(b)\n\tx.n += int64(n)\n\tif err == nil && n != len(b) { err = io.ErrShortWrite }\n\tx.err = err')
old='func (s *Store) RecordsExport(w io.Writer, id string, base, gen uint64) (*RecordsExportStats, error) {'
assert s.count(old)==1
new=old+'''
 return s.recordsExportKnown(w,id,base,gen,nil)
}

// RecordsExportKnown omits only explicitly declared matching receiver chunks
// from an otherwise ordinary export; source components are still verified.
// The ordinary importer verifies availability and identity at the receiver.
// This method is not wired to a signed service or presence inquiry.
func(s *Store) RecordsExportKnown(w io.Writer,id string,base,gen uint64,known *RecordsKnownInventory)(*RecordsExportStats,error){
 if known==nil{return s.RecordsExport(w,id,base,gen)}
 if err:=known.valid();err!=nil{return nil,err}
 return s.recordsExportKnown(w,id,base,gen,known.Chunks)
}

func(s *Store) recordsExportKnown(w io.Writer,id string,base,gen uint64,known []RecordsKnownChunk)(*RecordsExportStats,error){'''
s=s.replace(old,new)
a=s.index('func(s *Store) recordsExportKnown');z=s.index('\n// recNames',a)
part=s[a:z]
needle='emit := func(kind byte, sum [32]byte, b []byte) {\n\t\tx.entry(kind, sum, b)'
assert part.count(needle)==1
part=part.replace(needle,'''emit := func(kind byte, sum [32]byte, b []byte) {
        if kind==recExChunk && len(known)>0{
            i,ok:=slices.BinarySearchFunc(known,RecordsKnownChunk{SHA:sum},func(a,b RecordsKnownChunk)int{return bytes.Compare(a.SHA[:],b.SHA[:])})
            if ok&&known[i].Length==int64(len(b)){st.KnownChunks++;st.KnownBytes+=int64(len(b));return}
        }
        x.entry(kind, sum, b)''')
s=s[:a]+part+s[z:]
# Local CLI: separate inventory flagset with no online tokens; ordinary export
# optional receipt is accepted only on the explicit offline path.
a=s.index('func runRecords(args []string)')
z=s.index('\nfunc recordsCaller(',a)
part=s[a:z]
needle='if cmd == "index" {';assert part.count(needle)==1
part=part.replace(needle,'if cmd=="inventory"{runRecordsInventory(args[1:]);return}\n '+needle)
needle='out := f.String("out", "", "export: write the file here")';assert part.count(needle)==1
part=part.replace(needle,needle+'\n knownFile:=f.String("known-inventory","","export, offline only: explicit local receiver inventory receipt")')
needle='q := url.Values{}';assert part.count(needle)==1
part=part.replace(needle,'''var knownInventory *RecordsKnownInventory
    if *knownFile!=""{
        if _,remote:=online();remote||cmd!="export"{recordsFail(fmt.Errorf("records: known inventory is only for offline export"))}
        in,err:=os.Open(*knownFile);recordsFail(err);knownInventory,err=readRecordsKnownInventory(in);closeErr:=in.Close();recordsFail(cmp.Or(err,closeErr))
    }
    '''+needle)
needle='_, err := s.RecordsExport(w, arg[0], base, *gen)';assert part.count(needle)==1
part=part.replace(needle,'''if knownInventory!=nil{_,err:=s.RecordsExportKnown(w,arg[0],base,*gen,knownInventory);return err}
            _, err := s.RecordsExport(w, arg[0], base, *gen)''')
s=s[:a]+part+s[z:]
a=s.index('func runRecords(args []string)')
helper=r'''func runRecordsInventory(args []string) {
 f:=flag.NewFlagSet("records inventory",flag.ExitOnError)
 dir:=f.String("store","./zeros3-data","path to an offline store")
 gen:=f.Uint64("gen",0,"generation (0: head)")
 out:=f.String("out","","write inventory receipt here")
 arg:=recordsArgs(f,args)
 if len(arg)!=1||*out==""{fmt.Fprintln(os.Stderr,"zeros3: records inventory ID -store DIR -out FILE [-gen N]");os.Exit(2)}
 recordsFail(func()error{
  if _,e:=os.Stat(filepath.Join(*dir,"FORMAT.json"));e!=nil{return e}
  lock,e:=acquireStoreLock(*dir,false);if e!=nil{return e};defer lock.release()
  s,e:=OpenStoreShared(*dir);if e!=nil{return e};defer s.Close()
  v,e:=s.RecordsInventory(arg[0],*gen);if e!=nil{return e}
  w,e:=os.OpenFile(*out,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
  e=writeRecordsKnownInventory(w,v);if e==nil{e=w.Sync()};e=cmp.Or(e,w.Close());if e!=nil{_ = os.Remove(*out)};return e
 }())
}

'''
s=s[:a]+helper+s[a:]
s=s.replace('export ID -out FILE [-base N] [-gen N]   the generations after N up to -gen as one file','export ID -out FILE [-base N] [-gen N] [-known-inventory FILE]   the generations after N up to -gen; known inventory is offline only\n  inventory ID -out FILE [-gen N]            verified components of one retained local root (offline)')
Path(sys.argv[2]).write_text(s)
