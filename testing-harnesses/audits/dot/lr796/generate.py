from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='func TestLR794AlignedArchiveVerification('
assert s.count(a)==1
s=s.replace(a,'func TestLR796SparseArchiveSchedules(').replace('LR794 ', 'LR796 ')
a='seqM, seqC, matched, cells := lr794Aligned(members[0].refs, members[1].refs, sizes)'
assert s.count(a)==1
s=s.replace(a,a+'''
			sparseM,sparseC,score,pairs,nodes,ok:=lr796Sparse(members[0].refs,members[1].refs,sizes,1<<17)
			if !ok||score!=matched {t.Fatal("matching weight differs",lane.name,matched,score,pairs)}
			t.Logf("LR796 %s sparse_pairs=%d sparse_nodes=%d dense_cells=%d",lane.name,pairs,nodes,cells)''')
a='{"stock", baseline}, {"aligned", lr794SamePolicy(tbl, seqM, seqC, budget)},'
assert s.count(a)==1
s=s.replace(a,a+'{"sparse",lr794SamePolicy(tbl,sparseM,sparseC,budget)},')
Path(sys.argv[2]).write_text(s)
