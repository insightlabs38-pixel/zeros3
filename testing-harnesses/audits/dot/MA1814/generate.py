from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) carryLivePacksOnce')
b=s.index('func repackStore(',a)
x=s[a:b]
def put(o,n):
 global x
 assert x.count(o)==1,o
 x=x.replace(o,n)
put('''seen := map[[32]byte]bool{}
	// Replacements''','''seen := map[[32]byte]bool{}
	// Replacements''') # exact anchored scope
put('''var required [numTiers][]compactCandidate
	var packByFirst''','''var required [numTiers][]compactCandidate
 if (ma1814Mode==1||ma1814Mode==3)&&dest==nil{
  var hints [numTiers]int
  var all int
  for _,u:=range doomed{
   n:=min(max(u.LiveRecords,0),(1<<20)-all)
   hints[u.tier]+=n
   all+=n
  }
  if all>=4096{
   seen=make(map[[32]byte]bool,all)
   for t,n:=range hints{if n>0{required[t]=make([]compactCandidate,0,n)}}
  }
 }
	var packByFirst''')
put('''for i, c := range req {
			if !haveCopy[i] {
				tneed = append(tneed, c)''','''if ma1814Mode==2||ma1814Mode==3{
   // Each tier owns req. The forward compaction can overwrite only
   // entries the marks above and the range cursor have already read.
   tneed=req[:0]
   count:=0
   for _,ok:=range haveCopy{if !ok{count++}}
   need=slices.Grow(need,count)
  }
  for i, c := range req {
			if !haveCopy[i] {
				tneed = append(tneed, c)''')
s=s[:a]+x+s[b:]
s+='\nvar ma1814Mode int\n'
p.write_text(s)
