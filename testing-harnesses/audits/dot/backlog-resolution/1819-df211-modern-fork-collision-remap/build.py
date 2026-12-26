from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''	if ours.root.old() || theirs.root.old() { // both numbered on from the same place
		for _, n := range slices.Sorted(maps.Keys(m.t.made)) {
			if _, ok, err := m.o.v.get(ftKey(n, ftKindInode)); err != nil {
				return nil, err
			} else if ok {
				x := m.number()
				delete(m.t.made, n)
				delete(m.t.mod, n)
				m.t.made[x], m.t.mod[x], m.anew = true, true, true
				m.t.alias(x, n)
			}
		}
	}'''
b='''	renumber := func(n uint64) {
		x := m.number()
		delete(m.t.made, n)
		delete(m.t.mod, n)
		m.t.made[x], m.t.mod[x], m.anew = true, true, true
		m.t.alias(x, n)
	}
	if ours.root.old() || theirs.root.old() { // both numbered on from the same place
		for _, n := range slices.Sorted(maps.Keys(m.t.made)) {
			if _, ok, err := m.o.v.get(ftKey(n, ftKindInode)); err != nil {
				return nil, err
			} else if ok {
				renumber(n)
			}
		}
	} else {
		// The disjoint random branch ranges are not a proof: both may
		// independently have made the same inode number after the base.
		// Use the same remapping as the old-fork compatibility path.
		// Sort only actual collisions; ordinary fresh ranges do no lookup.
		var collisions []uint64
		for n:=range m.t.made {if m.o.made[n] {collisions=append(collisions,n)}}
		slices.Sort(collisions)
		for _,n:=range collisions {renumber(n)}
	}'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
