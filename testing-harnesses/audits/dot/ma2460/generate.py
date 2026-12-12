from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
start=s.index('func planWhole(');end=s.index('\ntype wholeFarEnt',start)
old=s[start:end]
x='\n\t}\n\treturn p\n}'
assert old.count(x)==1
new=old.replace(x,'''
		// Every resident has exactly one current next-use record. Bound
		// stale heap entries even if no byte-budget eviction is needed.
		if len(far) > 512 && len(far)-len(keptNext) > len(keptNext) {
			n := 0
			for _, e := range far {
				if kept[e.c] >= 0 && keptNext[e.c] == e.next {
					far[n] = e
					n++
				}
			}
			far = far[:n]
			heap.Init(&far)
		}
	}
	return p
}''')
p.write_text(s[:start]+new+s[end:])
if len(sys.argv)>2:
    marker='\n\t}\n\treturn p\n}'
    assert old.count(marker)==1 and new.count(marker)==1
    def measured(fn,name):
        point='\n\t\tnu := next[q]'
        before='\n\t\t// Every resident' if name.endswith('Candidate') else marker
        assert fn.count(point)==1 and fn.count(before)==1
        # Record peak before compaction, including all valid and stale entries.
        return fn.replace('func planWhole(',f'func {name}(',1).replace('budget int64)', 'budget int64, peak *int)',1).replace(before, '\n\t\t*peak = max(*peak, len(far))'+before)
    a=old.replace('func planWhole(', 'func ma2460Stock(',1)
    Path(sys.argv[2]).write_text('package main\nimport ("cmp"; "container/heap"; "maps"; "math"; "slices")\n'+a+measured(old,'ma2460MeasuredStock')+measured(new,'ma2460MeasuredCandidate'))
