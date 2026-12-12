from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func planRemoteObjects(');z=s.index('\n// remoteBundleTrailer',a);q=s[a:z]
needle='''		return cmp.Or(cmp.Compare(a.cohort, b.cohort), a.mod.Compare(b.mod), cmp.Compare(a.info.id, b.info.id))'''
assert q.count(needle)==1
q=q.replace(needle,'''        if mode&1!=0{
         if c:=cmp.Compare(a.cohort,b.cohort);c!=0{return c}
         if c:=a.mod.Compare(b.mod);c!=0{return c}
         return cmp.Compare(a.info.id,b.info.id)
        }
'''+needle)
needle='''	slices.SortFunc(cands, func(a, b offloadMember) int {'''
assert q.count(needle)==1
q=q.replace(needle,''' mode:=ma2255PlanMode.Load()
'''+needle)
needle='''	var groups [][]offloadMember'''
assert q.count(needle)==1
q=q.replace(needle,needle+'''
 var flat []offloadMember
 if mode&2!=0{
  n:=0
  for _,c:=range cands{if c.info.size>=opt.BundleBelow{n++}}
  flat=make([]offloadMember,n)
 }
 single:=0
''')
needle='''			groups = append(groups, []offloadMember{c})
			continue'''
assert q.count(needle)==1
q=q.replace(needle,'''            if flat!=nil{
             flat[single]=c
             groups=append(groups,flat[single:single+1:single+1])
             single++
            }else{
'''+needle.replace('\n\t\t\tcontinue','')+'''
            }
            continue''')
p.write_text(s[:a]+'var ma2255PlanMode atomic.Int32\n'+q+s[z:])
