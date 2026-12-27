from pathlib import Path
p=Path(__file__).parent
s=Path('/tmp/zs-base215/zeros3.go').read_text()
# Generic native root fan-out helper, preserving original single path.
anchor='func volBundleFooter(stored, raw, packed int64) []byte {'
assert s.count(anchor)==1
helper='''// rootBundleFanTarget describes one ordinary output in a shared producer.
type rootBundleFanTarget struct {
    base uint64
    commit [32]byte
    plan []bundleChunkDesc
    w io.Writer
}
type rootBundleFanResult struct {chunks,chunkBytes,written int64}
type rootFanCursor struct{target,pos int;desc bundleChunkDesc}
type rootFanHeap []rootFanCursor
func(h rootFanHeap)Len()int{return len(h)}
func(h rootFanHeap)Less(i,j int)bool{a,b:=h[i],h[j];if c:=bytes.Compare(a.desc.sha[:],b.desc.sha[:]);c!=0{return c<0};return a.target<b.target}
func(h rootFanHeap)Swap(i,j int){h[i],h[j]=h[j],h[i]}
func(h *rootFanHeap)Push(v any){*h=append(*h,v.(rootFanCursor))}
func(h *rootFanHeap)Pop()any{a:=*h;i:=len(a)-1;v:=a[i];*h=a[:i];return v}
func rootFanHeads(targets []rootBundleFanTarget) rootFanHeap {
    h:=make(rootFanHeap,0,len(targets))
    for i,t:=range targets{if len(t.plan)>0{h=append(h,rootFanCursor{i,0,t.plan[0]})}}
    heap.Init(&h)
    return h
}
func rootFanAdvance(h *rootFanHeap,c rootFanCursor,targets []rootBundleFanTarget){
    c.pos++
    if c.pos<len(targets[c.target].plan){c.desc=targets[c.target].plan[c.pos];heap.Push(h,c)}
}
func rootFanUnion(targets []rootBundleFanTarget)([]bundleChunkDesc,error){
    h:=rootFanHeads(targets)
    var union []bundleChunkDesc
    for h.Len()>0{
        c:=heap.Pop(&h).(rootFanCursor)
        if n:=len(union);n>0&&union[n-1].sha==c.desc.sha{
            if union[n-1].length!=c.desc.length{return nil,bundleErr("shared chunk %x has inconsistent lengths",c.desc.sha)}
        }else{union=append(union,c.desc)}
        rootFanAdvance(&h,c,targets)
    }
    return union,nil
}
type rootFanWriter struct{w io.Writer}
func(w rootFanWriter)Write(p []byte)(int,error){n,err:=w.w.Write(p);if err==nil&&n!=len(p){err=io.ErrShortWrite};return n,err}

// writeRootBundlesMany emits ordinary compatible bundles, coding each
// unique verified chunk once. The caller owns the outputs and must stage
// them if atomic publication of the entire set is required.
func(s *Store)writeRootBundlesMany(magic string,root []byte,targets []rootBundleFanTarget,limit ...int)([]rootBundleFanResult,error){
    if len(targets)==0{return nil,bundleErr("no bundle recipients")}
    result:=make([]rootBundleFanResult,len(targets))
    for i,t:=range targets{
        if t.w==nil{return nil,bundleErr("bundle recipient %d has no writer",i)}
        for j,c:=range t.plan{
            if j>0&&bytes.Compare(t.plan[j-1].sha[:],c.sha[:])>=0{return nil,bundleErr("bundle recipient %d has unordered chunks",i)}
            result[i].chunkBytes+=int64(c.length)
        }
        result[i].chunks=int64(len(t.plan))
    }
    union,err:=rootFanUnion(targets)
    if err!=nil{return nil,err}
    type sink struct{w rootFanWriter;hw *bundleHashWriter;stored,raw,packed int64}
    sinks:=make([]sink,len(targets))
    for i,t:=range targets{
        w:=rootFanWriter{t.w};hw:=&bundleHashWriter{w:w,h:sha256.New()}
        hdr:=make([]byte,volBundleHeader);copy(hdr,magic)
        binary.BigEndian.PutUint16(hdr[8:],volBundleVersion)
        binary.BigEndian.PutUint32(hdr[12:],uint32(len(root)))
        binary.BigEndian.PutUint64(hdr[16:],uint64(result[i].chunks))
        binary.BigEndian.PutUint64(hdr[24:],uint64(result[i].chunkBytes))
        if t.base!=0{binary.BigEndian.PutUint16(hdr[10:],volBundleDelta);binary.BigEndian.PutUint64(hdr[32:],t.base);copy(hdr[40:],t.commit[:])}
        if _,err=hw.Write(append(hdr,root...));err!=nil{return nil,err}
        sinks[i]=sink{w:w,hw:hw}
    }
    cursor:=rootFanHeads(targets)
    rec:=make([]byte,bundleChunkHdr)
    err=s.codeBundleChunks(union,func(int)bool{return true},true,func(i int,c *bundleCodedChunk)error{
        u:=union[i]
        if cursor.Len()==0||cursor[0].desc.sha!=u.sha{return bundleErr("missing shared bundle recipient")}
        for cursor.Len()>0&&cursor[0].desc.sha==u.sha{
            head:=heap.Pop(&cursor).(rootFanCursor)
            q:=&sinks[head.target]
            q.stored+=int64(len(c.payload))
            if c.codec==bundleCodecDeflate{q.packed++}else{q.raw++}
            if err:=writeBundleChunkRecord(q.hw,rec,u,c.payload,c.codec);err!=nil{return err}
            rootFanAdvance(&cursor,head,targets)
        }
        return nil
    },limit...)
    if err!=nil{return nil,err}
    if cursor.Len()!=0{return nil,bundleErr("incomplete shared bundle plans")}
    for i,q:=range sinks{
        if _,err=q.hw.Write(volBundleFooter(q.stored,q.raw,q.packed));err!=nil{return nil,err}
        if _,err=q.w.Write(q.hw.h.Sum(nil));err!=nil{return nil,err}
        result[i].written=q.hw.n+sha256.Size
    }
    return result,nil
}

'''
s=s.replace(anchor,helper+anchor)
# Actual file-tree API beside the existing exporter.
anchor='''// FileTreeBundleImport verifies a bundle and publishes its generation, by the rules of VolumeBundleImport.'''
api='''// FileTreeBundleTarget identifies one ordinary output and its exact base.
// Base zero produces a full bundle. Writers remain caller-owned.
type FileTreeBundleTarget struct{Base uint64;Writer io.Writer}

// FileTreeBundleExportMany shares verified encoding work across ordinary
// compatible bundles. Every base must belong to this tree and precede the
// target. All output writers are caller-owned and may contain partial
// streams on error; the directory CLI stages the entire set before publish.
func(s *Store)FileTreeBundleExportMany(id string,gen uint64,targets []FileTreeBundleTarget,limit ...int)([]FileTreeBundleResult,error){
    if len(targets)==0{return nil,bundleErr("no tree bundle recipients")}
    for i,t:=range targets{if t.Writer==nil{return nil,bundleErr("tree bundle recipient %d has no writer",i)}}
    rd,err:=s.FileTreeOpenReader(id,gen)
    if err!=nil{return nil,err}
    defer rd.Close()
    plans:=make([]rootBundleFanTarget,len(targets))
    for i,t:=range targets{
        var base *FileTreeRoot
        if t.Base!=0{
            if t.Base>=rd.root.Gen{return nil,bundleErr("tree bundle base %d is not before target %d",t.Base,rd.root.Gen)}
            b,err:=s.FileTreeOpenReader(id,t.Base)
            if err!=nil{return nil,fmt.Errorf("tree bundle: base: %w",err)}
            defer b.Close()
            base=b.root
        }
        done:=s.beginRead()
        plan,err:=s.ftNeeds(rd.root,base)
        done()
        if err!=nil{return nil,err}
        plans[i]=rootBundleFanTarget{base:t.Base,plan:plan,w:t.Writer}
        if base!=nil{plans[i].commit=base.commit}
    }
    parts,err:=s.writeRootBundlesMany(ftBundleMagic,rd.root.raw,plans,limit...)
    if err!=nil{return nil,err}
    result:=make([]FileTreeBundleResult,len(parts))
    for i,n:=range parts{result[i]=FileTreeBundleResult{Root:rd.root,Status:"exported",BaseGeneration:targets[i].Base,Chunks:n.chunks,ChunkBytes:n.chunkBytes,BundleBytes:n.written}}
    return result,nil
}

type treeBundleManyFile struct{Name string `json:"name"`;Bundle FileTreeBundleResult `json:"bundle"`}

// exportTreeBundlesMany stages all ordinary bundles in one adjacent private
// directory, as the native tree export does, and only publishes the set
// after successful writes and sync. An existing output is refused.
func(s *Store)exportTreeBundlesMany(id string,gen uint64,bases []uint64,out string)(res []treeBundleManyFile,err error){
    if out==""||len(bases)==0{return nil,errors.New("bundle-export-many needs -out and at least one -base")}
    seen:=map[uint64]bool{}
    for _,b:=range bases{if seen[b]{return nil,fmt.Errorf("duplicate base %d",b)};seen[b]=true}
    absent:=func() error{
        if _,e:=os.Lstat(out);e==nil{return fmt.Errorf("tree bundle output %q: %w",out,fs.ErrExist)}else if !os.IsNotExist(e){return e}
        return nil
    }
    if err=absent();err!=nil{return nil,err}
    parent:=filepath.Dir(filepath.Clean(out))
    stage,err:=os.MkdirTemp(parent,".zs3t-many-*")
    if err!=nil{return nil,err}
    var opened []*os.File
    defer func(){for _,f:=range opened{f.Close()};if err!=nil{os.RemoveAll(stage)}}()
    targets:=make([]FileTreeBundleTarget,len(bases))
    names:=make([]string,len(bases))
    for i,base:=range bases{
        name:=fmt.Sprintf("base-%020d.zs3t",base)
        if base==0{name="full.zs3t"}
        f,e:=os.OpenFile(filepath.Join(stage,name),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
        if e!=nil{return nil,e}
        opened=append(opened,f);targets[i]=FileTreeBundleTarget{Base:base,Writer:f};names[i]=name
    }
    bundles,err:=s.FileTreeBundleExportMany(id,gen,targets)
    if err!=nil{return nil,err}
    res=make([]treeBundleManyFile,len(bundles))
    for i,f:=range opened{
        if err=f.Sync();err!=nil{return nil,err}
        if err=f.Close();err!=nil{return nil,err}
        res[i]=treeBundleManyFile{Name:names[i],Bundle:bundles[i]}
    }
    if err=syncDir(stage);err!=nil{return nil,err}
    if err=absent();err!=nil{return nil,err}
    if err=os.Rename(stage,out);err!=nil{return nil,err}
    if err=syncDir(parent);err!=nil{return res,err}
    return res,nil
}

'''
assert s.count(anchor)==1;s=s.replace(anchor,api+anchor)
# CLI command, parse repeated base flag only for many, offline explicit.
a='''  bundle-export [-base GEN] -out FILE TREE | bundle-import [-as-new] FILE'''
b='''  bundle-export [-base GEN] -out FILE TREE | bundle-import [-as-new] FILE
  bundle-export-many -base GEN [-base GEN]... -out DIR TREE
                                          offline: standard bundles for several bases, 0 is full'''
assert s.count(a)==1;s=s.replace(a,b)
s=s.replace('check, digest, bundle-export, delete);','check, digest, bundle-export, bundle-export-many, delete);')
a='''"bundle-export": {1, 1, false, false}, "bundle-import": {1, 1, true, true},'''
# Both volume and tree commands could have similar map; restrict to tree block.
start=s.index('var treeCommands =');end=s.index('type treeArgs struct',start)
assert s[start:end].count(a)==1;s=s[:start]+s[start:end].replace(a,''' "bundle-export": {1, 1, false, false}, "bundle-export-many": {1, 1, false, false}, "bundle-import": {1, 1, true, true},''')+s[end:]
a='''type treeArgs struct {
	gen, base, expect uint64'''
b='''type treeArgs struct {
    gen,base,expect uint64
    bases []uint64'''
assert s.count(a)==1;s=s.replace(a,b)
a='''if cmd == "bundle-export" {
		f.Uint64Var(&a.base, "base", 0, "base generation of an incremental bundle")
	}'''
b='''if cmd=="bundle-export"{
        f.Uint64Var(&a.base,"base",0,"base generation of an incremental bundle")
    }else if cmd=="bundle-export-many"{
        f.Func("base","base generation (repeat; 0 is full)",func(x string)error{n,err:=strconv.ParseUint(x,10,64);if err==nil{a.bases=append(a.bases,n)};return err})
    }'''
# Volume may same block; restrict to runTree section.
start=s.index('func runTree(');end=s.index('func treeEdits(',start)
assert s[start:end].count(a)==1;s=s[:start]+s[start:end].replace(a,b)+s[end:]
a='''case cmd == "bundle-export":
			treeFail(fetchRoot(cfg, "tree", f.Arg(0), a.gen, a.base, "", "bundle", a.out))'''
b=a+'''
        case cmd=="bundle-export-many":
            treeFail(errors.New("tree bundle-export-many currently reads an offline store"))'''
assert s.count(a)==1;s=s.replace(a,b)
start=s.index('func (s *Store) treeCommand(');end=s.index('// 16za2. Branches',start)
a='''case "bundle-export":
		if a.out == "" {'''
b='''case "bundle-export-many":
        return show(s.exportTreeBundlesMany(id,a.gen,a.bases,a.out))
    case "bundle-export":
        if a.out == "" {'''
assert s[start:end].count(a)==1;s=s[:start]+s[start:end].replace(a,b)+s[end:]
(p/'working.go').write_text(s)
