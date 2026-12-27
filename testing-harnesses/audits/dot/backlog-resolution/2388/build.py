from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
names=['func (g *rgGraph) releasedSearch(','func (g *rgGraph) solve(','func (g *rgGraph) searchB7(','func snapshotSel(','func restoreSel(','func (g *rgGraph) searchGroups(','func (g *rgGraph) searchJoint(']
orig={}
for name in names:
 i=src.index(name);j=src.index('\n}\n',i)+2;orig[name]=src[i:j]
s=src
def edit(name, transform):
 global s
 f=orig[name];g=transform(f);assert f!=g;s=s.replace(f,g,1)
edit(names[0],lambda f:f.replace('g.searchB7(ev, part, slices.Clone(e.sel))','g.searchB7(ev, part, snapshotSel(e, part))'))
def solve(f):
 f=f.replace('saved := slices.Clone(e.sel)','var saved rgSelectionSnapshot\n\t\tif alg != "local" && alg != "current" {\n\t\t\tsaved = snapshotSel(e, part)\n\t\t}',1).replace('var generic []int32','var generic rgSelectionSnapshot',1).replace('generic != nil','generic.choices != nil')
 f=f.replace('for _, v := range part {\n\t\t\t\te.set(v, saved[v])\n\t\t\t}','restoreSel(e, part, saved)',1)
 return f
edit(names[1],solve)
edit(names[2],lambda f:f.replace('saved []int32','saved rgSelectionSnapshot',1).replace('for _, v := range part {\n\t\te.set(v, saved[v])\n\t}','restoreSel(e, part, saved)',1).replace('saved[v]','saved.choices[k]'))
edit(names[3],lambda f:'''// rgSelectionSnapshot stores choices in exact partition order, not graph ordinal.
type rgSelectionSnapshot struct{ choices []int32 }

func snapshotSel(e *rgEval, part []int32) rgSelectionSnapshot {
	out := make([]int32, len(part))
	for i, v := range part {
		out[i] = e.sel[v]
	}
	return rgSelectionSnapshot{out}
}''')
edit(names[4],lambda f:'''func restoreSel(e *rgEval, part []int32, sel rgSelectionSnapshot) {
	for i, v := range part {
		e.set(v, sel.choices[i])
	}
}''')
def groups(f):
 f=f.replace('j0, sel0 := e.objective(), snapshotSel(e, part)','j0 := e.objective()\n\t\tvar sel0 rgSelectionSnapshot',1)
 f=f.replace('if pick(opt) && e.allowed(v, int32(o)) {\n\t\t\t\t\te.set','if pick(opt) && e.allowed(v, int32(o)) {\n\t\t\t\t\tif !moved {\n\t\t\t\t\t\tsel0 = snapshotSel(e, part)\n\t\t\t\t\t}\n\t\t\t\t\te.set',1)
 return f
edit(names[5],groups)
edit(names[6],lambda f:f.replace('var start, best []int32','var start, best rgSelectionSnapshot',1).replace('start == nil','start.choices == nil').replace('best != nil','best.choices != nil'))
assert 'saved[v]' not in s[s.index('func (g *rgGraph) solve('):s.index('func (g *rgGraph) partSig(')]
oracle='package main\nimport("slices")\n'
for f in orig.values():
 for old,new in [('releasedSearch','stockReleased2388'),('solve','stockSolve2388'),('searchB7','stockSearchB72388'),('snapshotSel','stockSnapshot2388'),('restoreSel','stockRestore2388'),('searchGroups','stockGroups2388'),('searchJoint','stockJoint2388')]:
  import re
  f=re.sub(r'\b'+old+r'\(',new+'(',f)
 oracle+=f+'\n'
Path(sys.argv[2]).write_text(s);Path(sys.argv[3]).write_text(oracle)
