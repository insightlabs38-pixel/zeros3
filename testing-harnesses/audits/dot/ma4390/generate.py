from pathlib import Path
import subprocess,sys,tempfile
p,q,trial,cold,view=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4390-') as tmp:
 d=Path(tmp)/'trial.go'
 subprocess.run([sys.executable,str(trial),str(p),str(d),str(cold),str(view)],check=True)
 s=d.read_text()
i=s.index('func parseSQLiteRecipe(');j=s.index('\n}',i)+3
f=s[i:j]
old='func parseSQLiteRecipe(head []byte, nodes [][32]byte) (*sqliteRecipe, error) {'
assert f.count(old)==1
f=f.replace(old,'''func parseSQLiteRecipe(head []byte,nodes [][32]byte)(*sqliteRecipe,error){
	return parseSQLiteRecipeCount(head,nodes,len(nodes))
}

func parseSQLiteRecipeCount(head []byte,nodes [][32]byte,count int)(*sqliteRecipe,error){''')
# Preserve normal geometry and optional raw tail without keeping a second parser.
f=f.replace('int64(len(nodes)) != want','int64(count) != want').replace('len(nodes), want','count,want')
s=s[:i]+f+s[j:]
for name in ('parseSQLiteRecipeView','sqliteMemberViewRange'):
 i=s.index('func '+name+'(');j=s.index('\n}',i)+3;s=s[:i]+s[j:]
s=s.replace('parseSQLiteRecipeView(c.Rep.Recipe,len(c.Rep.Members))','parseSQLiteRecipeCount(c.Rep.Recipe,nil,len(c.Rep.Members))')
s=s.replace('ma4384OneShot.Add(1)','').replace('sqliteColdRosterRange','sqliteOneShotRootRange')
assert 'parseSQLiteRecipeView' not in s and 'ma4384OneShot' not in s
q.write_text(s)
