
const archiveCompactRecords = "records-catalog-tree-v1"

// The same canonical boundary and node encoder, drained level by level. Only
// the unfinished node and one potential final child of each level are live.
type archRecLayer struct { pending *ftEnt; builder *ftBuilder }
type archRecCascade struct {
 leaf ftBuilder
 layers []*archRecLayer
 emitted, unary [ftMaxLevel+1]volRef
 write func(volRef, []byte) error
}
func newArchRecCascade(write func(volRef, []byte) error) *archRecCascade {
 c:=&archRecCascade{write:write}; c.leaf=ftBuilder{kind:recMap,emit:c.emit};return c
}
func(c *archRecCascade) emit(ref volRef,n *ftNode,b []byte) error {
 c.emitted[ref.level]=ref;c.unary[ref.level]=volRef{}
 if len(n.kids)==1 {c.unary[ref.level]=n.kids[0]}
 if c.write!=nil {return c.write(ref,b)};return nil
}
func(c *archRecCascade) drain(b *ftBuilder) error {
 for _,e:=range b.out { if err:=c.forward(b.level+1,e);err!=nil{return err} };clear(b.out);b.out=b.out[:0];return nil
}
func(c *archRecCascade) forward(level int,e ftEnt) error {
 if level>ftMaxLevel+1{return archErr("catalog tree depth")}
 for len(c.layers)<level{c.layers=append(c.layers,&archRecLayer{})}
 q:=c.layers[level-1]
 if q.pending==nil && q.builder==nil {q.pending=&e;return nil}
 if q.builder==nil {
  if level>ftMaxLevel{return archErr("catalog tree depth")}
  q.builder=&ftBuilder{kind:recMap,level:level,emit:c.emit}
  if err:=q.builder.add(*q.pending);err!=nil{return err};q.pending=nil
  if err:=c.drain(q.builder);err!=nil{return err}
 }
 if err:=q.builder.add(e);err!=nil{return err};return c.drain(q.builder)
}
func(c *archRecCascade) add(k string,b []byte) error {
 if err:=c.leaf.add(ftEnt{key:k,val:b});err!=nil{return err};return c.drain(&c.leaf)
}
func(c *archRecCascade) finish()(volRef,error){
 if err:=c.leaf.flush();err!=nil{return volRef{},err}
 if err:=c.drain(&c.leaf);err!=nil{return volRef{},err}
 for i:=0;i<len(c.layers);i++{
  q:=c.layers[i];if q.builder==nil{
   if q.pending==nil{return volRef{},archErr("catalog missing level")}
   top:=q.pending.kid
   for top.level>0 && c.emitted[top.level]==top && c.unary[top.level].n!=0{top=c.unary[top.level]}
   return top,nil
  }
  if err:=q.builder.flush();err!=nil{return volRef{},err}
  if err:=c.drain(q.builder);err!=nil{return volRef{},err}
 }
 return volRef{},nil
}
type archiveDerivedSpan struct { off int64; n uint32 }
type archiveDerivedNodes struct { f *os.File; spans map[[32]byte]archiveDerivedSpan; at int64 }
func newArchiveDerivedNodes()(*archiveDerivedNodes,error){
 f,e:=os.CreateTemp("","zeros3-archive-derived-*");if e!=nil{return nil,e};return &archiveDerivedNodes{f:f,spans:map[[32]byte]archiveDerivedSpan{}},nil
}
func(d *archiveDerivedNodes) close(){ d.f.Close();os.Remove(d.f.Name()) }
func(d *archiveDerivedNodes) put(ref volRef,b []byte)error{
 if n,ok:=d.spans[ref.sum];ok{if n.n!=ref.n{return archErr("derived node length")};return nil}
 if int64(len(b))>math.MaxInt64-d.at{return archErr("derived node size")}
 n,e:=d.f.WriteAt(b,d.at);if e!=nil{return e};if n!=len(b){return io.ErrShortWrite}
 d.spans[ref.sum]=archiveDerivedSpan{d.at,ref.n};d.at+=int64(n);return nil
}
func(d *archiveDerivedNodes) read(sum [32]byte)([]byte,bool,error){
 sp,ok:=d.spans[sum];if !ok{return nil,false,nil};b:=make([]byte,sp.n)
 if _,e:=d.f.ReadAt(b,sp.off);e!=nil{return nil,true,e}
 if sha256.Sum256(b)!=sum{return nil,true,archErr("derived node digest")};return b,true,nil
}
// Decode just the exact catalogue representation if eligible. Native root hash
// binds all reconstructed map bytes; content chunks remain physically indexed.
func(v *bundleView) rebuildCompact(a *archiveFile,ar archiveRoot,r *RecordsRoot)error{
 if ar.Line!=0 || ar.Lines==0 || ar.Lines-1!=uint64(r.Records) || ar.Keys!=r.Records || ar.Bytes!=r.KeyBytes+r.ValueBytes {return archErr("compact records catalogue geometry")}
 if v.derived==nil{var e error;v.derived,e=newArchiveDerivedNodes();if e!=nil{return e}}
 c:=newArchRecCascade(v.derived.put);var prev string;var kb,vb int64
 for i:=uint64(1); i<ar.Lines; i++{
  b,e:=a.line(i);if e!=nil{return e}
  var l struct{T string `json:"t"`;Key string `json:"k"`;Key64 []byte `json:"k64"`;Size int64 `json:"size"`;SHA string `json:"sha256"`;Text string `json:"v"`;Data []byte `json:"data"`;Map [][]int64 `json:"x"`}
  if e=exactJSON(b,&l);e!=nil{return e}
  if l.T!="rec" || l.Size<0{return archErr("compact record line")}
  k:=l.Key;if l.Key64!=nil{if k!="" || utf8.Valid(l.Key64){return archErr("compact key encoding")};k=string(l.Key64)}
  if e=recKeyOK(k);e!=nil{return e};if i>1 && k<=prev{return archErr("compact key order")};prev=k
  want,e:=decodeHexSHA256(l.SHA);if e!=nil{return e};var val recVal
  if l.Map==nil{if l.Data!=nil {if l.Text!="" || utf8.Valid(l.Data){return archErr("compact inline encoding")};val.inline=l.Data}else{val.inline=[]byte(l.Text)}
  }else{
   if l.Data!=nil || l.Text!="" || l.Size==0{return archErr("compact chunked value")}
   val=recVal{sha:want,size:l.Size,chunks:[]chunkSum{}}
   var off int64;h:=sha256.New()
   for _,x:=range l.Map{
    if len(x)!=4 || x[0]!=off || x[1]<=0 || x[1]>l.Size-off || x[2]<0 || x[3]!=0{return archErr("compact chunk map")}
    for rec,left:=x[2],x[1];left>0;rec++{
     if rec>=int64(a.content){return archErr("compact content record")}
     n:=int64(a.recLen(int(rec)));if n<=0 || n>left{return archErr("compact chunk bounds")}
     data,e:=a.record(int(rec));if e!=nil{return e};if int64(len(data))!=n{return archErr("compact chunk length")};h.Write(data)
     val.chunks=append(val.chunks,chunkSum{[32]byte(a.rec(int(rec))),n});left-=n;off+=n
    }
   }
   if off!=l.Size || !bytes.Equal(h.Sum(nil),want[:]){return archErr("compact chunked digest")}
  }
  if val.length()!=l.Size || val.sum()!=want || int64(len(k))>math.MaxInt64-kb || l.Size>math.MaxInt64-vb{return archErr("compact record identity")}
  kb+=int64(len(k));vb+=l.Size;raw:=val.encode();if _,e:=recDecode(raw);e!=nil{return e}
  if e:=c.add(k,raw);e!=nil{return e}
 }
 tree,e:=c.finish();if e!=nil{return e}
 if tree!=r.tree || kb!=r.KeyBytes || vb!=r.ValueBytes{return archErr("compact reconstructed root mismatch")}
 return nil
}
