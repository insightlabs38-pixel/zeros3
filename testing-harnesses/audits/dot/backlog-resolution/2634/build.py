from pathlib import Path
import difflib
base=Path('/workspace/scratch/59970b1bf780/zs-2624-src/zeros3.go').read_text()
old='''type snapSummaryMemo struct {
	nodes map[volRef]snapSummaryAggregate
}

const snapSummaryMemoMax = 16384'''
new='''type snapSummaryMemo struct {
	nodes map[volRef]snapSummaryAggregate
	charged int // retained first/last keys plus conservative map entry charge
}

const snapSummaryMemoMax = 16384
const snapSummaryMemoMaxBytes = 8 << 20'''
assert base.count(old)==1
s=base.replace(old,new,1)
old='''	if len(m.nodes) < snapSummaryMemoMax {
		if m.nodes == nil {
			m.nodes = make(map[volRef]snapSummaryAggregate)
		}
		m.nodes[ref] = v
	}'''
new='''	// Native catalog keys may be long even though the number of nodes is
	// bounded. Account for both retained boundary strings and map overhead.
	charge := len(v.first) + len(v.last) + 128
	if len(m.nodes) < snapSummaryMemoMax && charge <= snapSummaryMemoMaxBytes-m.charged {
		if m.nodes == nil {
			m.nodes = make(map[volRef]snapSummaryAggregate)
		}
		m.nodes[ref] = v
		m.charged += charge
	}'''
assert s.count(old)==1;s=s.replace(old,new)
Path('studies/2634/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
