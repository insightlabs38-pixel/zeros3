from pathlib import Path
root=Path(__file__).resolve().parent
g=(root.parent/'ma1529'/'generate.py').read_text()
exec(compile(g,'MA1529/generate.py','exec'),{"__file__":str(root/'generate.py')})
p=root/'src'/'zeros3.go'
s=p.read_text()
planner=(root.parent/'ma1530'/'src'/'planner.go').read_text()
planner=planner[planner.index('func planSlab('):]
planner=planner.replace('func planSlab(','func planRemoteObjectsSlabMA1531(')
a=s.index('// remoteBundleTrailer is appended')
s=s[:a]+'var ma1531Slab bool\n\n'+planner+'\n\n'+s[a:]
a=s.index('func (s *Store) remoteOffload(')
b=s.index('// errOffloadShared',a)
old='\tgroups := planRemoteObjects(cands, opt)'
assert s[a:b].count(old)==1
s=s[:a]+s[a:b].replace(old,'''	var groups [][]offloadMember
	if ma1531Slab {
		groups = planRemoteObjectsSlabMA1531(cands, opt)
	} else {
		groups = planRemoteObjects(cands, opt)
	}''')+s[b:]
p.write_text(s)
