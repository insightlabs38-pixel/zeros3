from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
# This source is generated only after the corresponding common-reader
# native stage has passed; see the stage runner and experiment receipt.
shared=(p.parent/'ma1297/cursor.go.txt').read_text()
expr=(p.parent/'ma1297/src/ma1297_test.go').read_text()
def take(src,a,b):
 i=src.index(a);j=src.index(b,i)
 return src[i:j]
def replace_one(src,a,b):
 assert src.count(a)==1,a[:120]
 return src.replace(a,b,1)
names=[('ma1297ReifyAll','decodeHistory'),('ma1297Shared','projectHistoryPrune'),
       ('ma1297NewCursor','newNSHistoryCursor'),('ma1297TextAt','nsHistoryTextAt'),
       ('ma1297Text','nsHistoryText'),('ma1297Wire','nsHistoryWire'),
       ('ma1297Cursor','nsHistoryCursor')]
for a,b in names: shared=shared.replace(a,b)
old_decode=take(base,'func (g *nsGen) decodeHistory(','// skipRef skips')
s=replace_one(base,old_decode,shared+'\n\n')
orig_sel=take(base,'func selectPruneVersions(','// PlanHistoryPrune computes')
orig_plan=take(base,'func (s *Store) PlanHistoryPrune(','// buildPruneFrames groups')
orig_rows=take(base,'func (s *Store) historyRows(','// ListVersions returns')
sel=take(expr,'func ma1297Select(','// PlanHistoryPrune computes')
sel=sel.replace('ma1297Select','selectPruneVersions',1)
s=replace_one(s,orig_sel,sel)
planned=take(expr,'func (s *Store) ma1297Plan(','func ma1297Names(')
planned=planned.replace('ma1297Plan(opt historyPruneOptions, mode int)','PlanHistoryPrune(opt historyPruneOptions)',1)
planned=planned.replace('ma1297Select','selectPruneVersions').replace('ma1297Shared','projectHistoryPrune')
i=planned.index('if mode == 1 {')
j=planned.index('} else if opt.Key != "" {',i)
planned=planned[:i]+planned[j:].replace('} else if opt.Key','if opt.Key',1)
planned=planned.replace('if mode == 5 && view.from < 0 && gen != nil {','if view.from < 0 && gen != nil {',1)
i=planned.index('if mode == 4 &&')
j=planned.index('l, err := view.value()',i)
planned=planned[:i]+planned[j:]
assert 'mode' not in planned and 'ma1297' not in planned
s=replace_one(s,orig_plan,planned)
(p/'src/zeros3.go').write_text(s)
reference=orig_sel.replace('selectPruneVersions','ma1298ReferenceSelect')+orig_plan.replace('PlanHistoryPrune','ma1298ReferencePlan').replace('selectPruneVersions','ma1298ReferenceSelect').replace('historyRows','ma1298ReferenceRows')+orig_rows.replace('historyRows','ma1298ReferenceRows')
fixture=(p/'fixture.go.txt').read_text().replace('// INSERT REFERENCE',reference)
(p/'src/ma1298_test.go').write_text(fixture)
