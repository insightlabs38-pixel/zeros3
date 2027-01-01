
// The sketch is an explicitly local representation of a named receiver
// inventory. It is not a remote inventory or proof of actual retention.
const recordsSketchMagic = "ZRISK1\n"
type recordsSketchHeader struct {
 Version int `json:"version"`
 Inventory RecordsKnownInventory `json:"inventory"`
 Receipt string `json:"receipt_sha256"`
 Seed string `json:"seed"`
 Cells int `json:"cells"`
}
func rskBad(s string)error{return fmt.Errorf("%w: inventory sketch: %s",errRecords,s)}
type rskLast struct{tail [32]byte}
func(l *rskLast)Write(p []byte)(int,error){
 if len(p)>=32{copy(l.tail[:],p[len(p)-32:])}else{copy(l.tail[:],l.tail[len(p):]);copy(l.tail[32-len(p):],p)}
 return len(p),nil
}
func rskReceipt(v *RecordsKnownInventory)([32]byte,error){var l rskLast;e:=writeRecordsKnownInventory(&l,v);return l.tail,e}
func rskSet(v *RecordsKnownInventory)(map[rskTuple]bool,error){
 if e:=v.valid();e!=nil{return nil,e};a:=make(map[rskTuple]bool,len(v.Chunks))
 for _,c:=range v.Chunks{var x rskTuple;copy(x[:32],c.SHA[:]);binary.LittleEndian.PutUint64(x[32:],uint64(c.Length));a[x]=true};return a,nil
}
func rskExact(h recordsSketchHeader,m map[rskTuple]bool)(*RecordsKnownInventory,bool){
 if len(m)!=h.Inventory.Count{return nil,false}
 v:=h.Inventory;v.Chunks=make([]RecordsKnownChunk,0,len(m))
 for x:=range m{n:=binary.LittleEndian.Uint64(x[32:]);if n==0||n>math.MaxInt64{return nil,false};v.Chunks=append(v.Chunks,RecordsKnownChunk{[32]byte(x[:32]),int64(n)})}
 slices.SortFunc(v.Chunks,func(a,b RecordsKnownChunk)int{return bytes.Compare(a.SHA[:],b.SHA[:])})
 d,e:=rskReceipt(&v);if e!=nil||hex.EncodeToString(d[:])!=h.Receipt{return nil,false};return &v,true
}
// WriteRecordsInventorySketch writes a finite prefix of the deterministic
// rateless stream. Reusing seed and increasing cells extends the same coded
// sequence (the separately checked envelope declares its own final length).
func WriteRecordsInventorySketch(w io.Writer,v *RecordsKnownInventory,seed [32]byte,cells int)error{
 if w==nil||cells<1||uint64(cells)>=1<<31{return rskBad("cell budget")}
 a,e:=rskSet(v);if e!=nil{return e};d,e:=rskReceipt(v);if e!=nil{return e}
 h:=recordsSketchHeader{Version:1,Inventory:*v,Receipt:hex.EncodeToString(d[:]),Seed:hex.EncodeToString(seed[:]),Cells:cells}
 h.Inventory.Chunks=nil
 head,e:=json.Marshal(h);if e!=nil{return e}
 hash:=sha256.New()
 put:=func(b []byte)error{n,e:=w.Write(b);if e==nil&&n!=len(b){e=io.ErrShortWrite};if e==nil{hash.Write(b)};return e}
 if e=put([]byte(recordsSketchMagic));e!=nil{return e};if e=put(append(head,'\n'));e!=nil{return e}
 enc:=rskNewEncoder(seed[:],a,uint64(cells))
 for i:=0;i<cells;i++{if e=put(rskWire(enc.next(),uint64(len(a)),uint64(i)));e!=nil{return e}}
 d2:=hash.Sum(nil);n,e:=w.Write(d2);if e==nil&&n!=len(d2){e=io.ErrShortWrite};return e
}
// ReconcileRecordsInventorySketch may output the exact full receiver receipt
// only after its digest and the complete finite stream have both verified.
// Budgets are caller-controlled; no global store enumeration is performed.
func ReconcileRecordsInventorySketch(sender *RecordsKnownInventory,r io.Reader,maxCells,maxReceiver int)(*RecordsKnownInventory,error){
 if sender==nil||r==nil||maxCells<1||uint64(maxCells)>=1<<31||maxReceiver<0||maxReceiver>math.MaxInt-len(sender.Chunks){return nil,rskBad("invalid resource budgets")}
 a,e:=rskSet(sender);if e!=nil{return nil,e}
 b:=bufio.NewReader(r);hash:=sha256.New()
 magic:=make([]byte,len(recordsSketchMagic));if _,e=io.ReadFull(b,magic);e!=nil||string(magic)!=recordsSketchMagic{return nil,rskBad("magic")};hash.Write(magic)
 line,e:=b.ReadSlice('\n');if e!=nil{return nil,rskBad("header")};hash.Write(line)
 var h recordsSketchHeader
 if e=exactJSON(line[:len(line)-1],&h);e!=nil{return nil,e}
 canon,e:=json.Marshal(h);if e!=nil||!bytes.Equal(canon,line[:len(line)-1]){return nil,rskBad("noncanonical header")}
 if h.Version!=1||h.Cells<1||h.Cells>maxCells||h.Inventory.Version!=1||h.Inventory.Count<0||h.Inventory.Count>maxReceiver||h.Inventory.Generation==0{return nil,rskBad("header/budget")}
 if _,ok:=nsParseUUID(h.Inventory.ID);!ok{return nil,rskBad("receiver ID")}
 for _,x:=range []string{h.Seed,h.Receipt,h.Inventory.Commitment}{v,e:=decodeHexSHA256(x);if e!=nil||hex.EncodeToString(v[:])!=x{return nil,rskBad("noncanonical digest")}}
 key,_:=decodeHexSHA256(h.Seed)
 cap:=uint64(h.Cells);A:=rskNewEncoder(key[:],a,cap)
 cells:=make([]rskCell,0,min(h.Cells,4096));future:=map[int]rskCell{};plus,minus:=map[rskTuple]bool{},map[rskTuple]bool{}
 nz:=0;var candidate *RecordsKnownInventory
 if c,ok:=rskExact(h,a);ok{candidate=c}
 update:=func(i int,n int64,x rskTuple,h uint64){old:=cells[i].nonzero();cells[i].add(n,x,h);now:=cells[i].nonzero();if old!=now{if now{nz++}else{nz--}}}
 pure:=func(i int)(c rskCell,ok bool){c=cells[i];if c.n!=1&&c.n!=-1||rskCheck(key[:],c.x)!=c.h{return c,false};rskMappings(key[:],c.x,uint64(i)+1,func(j int){if j==i{ok=true}});return}
 for i:=0;i<h.Cells;i++{
  var enc [58]byte;p:=0
  for ;p<10;p++{v,e:=b.ReadByte();if e!=nil{return nil,rskBad("short count")};enc[p]=v;if v<128{p++;break}}
  if p==10&&enc[p-1]>=128{return nil,rskBad("count encoding")}
  if _,e=io.ReadFull(b,enc[p:p+48]);e!=nil{return nil,rskBad("short symbol")};hash.Write(enc[:p+48])
  c,ok:=rskUnwire(enc[:p+48],uint64(h.Inventory.Count),uint64(i));if !ok{return nil,rskBad("symbol")}
  q:=A.next();c.add(-q.n,q.x,q.h)
  if f,ok:=future[i];ok{c.add(f.n,f.x,f.h);delete(future,i)}
  cells=append(cells,c);if c.nonzero(){nz++}
  if candidate!=nil{if nz!=0{return nil,rskBad("inconsistent symbols after exact receipt")};continue}
  todo:=[]int{i}
  for at:=0;at<len(todo);at++{
   p,ok:=pure(todo[at]);if !ok{continue};x:=p.x
   if plus[x]||minus[x]||len(plus)+len(minus)>=len(a)+h.Inventory.Count{return nil,rskBad("inconsistent peel")}
   if p.n>0{plus[x]=true}else{minus[x]=true}
   rskMappings(key[:],x,cap,func(j int){if j<=i{update(j,-p.n,x,p.h);todo=append(todo,j)}else{f:=future[j];f.add(-p.n,x,p.h);future[j]=f}})
  }
  if nz==0{
   m:=make(map[rskTuple]bool,len(a));valid:=true
   for x:=range a{if !minus[x]{m[x]=true}}
   for x:=range minus{if !a[x]{valid=false}}
   for x:=range plus{if a[x]{valid=false};m[x]=true}
   if valid{if v,ok:=rskExact(h,m);ok{candidate=v}}
  }
 }
 var tail [32]byte;if _,e=io.ReadFull(b,tail[:]);e!=nil||!bytes.Equal(tail[:],hash.Sum(nil)){return nil,rskBad("stream seal")}
 if _,e=b.ReadByte();e!=io.EOF{return nil,rskBad("trailing bytes")}
 if candidate==nil||nz!=0{return nil,rskBad("insufficient sketch; supply more cells or full inventory")}
 return candidate,nil
}

// Operators exchange explicit local files; reconciliation writes the ordinary
// exact receipt, so the existing verified export has no probabilistic path.
func runRecordsSketch(args []string,reconcile bool){
 name:="inventory-sketch";if reconcile{name="inventory-reconcile"}
 f:=flag.NewFlagSet("records "+name,flag.ExitOnError)
 dir:=f.String("store","./zeros3-data","offline store")
 gen:=f.Uint64("gen",0,"selected local retained generation")
 out:=f.String("out","","new output file")
 cells:=f.Int("cells",0,"number of coded symbols")
 seed:=f.String("seed","","optional exact 32-byte hex session seed")
 sketch:=f.String("sketch","","receiver sketch input")
 maxCells:=f.Int("max-cells",1<<20,"maximum accepted coded symbols")
 maxReceiver:=f.Int("max-receiver",1<<24,"maximum accepted receiver entries")
 arg:=recordsArgs(f,args)
 if len(arg)!=1||*out==""||reconcile&&(*sketch==""||*cells!=0||*seed!="")||!reconcile&&(*cells<1||*sketch!=""){recordsFail(rskBad("invalid command arguments"))}
 recordsFail(func()error{
  if _,e:=os.Stat(filepath.Join(*dir,"FORMAT.json"));e!=nil{return e}
  lock,e:=acquireStoreLock(*dir,false);if e!=nil{return e};defer lock.release()
  s,e:=OpenStoreShared(*dir);if e!=nil{return e};defer s.Close()
  v,e:=s.RecordsInventory(arg[0],*gen);if e!=nil{return e}
  var key [32]byte
  if reconcile{
   in,e:=os.Open(*sketch);if e!=nil{return e};v,e=ReconcileRecordsInventorySketch(v,in,*maxCells,*maxReceiver);ce:=in.Close();if e!=nil||ce!=nil{return cmp.Or(e,ce)}
  }else if *seed!=""{
   key,e=decodeHexSHA256(*seed);if e!=nil{return e}
  }else{if _,e=cryptorand.Read(key[:]);e!=nil{return e}}
  w,e:=os.OpenFile(*out,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
  if reconcile{e=writeRecordsKnownInventory(w,v)}else{e=WriteRecordsInventorySketch(w,v,key,*cells)}
  if e==nil{e=w.Sync()};e=cmp.Or(e,w.Close());if e!=nil{_ = os.Remove(*out)};return e
 }())
}
