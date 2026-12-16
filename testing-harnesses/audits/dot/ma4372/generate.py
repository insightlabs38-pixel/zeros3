from pathlib import Path
import subprocess,sys,tempfile
p,q,g=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4372-') as d:
 a=Path(d)/'v.go';subprocess.run([sys.executable,str(g),str(p),str(a)],check=True);s=a.read_text()
i=s.index('func sqliteMemberViewRange(');j=s.index('\n// encodeSQLite',i);f=s[i:j]
f=f.replace('func sqliteMemberViewRange','func sqliteColdRosterRange')
x='\t\tents, err := rc.loadNode(c, k)'
assert f.count(x)==1
f=f.replace(x,'''		var ents []sqliteEntry
		var err error
		if c.declared==nil && len(rc.members)>=128 && (end-1)/ps/int64(rc.fanout)==k {
			ents,err=rc.loadSingleCold(c,k)
		}else{
			ents,err=rc.loadNode(c,k)
		}''')
f+='''
func(rc sqliteMembersView) loadSingleCold(c *repCall,k int64)([]sqliteEntry,error){
	m:=rc.members[k]
	declared:=m.Size
	// The whole role check already ran. Preserve the existing map's
	// last declaration for a repeated content address.
	for j:=int64(len(rc.members))-1;j>k;j--{
		if rc.members[j].SHA==m.SHA{declared=rc.members[j].Size;break}
	}
	nb,err:=repReadObject(c.env.Src,m.SHA,declared,c.env.Limits.norm().MaxWhole)
	if err!=nil{return nil,err}
	return parseSQLiteNode(nb,rc.pagesIn(k))
}
'''
q.write_text(s[:j]+'\n'+f+s[j:])
