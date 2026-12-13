from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
begin=s.index('func (s *Store) maintSwap(')
a=s.index('\tvar idx []int32\n\ts.retire.mu.Lock()', begin)
b=s.index('\n\ts.retire.mu.Unlock()',a)
block=s[a:b]
assert block.count('for _, u := range carry.doomed')==1 and 'e.swapped = true' in block
stock=block.replace('\n\ts.retire.mu.Lock()', '').replace('range carry.doomed', 'range doomed').replace('s.retire.m[', 'retiring[')
helper='''// markSwapPackIndices is called under packMu and retire.mu, with one
// current locator snapshot. Large swaps scan the snapshot once; canceled
// retirements and already invisible locator rows remain excluded.
func markSwapPackIndices(st *packState, retiring map[[2]string]*retireEnt, doomed []packUsage) []int32 {
	if len(doomed) <= 8 || len(st.packs) <= 32 {
'''+stock+'''
		return idx
	}
	type identity struct { t tier; id string }
	active := make(map[identity]struct{}, len(doomed))
	for _, u := range doomed {
		k := [2]string{u.Tier, u.ID}
		if e := retiring[k]; e != nil {
			active[identity{u.tier, u.ID}] = struct{}{}
			e.swapped = true
		}
	}
	if len(active) == 0 {
		return nil
	}
	idx := make([]int32, 0, len(active))
	for i, p := range st.packs {
		if !st.isGone(uint32(i)) {
			if _, ok := active[identity{p.tier, p.id}]; ok {
				idx = append(idx, int32(i))
			}
		}
	}
	return idx
}

'''
repl='''	s.retire.mu.Lock()
	idx := markSwapPackIndices(st, s.retire.m, carry.doomed)'''
comment=s.rindex('// maintSwap takes',0,begin)
Path(sys.argv[2]).write_text(s[:comment]+helper+s[comment:a]+repl+s[b:])
