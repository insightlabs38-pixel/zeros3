from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3618/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('\tdefer func() { // whether or not every frame applied:')
j=s.index('\n\tif len(res.Versions) == 0',i)
s=s[:i]+'''	defer func() { // keep the existing planned-version eviction, even on a partial failure
		s.markMemoForgetPlan(res.Versions)
	}()'''+s[j:]
i=s.index('func (s *Store) markMemoForget(')
j=s.index('// ---- the incremental live graph',i)
v=s[i:j]
a=v.index('func (s *Store) ma3618ForgetPlan')
v=v[a:].replace('ma3618ForgetPlan(vs []historyPruneVersion, skipDisjoint bool)','markMemoForgetPlan(vs []historyPruneVersion)')
x=v.index('\t\tfirst:=0')
y=v.index('\n\t\tnext:=',x)
v=v[:x]+'''		first:=-1
		for i:=range vs {
			if cur.m[vs[i].manSHA]!=nil { first=i;break }
		}
		if first<0 {
			// Linearize the no-op only on the same memo generation.
			if s.markMemo.Load()==cur {return}
			continue
		}'''+v[y:]
assert 'ma3618' not in v
b.write_text(s[:i]+v+s[j:])
