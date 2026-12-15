from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='''	defer func() { // whether or not every frame applied: forgetting only makes the next mark read more
		shas := make([][32]byte, 0, len(res.Versions))'''
q='\t\ts.markMemoForget(shas)\n\t}()'
assert s.count(p)==s.count(q)==1
s=s.replace(p,'''	defer func() { // whether or not every frame applied: forgetting only makes the next mark read more
		if mode := ma3618ForgetMode.Load(); mode != 0 {
			s.ma3618ForgetPlan(res.Versions,mode==2)
			return
		}
		shas := make([][32]byte, 0, len(res.Versions))''',1)
i=s.index('// ---- the incremental live graph (DF49)')
helper='''var ma3618ForgetMode atomic.Uint32
var ma3618AfterMiss func()

func (s *Store) ma3618ForgetPlan(vs []historyPruneVersion, skipDisjoint bool) {
	for {
		cur:=s.markMemo.Load()
		if cur==nil || len(vs)==0{return}
		first:=0
		if skipDisjoint {
			first=slices.IndexFunc(vs,func(v historyPruneVersion)bool{return cur.m[v.manSHA]!=nil})
			if first<0 {
				if ma3618AfterMiss!=nil {ma3618AfterMiss()}
				// Linearize a no-op only on the same stable generation.
				if s.markMemo.Load()==cur {return}
				continue
			}
		}
		next:=&markMemo{m:make(map[[32]byte]*reachManifest,len(cur.m)),bytes:cur.bytes}
		maps.Copy(next.m,cur.m)
		for _,v:=range vs[first:]{
			if m:=next.m[v.manSHA];m!=nil {
				next.bytes-=markMemoCost(m)
				delete(next.m,v.manSHA)
			}
		}
		if s.markMemo.CompareAndSwap(cur,next){return}
	}
}

'''
b.write_text(s[:i]+helper+s[i:])
