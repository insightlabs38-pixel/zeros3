const recordsSketchAppendMagic = "ZRIX1\n"
type recordsSketchAppendHeader struct {
 Version int `json:"version"`
 Base string `json:"base_sha256"`
 Target string `json:"target_sha256"`
 Cells int `json:"cells"`
}
// A checked, bounded ordinary sketch stream. Hash covers magic, header and
// coded cells; after exact EOF/seal its sum is the full-envelope SHA-256.
type recordsSketchInput struct { b *bufio.Reader; h recordsSketchHeader; seal hash.Hash }
func sketchCanonicalDigest(s string)bool{v,e:=decodeHexSHA256(s);return e==nil&&hex.EncodeToString(v[:])==s}
func sketchInput(r io.Reader,maxCells,maxReceiver int)(*recordsSketchInput,error){
 if r==nil||maxCells<1||uint64(maxCells)>=1<<31||maxReceiver<0{return nil,rskBad("invalid appendix budgets")}
 b:=bufio.NewReader(r);h:=sha256.New();magic:=make([]byte,len(recordsSketchMagic));if _,e:=io.ReadFull(b,magic);e!=nil||string(magic)!=recordsSketchMagic{return nil,rskBad("ordinary sketch magic")};h.Write(magic)
 line,e:=b.ReadSlice('\n');if e!=nil{return nil,rskBad("ordinary sketch header")};h.Write(line);var x recordsSketchHeader;if e=exactJSON(line[:len(line)-1],&x);e!=nil{return nil,e};raw,e:=json.Marshal(x);if e!=nil||!bytes.Equal(raw,line[:len(line)-1])||x.Version!=1||x.Cells<1||x.Cells>maxCells||x.Inventory.Version!=1||x.Inventory.Generation==0||x.Inventory.Count<0||x.Inventory.Count>maxReceiver{return nil,rskBad("ordinary sketch header or budget")};if _,ok:=nsParseUUID(x.Inventory.ID);!ok||!sketchCanonicalDigest(x.Inventory.Commitment)||!sketchCanonicalDigest(x.Seed)||!sketchCanonicalDigest(x.Receipt){return nil,rskBad("ordinary sketch identity")}
 return &recordsSketchInput{b,x,h},nil
}
func sketchCell(b *bufio.Reader,h hash.Hash,count,index int,buf *[58]byte)([]byte,error){
 n:=0;for ;n<binary.MaxVarintLen64;n++{v,e:=b.ReadByte();if e!=nil{return nil,rskBad("short appendix count")};buf[n]=v;if v<128{n++;break}}
 if n==binary.MaxVarintLen64&&buf[n-1]>=128{return nil,rskBad("appendix count encoding")};if _,e:=io.ReadFull(b,buf[n:n+48]);e!=nil{return nil,rskBad("short appendix symbol")};raw:=buf[:n+48];if _,ok:=rskUnwire(raw,uint64(count),uint64(index));!ok{return nil,rskBad("appendix symbol")};h.Write(raw);return raw,nil
}
func sketchFinish(b *bufio.Reader,h hash.Hash)(string,error){
 var tail [32]byte;if _,e:=io.ReadFull(b,tail[:]);e!=nil||!bytes.Equal(tail[:],h.Sum(nil)){return "",rskBad("appendix stream seal")};if _,e:=b.ReadByte();e!=io.EOF{return "",rskBad("appendix trailing bytes")};h.Write(tail[:]);return hex.EncodeToString(h.Sum(nil)),nil
}
func sketchPut(w io.Writer,b []byte)error{n,e:=w.Write(b);if e==nil&&n!=len(b){e=io.ErrShortWrite};return e}
func sketchHeader(w io.Writer,magic string,h any)error{b,e:=json.Marshal(h);if e!=nil{return e};if e=sketchPut(w,[]byte(magic));e!=nil{return e};return sketchPut(w,append(b,'\n'))}
// WriteRecordsInventorySketchSuffix writes only new symbols, bound to the exact
// complete older and longer ordinary envelopes. It verifies both streams and
// spools the suffix before touching w. No store lookup or remote exchange.
func WriteRecordsInventorySketchSuffix(w io.Writer,base,target io.Reader,maxCells,maxReceiver int)(err error){
 if w==nil{return rskBad("nil appendix output")};a,e:=sketchInput(base,maxCells,maxReceiver);if e!=nil{return e};b,e:=sketchInput(target,maxCells,maxReceiver);if e!=nil{return e};if b.h.Cells<=a.h.Cells{return rskBad("appendix target must extend base")};x,y:=a.h,b.h;x.Cells=0;y.Cells=0;xa,_:=json.Marshal(x);ya,_:=json.Marshal(y);if !bytes.Equal(xa,ya){return rskBad("appendix identity differs")}
 spool,e:=os.CreateTemp("","zs-inventory-suffix-*");if e!=nil{return e};defer func(){err=errors.Join(err,spool.Close(),os.Remove(spool.Name()))}()
 var ab,bb [58]byte;for i:=0;i<b.h.Cells;i++{v,e:=sketchCell(b.b,b.seal,b.h.Inventory.Count,i,&bb);if e!=nil{return e};if i<a.h.Cells{u,e:=sketchCell(a.b,a.seal,a.h.Inventory.Count,i,&ab);if e!=nil{return e};if !bytes.Equal(u,v){return rskBad("appendix prefix differs")}}else if e=sketchPut(spool,v);e!=nil{return e}}
 baseSHA,e:=sketchFinish(a.b,a.seal);if e!=nil{return e};targetSHA,e:=sketchFinish(b.b,b.seal);if e!=nil{return e};if _,e=spool.Seek(0,io.SeekStart);e!=nil{return e};h:=sha256.New();out:=io.MultiWriter(w,h);if e=sketchHeader(out,recordsSketchAppendMagic,recordsSketchAppendHeader{1,baseSHA,targetSHA,b.h.Cells});e!=nil{return e};if _,e=io.Copy(out,spool);e!=nil{return e};return sketchPut(w,h.Sum(nil))
}
// AppendRecordsInventorySketchSuffix verifies an exact source prefix and its
// appendix, reproduces the unmodified ordinary envelope, and only then writes
// it to w. The caller still reconciles that ordinary receiver receipt.
func AppendRecordsInventorySketchSuffix(w io.Writer,base,extension io.Reader,maxCells,maxReceiver int)(err error){
 if w==nil||extension==nil{return rskBad("nil appendix input or output")};a,e:=sketchInput(base,maxCells,maxReceiver);if e!=nil{return e};b:=bufio.NewReader(extension);eh:=sha256.New();magic:=make([]byte,len(recordsSketchAppendMagic));if _,e=io.ReadFull(b,magic);e!=nil||string(magic)!=recordsSketchAppendMagic{return rskBad("appendix magic")};eh.Write(magic);line,e:=b.ReadSlice('\n');if e!=nil{return rskBad("appendix header")};eh.Write(line);var h recordsSketchAppendHeader;if e=exactJSON(line[:len(line)-1],&h);e!=nil{return e};raw,_:=json.Marshal(h);if !bytes.Equal(raw,line[:len(line)-1])||h.Version!=1||h.Cells<=a.h.Cells||h.Cells>maxCells||!sketchCanonicalDigest(h.Base)||!sketchCanonicalDigest(h.Target){return rskBad("appendix header or budget")}
 spool,e:=os.CreateTemp("","zs-inventory-append-*");if e!=nil{return e};defer func(){err=errors.Join(err,spool.Close(),os.Remove(spool.Name()))}();th:=sha256.New();target:=io.MultiWriter(spool,th);t:=a.h;t.Cells=h.Cells;if e=sketchHeader(target,recordsSketchMagic,t);e!=nil{return e};var buf [58]byte
 for i:=0;i<a.h.Cells;i++{v,e:=sketchCell(a.b,a.seal,a.h.Inventory.Count,i,&buf);if e!=nil{return e};if e=sketchPut(target,v);e!=nil{return e}}
 baseSHA,e:=sketchFinish(a.b,a.seal);if e!=nil{return e};if baseSHA!=h.Base{return rskBad("appendix base digest")}
 for i:=a.h.Cells;i<h.Cells;i++{v,e:=sketchCell(b,eh,a.h.Inventory.Count,i,&buf);if e!=nil{return e};if e=sketchPut(target,v);e!=nil{return e}}
 if _,e=sketchFinish(b,eh);e!=nil{return e};if e=sketchPut(target,th.Sum(nil));e!=nil{return e};if hex.EncodeToString(th.Sum(nil))!=h.Target{return rskBad("appendix target digest")};if _,e=spool.Seek(0,io.SeekStart);e!=nil{return e};_,e=io.Copy(w,spool);return e
}
func runRecordsSketchAppend(args []string,appendMode bool){
 name:="inventory-suffix";if appendMode{name="inventory-append"};f:=flag.NewFlagSet("records "+name,flag.ExitOnError);base:=f.String("base","","exact prior finite sketch file");target:=f.String("target","","longer ordinary sketch file");suffix:=f.String("suffix","","appendix file");out:=f.String("out","","new output file");maxCells:=f.Int("max-cells",1<<20,"maximum accepted target symbols");maxReceiver:=f.Int("max-receiver",1<<24,"maximum receiver entries");f.Parse(args);if f.NArg()!=0||*base==""||*out==""||appendMode&&(*suffix==""||*target!="")||!appendMode&&(*target==""||*suffix!=""){recordsFail(rskBad("invalid appendix command arguments"))}
 recordsFail(func()error{a,e:=os.Open(*base);if e!=nil{return e};defer a.Close();p:=*target;if appendMode{p=*suffix};b,e:=os.Open(p);if e!=nil{return e};defer b.Close();w,e:=os.OpenFile(*out,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e};if appendMode{e=AppendRecordsInventorySketchSuffix(w,a,b,*maxCells,*maxReceiver)}else{e=WriteRecordsInventorySketchSuffix(w,a,b,*maxCells,*maxReceiver)};if e==nil{e=w.Sync()};e=errors.Join(e,w.Close());if e!=nil{e=errors.Join(e,os.Remove(*out))};return e}())
}
