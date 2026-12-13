from pathlib import Path
import sys
src, fixture, out=map(Path,sys.argv[1:])
s=src.read_text(); f=fixture.read_text()
a=s.index('// next use of the same chunk',s.index('func planWholeGroups('))
b=s.index('\n}\n',a)+3
tail=s[a:b]
prefix='''package main
import ("container/heap"; "math")

// Isolate ordering: reuse the exact incumbent byte-budget policy.
func lr794SamePolicy(tbl *digestTable, members []uint32, seqC []uint32, budget int64) *wholePlan {
	p := &wholePlan{seqM:members, seqR:make([]int32,0,len(seqC))}
	scratch := wholeScratch(tbl)
	'''
a=f.index('func TestLR791')
fixtureHeader=f[:a].replace('"slices"', '"slices"')
f=f[a:].replace('TestLR791ReorderedArchiveVerification','TestLR794AlignedArchiveVerification')
start=f.index('for _, rotations := range')
end=f.index('\n\t\t\ts, e :=', start)
f=f[:start]+'''for _,lane:=range []struct{name string; orders [][]int}{
		{"rotated-2",[][]int{{0,1},{1,0}}},
		{"rotated-3-blocks",[][]int{{0,1,2},{2,0,1}}},
		{"aligned-control",[][]int{{0,1},{0,1}}},
		{"prefix-shift",[][]int{{0,1},{2,0,1}}},
	}{
		rotations:=lane.orders
		t.Run(lane.name,func(t *testing.T){'''+f[end:]
f=f.replace('\n\t\t\tunit := make([]int64, tbl.len())','').replace('\n\t\t\t\tunit[i] = 1','')
a=f.index('\t\t\tt.Logf("LR791 rotations=')
b=f.index('\n\t\t\t\t\tp := run.p',a)
f=f[:a]+'''			seqM,seqC,matched,cells:=lr794Aligned(members[0].refs,members[1].refs,sizes)
			t.Logf("LR794 %s refs=%d unique=%d nonpacked=%d matched_weight=%d table_cells=%d",lane.name,len(noReuse.seqR),tbl.len(),missing,matched,cells)
			for _,budget:=range []int64{8<<20,32<<20,64<<20,128<<20}{
				baseline:=planWhole(tbl,members,at,budget)
				for _,run:=range []struct {name string;p *wholePlan}{
					{"stock",baseline},{"aligned",lr794SamePolicy(tbl,seqM,seqC,budget)},
				}{'''+f[b:]
f=f.replace('if p.peak > budget || !slices.Equal(p.seqM, baseline.seqM) {','if p.peak > budget || len(p.seqM)!=len(baseline.seqM) {')
f=f.replace('\n\t"slices"','')
fixtureHeader=fixtureHeader.replace('\n\t"slices"','')
f=f.replace('t.Logf("LR791 rotations=%d budget=%d policy=%s reads=%d stored_plan_bytes=%d peak=%d", len(rotations), budget, run.name, len(p.reads), bytes, p.peak)', '''var at [2]int
					for q,j:=range p.seqM{
						if at[j]>=len(members[j].refs)||p.reads[p.seqR[q]]!=members[j].refs[at[j]] { t.Fatal("logical member order changed",j,q) }
						at[j]++
					}
					if at[0]!=len(members[0].refs)||at[1]!=len(members[1].refs){t.Fatal("incomplete member verification")}
					t.Logf("LR794 %s budget=%d policy=%s reads=%d stored_plan_bytes=%d peak=%d", lane.name,budget,run.name,len(p.reads),bytes,p.peak)''')
assert 'lr790Candidate' not in f and 'unit[' not in f and 'LR791' not in f
out.write_text(prefix+tail+'\n\n')
out.with_name("aligned_archives_test.go").write_text(fixtureHeader+f)
