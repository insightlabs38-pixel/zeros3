from pathlib import Path
import hashlib
p=Path(__file__).parent;base=Path('/workspace/scratch/59970b1bf780/zs-2538-src/zeros3.go')
assert hashlib.sha256(base.read_bytes()).hexdigest()=='ec9f14b0942596fe32163750f0cfcac0fdea8ae1e535d2199cb5fe633e9f8175';s=base.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('// protClassRoot checks a root\'s name as a class names it.', '''// A tree-path class is a canonical absolute path, projected against every
// retained committed generation without following symlinks.
type protTreePath struct{name,id,path string}
func parseProtTreePath(name string)(protTreePath,bool){
 rest,ok:=strings.CutPrefix(name,"tree-path:")
 if !ok{return protTreePath{},false}
 id,path,ok:=strings.Cut(rest,":")
 if !ok||!validSnapshotUUID(id)||!utf8.ValidString(path)||!strings.HasPrefix(path,"/"){return protTreePath{},false}
 parts,err:=ftSplit("class",path)
 if err!=nil||"/"+strings.Join(parts,"/")!=path{return protTreePath{},false}
 return protTreePath{name,id,path},true
}

// protClassRoot checks a root's name as a class names it.''')
rep('case "volume-range":\n\t\tif _, ok := parseProtVolumeRange(root); ok {\n\t\t\treturn nil\n\t\t}', 'case "volume-range":\n\t\tif _, ok := parseProtVolumeRange(root); ok {\n\t\t\treturn nil\n\t\t}\n case "tree-path":\n if _,ok:=parseProtTreePath(root);ok{return nil}')
s=s.replace('tree:ID or volume-range:ID:OFFSET:LENGTH','tree:ID, volume-range:ID:OFFSET:LENGTH or tree-path:ID:/PATH')
rep('func (s *Store) protClassify(cfg *protectConfig)', '''// Project exactly captured committed roots. Structural map nodes are included
// once per captured root for every present scope; visible selected regular
// file extents are streamed without reading file bodies or following links.
func (s *Store) protTreePathData(u *ownerMarks,tbl *digestTable) error{
 for _,r:=range u.protTreeRoots{
  v,err:=s.ftOpenView(r)
  if err!=nil{return fmt.Errorf("protect: captured tree %s: %w",r.Tree,err)}
  st:=ftState{s:s,view:v};var structure uint32
  mark:=func(sum [32]byte,n int64,set uint32)error{
   p:=tbl.find(sum);if p<0||tbl.lens[p]!=n{return fmt.Errorf("protect: captured tree %s path is outside the live closure",r.Tree)}
   u.mark(p,set);return nil
  }
  for _,q:=range u.protTreePaths[r.Tree]{
   if _,err:=st.stat(q.path);err!=nil{
    if errors.Is(err,fs.ErrNotExist)||errors.Is(err,syscall.ENOTDIR){continue};return err
   }
   owner:=u.owner(UsageRoot{Kind:"tree-path",ID:strings.TrimPrefix(q.name,"tree-path:")})
   set:=u.sets.push(0,owner,usageCurrent);structure=u.sets.push(structure,owner,usageCurrent)
   seenIno:=map[uint64]bool{}
   if err:=st.walk(q.path,func(x FileTreeInfo)error{
    if x.Type!=0||seenIno[x.Ino]||x.Size==0{return nil};seenIno[x.Ino]=true
    prefix:=ftKey(x.Ino,ftKindExtent);it:=v.iter(ftExtentKey(x.Ino,1))
    for it.next()&&strings.HasPrefix(it.key,prefix){
     ex,err:=ftDecodeExtent(it.key,it.val);if err!=nil{return err}
     if ex.start()>=x.Size{break}
     var failure error
     ex.chunks(func(sum [32]byte,n int64){if failure==nil{failure=mark(sum,n,set)}})
     if failure!=nil{return failure}
    }
    return it.err()
   });err!=nil{return fmt.Errorf("protect: captured tree %s path %s: %w",r.Tree,q.path,err)}
  }
  if structure==0{continue}
  seen:=map[[32]byte]bool{}
  var walk func(ref volRef)error
  walk=func(ref volRef)error{
   if err:=mark(ref.sum,int64(ref.n),structure);err!=nil{return err}
   if seen[ref.sum]{return nil};seen[ref.sum]=true
   if ref.level==0||ref.level==volRunLevel{return nil}
   n,err:=s.ftNode(ref);if err!=nil{return err}
   for _,c:=range n.kids{if err:=walk(c);err!=nil{return err}}
   return nil
  }
  for _,ref:=range r.refs(){if err:=walk(ref);err!=nil{return err}}
 }
 return nil
}

func (s *Store) protClassify(cfg *protectConfig)''')
rep('u.protRanges[r.id] = append(u.protRanges[r.id], r)\n\t\t}','u.protRanges[r.id] = append(u.protRanges[r.id], r)\n\t\t}\n if q,ok:=parseProtTreePath(c.Root);ok{if u.protTreePaths==nil{u.protTreePaths=map[string][]protTreePath{}};u.protTreePaths[q.id]=append(u.protTreePaths[q.id],q)}')
rep('rangeErr := s.protRangeData(u, rr.tbl)','rangeErr := errors.Join(s.protRangeData(u, rr.tbl),s.protTreePathData(u,rr.tbl))')
rep('rs.Survives += "; selected committed volume bytes and their map structure, not the entire volume"\n\t\t}','rs.Survives += "; selected committed volume bytes and their map structure, not the entire volume"\n\t\t}\n if _,ok:=parseProtTreePath(c.Root);ok{rs.Survives+="; selected committed tree path and map structure, not the entire tree; symlink targets are not followed"}')
rep('var protRanges map[string][]protVolumeRange\n\tif o.owners != nil {\n\t\tprotRanges = o.owners.protRanges\n\t}\n\tvols := s.captureVolumesFor(nil, protRanges)','var protRanges map[string][]protVolumeRange\n var protTreePaths map[string][]protTreePath\n\tif o.owners != nil {\n\t\tprotRanges = o.owners.protRanges\n protTreePaths=o.owners.protTreePaths\n\t}\n\tvols := s.captureVolumesScoped(nil, protRanges,protTreePaths)')
rep('protRoots []*VolumeRoot // retained only for requested protection ranges','protRoots []*VolumeRoot // retained only for requested protection ranges\n protTreeRoots []*FileTreeRoot // retained only for requested path scopes')
rep('func (s *Store) captureVolumesFor(known map[string]volRootRefs, ranges map[string][]protVolumeRange) *volCapture {\n\tc := &volCapture{}','func (s *Store) captureVolumesFor(known map[string]volRootRefs, ranges map[string][]protVolumeRange) *volCapture {return s.captureVolumesScoped(known,ranges,nil)}\n func (s *Store) captureVolumesScoped(known map[string]volRootRefs,ranges map[string][]protVolumeRange,paths map[string][]protTreePath)*volCapture{\n c:=&volCapture{}')
rep('s.captureFileTrees(c, known, removed)','s.captureFileTreesScoped(c, known, removed,paths)')
rep('func (s *Store) captureFileTrees(c *volCapture, known map[string]volRootRefs, removed map[string]bool) {\n\tids, err := s.FileTrees()', 'func (s *Store) captureFileTrees(c *volCapture, known map[string]volRootRefs, removed map[string]bool) {s.captureFileTreesScoped(c,known,removed,nil)}\n func(s *Store)captureFileTreesScoped(c *volCapture,known map[string]volRootRefs,removed map[string]bool,paths map[string][]protTreePath){\n ids,err:=s.FileTrees()')
rep('c.roots = append(c.roots, volRootRefs{size: r.Counts.Bytes, key: key, refs: r.refs()})\n\t\t\tcommits[g] = r.commit','c.roots = append(c.roots, volRootRefs{size: r.Counts.Bytes, key: key, refs: r.refs()})\n if len(paths[id])>0{c.protTreeRoots=append(c.protTreeRoots,r)}\n\t\t\tcommits[g] = r.commit')
rep('protRoots  []*VolumeRoot\n\tprotNodes','protRoots  []*VolumeRoot\n protTreePaths map[string][]protTreePath\n protTreeRoots []*FileTreeRoot\n\tprotNodes')
rep('u.protRoots = nil\n\t}\n\tfor c :=','u.protRoots = nil\n\t}\n u.protTreeRoots=nil\n\tfor c :=')
rep('u.protRoots = c.protRoots\n\t}\n\tfor i :=','u.protRoots = c.protRoots\n\t}\n u.protTreeRoots=c.protTreeRoots\n\tfor i :=')
(p/'candidate.go.part').write_text(s)
