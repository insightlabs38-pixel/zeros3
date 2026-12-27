from pathlib import Path
d=Path(__file__).parent
base=Path('/tmp/zs-base223/zeros3.go').read_text()
s=base
def rep(a,b):
 global s
 if s.count(a)!=1:raise ValueError((a[:90],s.count(a)))
 s=s.replace(a,b)
rep('''	changing bool
}

// treePlace''','''	changing bool
 arrayExact bool // preserve producer inner encoded chunk boundaries
}

// treePlace''')
rep('''	memo map[string]*treeWork // files read by an earlier try, by host path

	chunks, sent, wire atomic.Int64''','''	memo map[string]*treeWork // files read by an earlier try, by host path
 arrayNodes map[string]*arrayNode
 arrayMeta map[string][32]byte
 arrayRoot string

	chunks, sent, wire atomic.Int64''')
rep('''	w.size, w.pieces, w.op.Data = m.size, m.pieces, m.op.Data
		return nil''','''	w.size, w.pieces, w.op.Data, w.arrayExact = m.size, m.pieces, m.op.Data, m.arrayExact
		return nil''')
rep('''	read := created || y.opt.Checksum || old.Size != fi.Size() || !old.Mtime.Equal(fi.ModTime())''','''	read := created || y.opt.Checksum || old.Size != fi.Size() || !old.Mtime.Equal(fi.ModTime())
 if y.far!=nil && y.far.arrayNodes!=nil && filepath.Base(host)==arrayMetaName {read=true}''')
rep('''	w.size = before.Size()
	if w.size <= ftInlineMax {''','''	w.size = before.Size()
 typed,metaRead,err:=d.arrayContent(w,f)
 if err!=nil{return err}
 if typed {
  // The exact descriptor vector is already prepared with native forced cuts.
 } else if w.size <= ftInlineMax {''')
rep('''	w.changing = !same(before, after) || !same(before, w.fi)
	d.mu.Lock()
	d.memo[w.host] = w''','''	w.changing = !same(before, after) || !same(before, w.fi)
 w.read+=metaRead
 if d.arrayNodes!=nil && w.changing{return fmt.Errorf("%w: %s changed while the array was read",errTreeHostChanged,w.host)}
	d.mu.Lock()
	d.memo[w.host] = w''')
rep('''	if op.Size = &w.size; len(w.pieces) == 0 {
		return fn(&op)
	}
	// Ranges that differ''','''	if op.Size = &w.size; len(w.pieces) == 0 {
		return fn(&op)
	}
 if w.arrayExact {
  // Force exact closed inner records even when an earlier generic import
  // used open or cross-inner CDC extents.
  op.Chunks=w.pieces
  return fn(&op)
 }
	// Ranges that differ''')
rep('''	Cache   string // directory for the maps of trees; "": none
}''','''	Cache   string // directory for the maps of trees; "": none
 Array bool // preserve understood Zarr inner shard boundaries
}''')
rep('''	t.st.open = map[uint64]*ftOpenFile{}
	d.begin(cfg.Workers)''','''	t.st.open = map[uint64]*ftOpenFile{}
 if cfg.Array {
  if err:=d.prepareArray(cfg.Dir);err!=nil{return false,err}
  clear(d.memo) // metadata/geometry may have changed between attempts
 }
	d.begin(cfg.Workers)''')
rep('''syncTreeTo(treeSyncConfig{Peer: cfg, Dir: arg[0], Tree: *treeFlag, Path: *pathFlag, Workers: *workers})''','''syncTreeTo(treeSyncConfig{Peer: cfg, Dir: arg[0], Tree: *treeFlag, Path: *pathFlag, Workers: *workers, Array:true,Expect:*expect,Keep:*keep})''')
rep('''func arrayShardCuts(a *arrayNode, c []int64, b []byte) []int64 {
	sh := a.chain.ab.shard''','''func arrayShardCuts(a *arrayNode, c []int64, b []byte) []int64 {
 return arrayShardCutsSource(a,c,arrayBytes(b))
}
func arrayShardCutsSource(a *arrayNode,c []int64,src arraySrc)[]int64{
	sh := a.chain.ab.shard''')
rep('''ix, err := a.readShardIndex(arrayBytes(b), sh, per, &st)''','''ix, err := a.readShardIndex(src, sh, per, &st)''')
rep('''cuts = append(cuts, int64(len(b))-isz)''','''cuts = append(cuts, src.size()-isz)''')
rep('''ix[j] > uint64(len(b)) || ix[j+1] > uint64(len(b))-ix[j]''','''ix[j] > uint64(src.size()) || ix[j+1] > uint64(src.size())-ix[j]''')
helper='''// arraySyncSource reads the small native shard index without materializing the shard.
type arraySyncSource struct{f *os.File;n,read int64}
func(x *arraySyncSource)size()int64{return x.n}
func(x *arraySyncSource)readAt(off,n int64)([]byte,error){
 if off<0||n<0||off>x.n||n>x.n-off{return nil,arrayErr("host shard span")}
 b:=make([]byte,n);k,e:=x.f.ReadAt(b,off);x.read+=int64(k);return b,e
}

// prepareArray records the exact metadata from which forced cuts follow.
func(d *treeSend)prepareArray(dir string)error{
 root,e:=filepath.Abs(dir);if e!=nil{return e}
 d.arrayRoot=root;d.arrayNodes=map[string]*arrayNode{};d.arrayMeta=map[string][32]byte{}
 return arrayWalkHost(root,func(rel string)error{
  if path.Base(rel)!=arrayMetaName{return nil}
  b,e:=readHostFile(root,rel);if e!=nil{return e}
  n,e:=parseArrayNode(path.Dir(rel),b);if e!=nil{return e}
  d.arrayNodes[filepath.Join(root,filepath.FromSlash(path.Dir(rel)))]=n
  d.arrayMeta[filepath.Join(root,filepath.FromSlash(rel))]=sha256.Sum256(b)
  return nil
 })
}

// For understood sharded arrays, use the same forced cuts as native stopped
// import. One reusable CDC window, with stable bytes handed to async sender.
func(d *treeSend)arrayContent(w *treeWork,f *os.File)(bool,int64,error){
 if d.arrayNodes==nil{return false,0,nil}
 host,e:=filepath.Abs(w.host);if e!=nil{return false,0,e}
 if want,ok:=d.arrayMeta[host];ok {
  h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,w.size));if e!=nil{return false,n,e}
  if n!=w.size||[32]byte(h.Sum(nil))!=want{return false,n,fmt.Errorf("%w: array metadata %s changed",errTreeHostChanged,w.host)}
  return false,n,nil
 }
 var n *arrayNode;var cell []int64
 for parent:=filepath.Dir(host);;parent=filepath.Dir(parent){
  if a:=d.arrayNodes[parent];a!=nil&&!a.group{
   if a.opaque==""&&a.chain.ab.shard!=nil{rel,e:=filepath.Rel(parent,host);if e!=nil{return false,0,e};if c,ok:=a.cellOf(filepath.ToSlash(rel));ok{n,cell=a,c}}
   break
  }
  if parent==d.arrayRoot||parent==filepath.Dir(parent){break}
 }
 if n==nil{return false,0,nil}
 src:=&arraySyncSource{f:f,n:w.size};cuts:=arrayShardCutsSource(n,cell,src)
 if cuts==nil{return false,src.read,nil}
 var out []FileTreePiece;at:=int64(0);buf:=make([]byte,cdcMaxChunkSize)
 ends:=append(slices.Clone(cuts),w.size)
 for _,end:=range ends{
  if end<=at||end>w.size{continue}
  r:=io.NewSectionReader(f,at,end-at);valid:=0
  for at<end{
   if err:=context.Cause(d.ctx);err!=nil{return false,src.read,err}
   want:=int(min(end-at,int64(len(buf))));if valid<want{if _,err:=io.ReadFull(r,buf[valid:want]);err!=nil{return false,src.read,err}}
   size:=findCDCBoundary(buf[:want]);p:=buf[:size:size]
   if volIsZero(p){if k:=len(out);k>0&&out[k-1].SHA256==""{out[k-1].Length+=int64(size)}else{out=append(out,FileTreePiece{Length:int64(size)})}}else{
    sum:=sha256.Sum256(p)
    d.add(treeChunk{sum,bytes.Clone(p)},treePlace{w.host,at,size})
    out=append(out,FileTreePiece{SHA256:hex.EncodeToString(sum[:]),Length:int64(size)})
   }
   valid=copy(buf,buf[size:want]);at+=int64(size)
  }
 }
 w.pieces,w.arrayExact,w.read=out,true,w.size
 return true,src.read,nil
}

'''
i=s.index('// ArrayImportFrom makes the objects')
s=s[:i]+helper+s[i:]
(d/'modified.go').write_text(s)
