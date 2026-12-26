"""defects.py REPO WORK: plants one defect at a time in a copy of the engine and runs the DF200 tests; each should fail."""
import subprocess,sys,os,shutil
repo,work=sys.argv[1:3]
D=[
("old generations stay current",'		return scopeHistory, id\n	}\n	return scopeCurrent, id','		return scopeCurrent, id\n	}\n	return scopeCurrent, id'),
("an uncommitted map makes the head old",'''+"/") && !strings.HasSuffix(c.roots[i+1].key, "/uncommitted")''','''+"/")'''),
("a commit does not move the old head",'!ok || !old.same(r) || g.volRootTier(&old) != t {','!ok || !old.same(r) {'),
("a node whose tier changed is not read",' || n > 0 && hw.at() != cur.hw.at() {',' {'),
("the content keeps its old tier",'if !count(was, -1) || !count(is, 1) {','if (was.refs == 0 || is.refs == 0) && (!count(was, -1) || !count(is, 1)) {'),
("maps move away with the content",'func (g *liveGraph) volMapTier() tier { return g.rootTier(scopeCurrent','func (g *liveGraph) volMapTier() tier { return g.rootTier(scopeHistory'),
("a patch's base counts as content",'			count(c.sum, c.n, near)\n','			count(c.sum, c.n, n.hw.at())\n'),
("the scan forgets a second volume",'				n.who = w.join(n.who, who)\n','				n.who = max(n.who, who)\n'),
("the graph forgets a reference's tier",'n.hw[0], n.hw[1] = n.hw[0]+hw[0], n.hw[1]+hw[1]','n.hw[0], n.hw[1] = n.hw[0]|hw[0], n.hw[1]|hw[1]'),
("contents are not planned",'		n := f.p.start(f.ws, win, true)\n','		n := len(f.ws)\n'),
("maps are not planned",'			hi = lo + p.start(ws[lo:], p.bulk(), true)\n','			hi = lo + 1\n'),
("plans are kept when a reader leaves",'''	x.st.view.ahead = r.st.s.newMapAhead(p, volGeo{}, r.root.tree, strings.Trim(path, "/") == "")
	return x, p.close''','''	x.st.view.ahead = r.st.s.newMapAhead(p, volGeo{}, r.root.tree, strings.Trim(path, "/") == "")
	return x, func() {}'''),
("an export skips what it does not have",'		return slices.DeleteFunc(ext, func(e ftExt) bool {','		return slices.DeleteFunc(ext, func(e ftExt) bool { if e.end > 0 { return true }'),
]
src=open(repo+"/zeros3.go").read()
shutil.rmtree(work,ignore_errors=True); subprocess.run(["git","-C",repo,"worktree","prune"]); subprocess.run(["git","-C",repo,"worktree","add","-q","--detach",work,"HEAD"],check=True)
only=sys.argv[3:]
for i,(name,a,b) in enumerate(D):
    if only and str(i) not in only: continue
    assert src.count(a)==1,(name,src.count(a))
    open(work+"/zeros3.go","w").write(src.replace(a,b))
    r=subprocess.run(["go","test","-vet=off","-count=1","-run","^TestDF200","-timeout","5m","."],cwd=work,capture_output=True,text=True)
    f=[l.strip()[:150] for l in (r.stdout+r.stderr).splitlines() if "FAIL: " in l or "_test.go:" in l or l.startswith("./")]
    print(i,"caught" if r.returncode else "MISSED",name,"|"," ".join(f[:2]),flush=True)
subprocess.run(["git","-C",repo,"worktree","remove","--force",work])
