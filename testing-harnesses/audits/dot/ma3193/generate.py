from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def sub(x,y):
 global s
 assert s.count(x)==1,x
 s=s.replace(x,y)
sub('func (s *Store) newPlanCache(pol OptimizePolicy) *rgPlanCache {','''var ma3193Budget int64
var ma3193Mode int

func (s *Store) newPlanCache(pol OptimizePolicy) *rgPlanCache {''')
sub('''	exeIdent := os.Getenv("ZEROS3_PLAN_CACHE_IDENTITY")''','''    if ma3193Budget>0{c.budget=ma3193Budget}
	exeIdent := os.Getenv("ZEROS3_PLAN_CACHE_IDENTITY")''')
needle='''		var free int64
		var victims []int
		for i, e := range c.old {
			if c.total+n-free <= c.budget {
				break
			}
			ek := byte(0) // a name without a kind letter (before DF45) ranks lowest
			if len(e.name) == 65 {
				ek = e.name[0]
			}
			if e.gone || c.used[e.name] || !e.t.Before(c.start) || rgPlanCacheRank(ek) >= rgPlanCacheRank(kind) {
				continue
			}
			victims, free = append(victims, i), free+e.size
		}'''
modified='''		var free int64
		var victims []int
        if ma3193Mode==0{
'''+needle[needle.index('\t\tfor i, e'):] + '''
        }else{
           ownRank:=int64(rgPlanCacheRank(kind))
           var available []int
           var ranks []int64
           ranks=make([]int64,len(c.old))
           for i,e:=range c.old{
               if e.gone||c.used[e.name]||!e.t.Before(c.start)||e.size<=0{continue}
               ek:=byte(0)
               if len(e.name)==65{ek=e.name[0]}
               r:=int64(rgPlanCacheRank(ek))
               if (ma3193Mode==1&&r>=ownRank)||(ma3193Mode==2&&r>ownRank)||r*n>=ownRank*e.size{continue}
               ranks[i]=r
               available=append(available,i)
           }
           slices.SortStableFunc(available,func(i,j int) int{
                return cmp.Compare(ranks[i]*c.old[j].size,ranks[j]*c.old[i].size)
           })
           for _,i:=range available{
               if c.total+n-free<=c.budget{break}
               victims=append(victims,i)
               free+=c.old[i].size
           }
        }'''
sub(needle,modified)
b.write_text(s)
