from pathlib import Path
s=Path('/tmp/zs-resume/studies/1748/final/zeros3.go').read_text()
a='captureRetireMu sync.Mutex    // serialize durable capture retirement and cleanup'
assert s.count(a)==1
s=s.replace(a,a+'\n captureRetireMemo map[string]captureRetireMemoRow // protected by captureRetireMu',1)
a=s.index('func (s *Store) captureRetireInventory()')
b=s.index('type captureRetireIndex struct',a)
old=s[a:b]
new='''// A cache of fully parsed immutable capture records, never of missing
// generations or mutable counts. Bound retained cache memory; a miss always
// uses the ordinary checked native reader.
var captureRetireMemoBudget int64=16<<20
type captureRetireMemoRow struct{stamp fileStamp;roots []archiveRoot}
func (r *captureRetireMemoRow) charge(key string)int64{
 n:=int64(128+len(key)+256*len(r.roots))
 for _,x:=range r.roots{n+=int64(len(x.Kind)+len(x.ID))}
 return n
}
// Only a missing capture file denotes an ordinary tree. If a present record
// is damaged, its member roots cannot be established safely.
func (s *Store) captureRetireReadRoots(id string,g uint64)([]archiveRoot,error){
 rd,e:=s.FileTreeOpenReader(id,g);if e!=nil{return nil,e};defer rd.Close()
 if _,e=rd.Open(captureFile);errors.Is(e,fs.ErrNotExist){return nil,nil}else if e!=nil{return nil,e}
 r,e:=captureRecordOf(rd);if e!=nil{return nil,e}
 roots:=make([]archiveRoot,0,len(r.Members));for _,m:=range r.Members{roots=append(roots,m.root())}
 return roots,nil
}
func (s *Store) captureRetireInventory() (map[archiveRoot]int, uint64, error) {
 s.vols.mu.Lock();epoch:=s.vols.published;s.vols.mu.Unlock()
 ids,e:=s.rootIDs(fileTreeKind);if e!=nil{return nil,0,e}
 named:=map[archiveRoot]int{}
 next:=map[string]captureRetireMemoRow{}
 var charge int64
 for _,id:=range ids{
  gens,e:=s.FileTreeGenerations(id)
  if errors.Is(e,errNoSuchFileTree){continue}else if e!=nil{return nil,0,e}
  for _,g:=range gens{
   key,path:=volKey(id,g),s.rootPath(fileTreeKind,id,g)
   stamp:=fileStampOf(path)
   if stamp==(fileStamp{}){if _,e=os.Lstat(path);os.IsNotExist(e){continue}else if e!=nil{return nil,0,e};return nil,0,errCaptureIncarnationMoved}
   row,ok:=s.captureRetireMemo[key]
   if !ok||row.stamp!=stamp{
    roots,e:=s.captureRetireReadRoots(id,g)
    if errors.Is(e,errNoSuchFileTree){continue}else if e!=nil{return nil,0,e}
    if fileStampOf(path)!=stamp{return nil,0,errCaptureIncarnationMoved}
    row=captureRetireMemoRow{stamp,roots}
   }
   if c:=row.charge(key);c<=captureRetireMemoBudget-charge{next[key]=row;charge+=c}
   for _,r:=range row.roots{named[r]++}
  }
 }
 s.vols.mu.Lock();same:=epoch==s.vols.published;s.vols.mu.Unlock()
 if !same{return nil,0,errCaptureInventoryMoved}
 s.captureRetireMemo=next
 return named,epoch,nil
}

'''
s=s[:a]+new+s[b:]
Path('/tmp/zs-resume/studies/1763/modified.go.txt').write_text(s)
Path('/tmp/zs-resume/studies/1763/stock-helper.txt').write_text(old.replace('captureRetireInventory()', 'captureRetireInventoryStock1763()',1))
