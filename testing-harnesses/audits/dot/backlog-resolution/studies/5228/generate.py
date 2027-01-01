from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:]);s=base.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a;s=s.replace(a,b,1)
replace('published uint64                   // counts generations of trees that got their names','published uint64                   // counts generations of trees that got their names\n    treeRemoved uint64 // lifecycle plan cache observation; under mu, independently of retirement fence')
replace('for _, g := range gens {\n\t\t\ts.vols.removed[volKey(vol, g)] = true','for _, g := range gens {\n            if k==fileTreeKind {s.vols.treeRemoved++}\n\t\t\ts.vols.removed[volKey(vol, g)] = true')
replace('type genHoldCtx struct {\n\tcaptured bool\n\theads    *ftHeads\n}','type genHoldCtx struct {\n captured bool\n heads *ftHeads\n planMemo *ftPlanMemo // set by PlanGenLifecycle only\n}')
replace('bases, err := s.ftHoldsIn(id, hc.heads)','bases, err := s.ftHoldsPlan(id, hc.heads,hc.planMemo)')
replace('ends := map[string]bool{}\n\thc := &genHoldCtx{}','ends := map[string]bool{}\n\thc := &genHoldCtx{planMemo:&ftPlanMemo{}}')
replace('func (s *Store) ftHoldsIn(id string, c *ftHeads) (map[uint64]string, error) {',Path('studies/5228/native.inc').read_text()+'\nfunc (s *Store) ftHoldsIn(id string,c *ftHeads)(map[uint64]string,error){return s.ftHoldsInMemo(id,c,nil)}\nfunc (s *Store) ftHoldsInMemo(id string, c *ftHeads,memo *ftPlanMemo) (map[uint64]string, error) {')
replace('for _, x := range s.ftBases(head, oh, mine, theirs) {','for _, x := range s.ftBasesMemo(head, oh, mine, theirs,memo) {')
replace('func (s *Store) ftBases(a, b *FileTreeRoot, la, lb ftLineage) []ftKnown {','func (s *Store) ftBases(a,b *FileTreeRoot,la,lb ftLineage)[]ftKnown{return s.ftBasesMemo(a,b,la,lb,nil)}\nfunc (s *Store) ftBasesMemo(a, b *FileTreeRoot, la, lb ftLineage,memo *ftPlanMemo) []ftKnown {')
replace('for i, x := range both {\n\t\tr, err := s.FileTreeRootAt(x.tree, x.gen)\n\t\tif err != nil || r.commit != x.commit {','for i, x := range both {\n        key:=ftPlanMemoKey{x.tree,x.gen,x.commit}\n        if memo!=nil{if l,ok:=memo.lines[key];ok{ls[i]=l;continue}}\n\t\tr, err := s.FileTreeRootAt(x.tree, x.gen)\n        exact:=err==nil&&r.commit==x.commit\n\t\tif err != nil || r.commit != x.commit {')
replace('ls[i] = s.ftLineage(r)\n\t}\n\tvar out []ftKnown','ls[i] = s.ftLineage(r)\n        if memo!=nil&&exact{memo.put(key,ls[i])}\n\t}\n\tvar out []ftKnown')
out.write_text(s)
