from pathlib import Path
s=Path('/tmp/zs-base207/zeros3.go').read_text()
s=s.replace('captured  map[string][]string // by a tree\'s generation: the generations its capture names, none if it is not one','captured map[string]captureTypedMemo // exact file incarnation and captured typed generations',1)
a='// captureRecordOf reads the record of an open generation.'
s=s.replace(a,'''// A missing capture file is an ordinary tree generation; an invalid
// present capture record is not. Preserve the existing public error class.
var errCaptureNotSeries=fmt.Errorf("%w",errVolumeArgument)

'''+a,1)
n='return nil, capErr("tree %s is not a series of captures", rd.root.Tree)'
assert s.count(n)==1
s=s.replace(n,'return nil, fmt.Errorf("%w: capture: tree %s is not a series of captures",errCaptureNotSeries,rd.root.Tree)',1)
a=s.index('func (s *Store) capturedRoots()')
b=s.index('// retainRoots',a)
s=s[:a]+'''type captureTypedMemo struct{stamp fileStamp;roots []string}

func (s *Store) capturedRoots() (named map[string]bool, at uint64, err error) {
 s.vols.mu.Lock();at=s.vols.published;s.vols.mu.Unlock()
 named=map[string]bool{}
 ids,err:=s.rootIDs(fileTreeKind);if err!=nil{return nil,0,err}
 for _,id:=range ids{
  gens,err:=s.FileTreeGenerations(id)
  if errors.Is(err,errNoSuchFileTree){continue}else if err!=nil{return nil,0,err}
  for _,g:=range slices.Backward(gens){
   key,path:=volKey(id,g),s.rootPath(fileTreeKind,id,g)
   s.vols.mu.Lock()
   stamp:=fileStampOf(path)
   memo,known:=s.vols.captured[key]
   s.vols.mu.Unlock()
   if !known||stamp==(fileStamp{})||stamp!=memo.stamp{
    if stamp==(fileStamp{}){
      if _,e:=os.Lstat(path);os.IsNotExist(e){continue}else if e!=nil{return nil,0,e}
      return nil,0,fmt.Errorf("%w: cannot identify tree generation %s",errVolumeConflict,key)
    }
    c,e:=s.CaptureAt(id,g,false)
    if errors.Is(e,errNoSuchFileTree){continue}
    if e!=nil&&!errors.Is(e,errCaptureNotSeries){return nil,0,fmt.Errorf("%s, which may be a capture: %w",key,e)}
    memo=captureTypedMemo{stamp:stamp}
    if e==nil{
      for j:=range c.Members{m:=&c.Members[j];if m.Kind!="snapshot"{memo.roots=append(memo.roots,volKey(m.ID,m.Generation))}}
    }
    s.vols.mu.Lock()
    after:=fileStampOf(path)
    if after!=stamp{s.vols.mu.Unlock();return nil,0,fmt.Errorf("%w: tree generation %s changed during capture inventory",errVolumeConflict,key)}
    if s.vols.captured==nil{s.vols.captured=map[string]captureTypedMemo{}}
    s.vols.captured[key]=memo
    s.vols.mu.Unlock()
   }
   // An ordinary newer generation does not invalidate older records.
   for _,k:=range memo.roots{named[k]=true}
  }
 }
 return named,at,nil
}

'''+s[b:]
a=s.index('func (s *Store) captureNames()')
b=s.index('// ownOnly',a)
t=s[a:b]
old='''if errors.Is(err, errVolumeArgument) || errors.Is(err, errNoSuchFileTree) {
				break'''
assert old in t
t=t.replace(old,'''if errors.Is(err, errCaptureNotSeries) || errors.Is(err, errNoSuchFileTree) {
				continue''',1)
s=s[:a]+t+s[b:]
assert 'captured map[string]captureTypedMemo' in s
Path('/tmp/zs-resume/studies/1755/modified.go.txt').write_text(s)
