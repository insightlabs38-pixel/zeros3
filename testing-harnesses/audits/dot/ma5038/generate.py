#!/usr/bin/env python3
from pathlib import Path
import sys
p,out=map(Path,sys.argv[1:])
s=p.read_text()
auth=s.index("func (r *retireSet) unlinkSwapped(")
start=s.index("\tfor _, k := range slices.SortedFunc(maps.Keys(r.m)",auth)
end=s.index("\t\tfireTestHook(hookMaintBeforePackUnlink)",start)
expected='''	for _, k := range slices.SortedFunc(maps.Keys(r.m), func(a, b [2]string) int { return cmp.Compare(a[0]+a[1], b[0]+b[1]) }) {
		e := r.m[k]
		if !e.swapped {
			continue
		}
'''
assert s[start:end]==expected
assert "func compareRetirePathKeys(" not in s
comparison='''// compareRetirePathKeys preserves the old concatenated key order.
// Standard tiers are prefix-free; future tier names may not be.
func compareRetirePathKeys(a, b [2]string) int {
	if a[0] == b[0] {
		return cmp.Compare(a[1], b[1])
	}
	if strings.HasPrefix(a[0], b[0]) || strings.HasPrefix(b[0], a[0]) {
		return cmp.Compare(a[0]+a[1], b[0]+b[1])
	}
	return cmp.Compare(a[0], b[0])
}

'''
ready='''	// Hold retire.mu across readiness, order and unlinks, as before.
	var ready [][2]string
	for k, e := range r.m {
		if e.swapped {
			ready = append(ready, k)
		}
	}
	slices.SortFunc(ready, compareRetirePathKeys)
	for _, k := range ready {
		e := r.m[k]
'''
out.write_text(s[:auth]+comparison+s[auth:start]+ready+s[end:])
