from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
start=s.index('func (s *Store) carryLivePacksOnce(')
stop=s.index('\n// repackStore opens',start)
f=s[start:stop]
f=f.replace('\tfor _, sp := range staged {\n\t\tvar info packInfo', '''	var small [8]carryPackID
	replaced := small[:0]
	if len(staged) > len(small) {
		replaced = make([]carryPackID, 0, len(staged))
	}
	for _, sp := range staged {
		var info packInfo''',1)
before='''		// A replacement identical to a doomed pack is that pack.
		for i, u := range doomed {
			if u.ID == info.id && u.tier == sp.t && skip[u.idx] {
				delete(skip, u.idx)
				doomed = append(doomed[:i:i], doomed[i+1:]...)
				break
			}
		}
	}
	if dest != nil {'''
after='''		replaced = append(replaced, carryPackID{info.id, sp.t})
	}
	// All successful publications are known. Only now reconcile identical
	// packs, preserving the old first-still-doomed match per identity.
	doomed = reconcileCarryPacks(doomed, skip, replaced, res.PacksKeptUnchanged > 0)
	if dest != nil {'''
assert f.count(before)==1
f=f.replace(before,after)
before='''	if res.PacksKeptUnchanged > 0 {
		doomed = slices.DeleteFunc(doomed, func(u packUsage) bool { return !skip[u.idx] })
	}
'''
assert f.count(before)==1
f=f.replace(before,'')
helper='''type carryPackID struct {
	id string
	t  tier
}

func reconcileCarryPacks(doomed []packUsage, skip map[int32]bool, replaced []carryPackID, compact bool) []packUsage {
	// In a small pass compare directly; avoid a new hash table unless
	// repeated scans of the selected source set are substantial.
	if len(replaced) <= 8 || len(doomed) <= 32 {
		for _, id := range replaced {
			for _, u := range doomed {
				if u.ID == id.id && u.tier == id.t && skip[u.idx] {
					delete(skip, u.idx)
					compact = true
					break
				}
			}
		}
	} else {
		counts := make(map[carryPackID]int, len(replaced))
		for _, id := range replaced {
			counts[id]++
		}
		for _, u := range doomed {
			id := carryPackID{u.ID, u.tier}
			if n := counts[id]; n > 0 && skip[u.idx] {
				delete(skip, u.idx)
				compact = true
				if n == 1 {
					delete(counts, id)
					if len(counts) == 0 {
						break
					}
				} else {
					counts[id] = n - 1
				}
			}
		}
	}
	if compact {
		return slices.DeleteFunc(doomed, func(u packUsage) bool { return !skip[u.idx] })
	}
	return doomed
}

'''
Path(sys.argv[2]).write_text(s[:start]+helper+f+s[stop:])
