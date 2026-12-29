from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=old
a=s.index('type FileTreePathHistoryStats struct {');b=s.index('\n}',a)
s=s[:b]+'\n\tPostingVisits, FullScanPaths int64 // candidate geometry, not wall-time metrics'+s[b:]
marker='func ftHistorySame(a, b FileTreePathHistoryEvent) bool {'
assert s.count(marker)==1
code='''type ftHistoryPostings struct{
 entries map[string][]int
 terminal,ancestors map[uint64][]int
}
func ftHistoryPostingUpdate[K comparable](m map[K][]int,old,next []K,i int)error{
 p:=0
 for p<len(old)&&p<len(next)&&old[p]==next[p]{p++}
 // Shared prefix (notably root-directory postings) stays untouched.
 for _,k:=range old[p:]{
  row:=m[k];at:=slices.Index(row,i);if at<0{return fmt.Errorf("tree history: missing dependency posting")}
  row[at]=row[len(row)-1];row=row[:len(row)-1]
  if len(row)==0{delete(m,k)}else{m[k]=row}
 }
 for _,k:=range next[p:]{m[k]=append(m[k],i)}
 return nil
}
func(p *ftHistoryPostings) update(i int,old,next ftHistoryState)error{
 if e:=ftHistoryPostingUpdate(p.entries,old.entries,next.entries,i);e!=nil{return e}
 if e:=ftHistoryPostingUpdate(p.ancestors,old.ids,next.ids,i);e!=nil{return e}
 var a,b []uint64
 if old.event.Found{a=[]uint64{old.event.Info.Ino}}
 if next.event.Found{b=[]uint64{next.event.Info.Ino}}
 return ftHistoryPostingUpdate(p.terminal,a,b,i)
}
'''
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+code).encode()).decode().split('package main\n',1)[1]
s=s.replace(marker,part+'\n'+marker)
m='\tcache := make([]ftHistoryState, len(paths))'
assert s.count(m)==1
s=s.replace(m,m+'\n postings:=ftHistoryPostings{map[string][]int{},map[uint64][]int{},map[uint64][]int{}}')
a=s.index('\t\t\tforceAll := prev == nil');b=s.index('\t\t\t\tstats.Refreshed++',a)
s=s[:a]+'''forceAll:=prev==nil||cur.root.woven!=prev.root.woven||cur.root.meta!=prev.root.meta
 var selected []int
 if forceAll{
  stats.FullScanPaths+=int64(len(paths));selected=make([]int,len(paths));for i:=range selected{selected[i]=i}
 }else{
  seen:=map[int]bool{}
  mark:=func(ids []int){stats.PostingVisits+=int64(len(ids));for _,i:=range ids{seen[i]=true}}
  for k:=range entries{mark(postings.entries[k])};for id:=range terminal{mark(postings.terminal[id])};for id:=range types{mark(postings.ancestors[id])}
  selected=slices.Sorted(maps.Keys(seen))
 }
 for _,i:=range selected{
  path:=paths[i]
  old:=&cache[i]
'''+s[b:]
m='\t\t\t\tcache[i] = x'
assert s.count(m)==1
s=s.replace(m,'if e=postings.update(i,*old,x);e!=nil{return e}\n'+m)
a=s.index('// FileTreePathHistoryEvent is the exact');b=s.index('// TreeDiff is what differs',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
