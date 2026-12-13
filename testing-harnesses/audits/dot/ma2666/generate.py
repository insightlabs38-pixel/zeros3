from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(s,old,new):
    assert s.count(old)==1,(old,s.count(old))
    return s.replace(old,new)
s=edit(s,'// projectionTree keeps only the portable rows','''// projectionLevel stores wide levels in banks of sibling digests. An absent
// bank is indistinguishable from sixteen zero digests on the wire. Higher
// occupancy promotes once to the original contiguous representation.
type projectionLevel struct {
	dense [][32]byte
	banks map[int]*[namespaceProjectionWidth][32]byte
	size  int
}

// Never write this shared zero bank, including during dry folds.
var projectionZeroBank [namespaceProjectionWidth][32]byte

func (l *projectionLevel) bank(parent int) *[namespaceProjectionWidth][32]byte {
	if l.dense != nil {
		return (*[namespaceProjectionWidth][32]byte)(l.dense[parent*namespaceProjectionWidth:])
	}
	if row := l.banks[parent]; row != nil {
		return row
	}
	return &projectionZeroBank
}

func (l *projectionLevel) put(id int, sum [32]byte) {
	if l.dense != nil {
		l.dense[id] = sum
		return
	}
	parent := id / namespaceProjectionWidth
	slot := id % namespaceProjectionWidth
	bank := l.banks[parent]
	if bank == nil {
		if sum == ([32]byte{}) {
			return
		}
		bank = new([namespaceProjectionWidth][32]byte)
		l.banks[parent] = bank
	}
	bank[slot] = sum
	if sum == ([32]byte{}) && *bank == projectionZeroBank {
		delete(l.banks, parent)
	}
	if len(l.banks) > (l.size/namespaceProjectionWidth)*3/5 {
		l.dense = make([][32]byte, l.size)
		for id, b := range l.banks {
			copy(l.dense[id*namespaceProjectionWidth:], b[:])
		}
		l.banks = nil
	}
}

// projectionTree keeps only the portable rows''')
s=edit(s,'levels   [namespaceProjectionDepth + 1][][32]byte','levels   [namespaceProjectionDepth + 1]projectionLevel')
s=edit(s,'''	for level := range t.levels {
		t.levels[level] = make([][32]byte, 1<<(4*level))
	}''','''	for depth := range t.levels {
		level := &t.levels[depth]
		level.size = 1 << (4 * depth)
		if depth < 3 || len(t.leaves) >= level.size/namespaceProjectionWidth {
			level.dense = make([][32]byte, level.size)
		} else {
			level.banks = make(map[int]*[namespaceProjectionWidth][32]byte)
		}
	}''')
s=edit(s,'t.levels[namespaceProjectionDepth][n] = projectionLeaf(entries)','t.levels[namespaceProjectionDepth].put(n, projectionLeaf(entries))')
s=edit(s,'''	for level := namespaceProjectionDepth - 1; level >= 0; level-- {
		down := t.levels[level+1]
		for n := range t.levels[level] {
			t.levels[level][n] = projectionBranch(level, (*[namespaceProjectionWidth][32]byte)(down[n*namespaceProjectionWidth:]))
		}
	}''','''	for level := namespaceProjectionDepth - 1; level >= 0; level-- {
		down := &t.levels[level+1]
		up := &t.levels[level]
		if down.dense != nil {
			for n := range up.size {
				up.put(n, projectionBranch(level, down.bank(n)))
			}
		} else {
			for n, children := range down.banks {
				up.put(n, projectionBranch(level, children))
			}
		}
	}''')
s=edit(s,'return t.levels[0][0]','return t.levels[0].dense[0]')
s=edit(s,'t.levels[lvl][id] = sum','t.levels[lvl].put(id, sum)')
s=edit(s,'children := *(*[namespaceProjectionWidth][32]byte)(t.levels[lvl][start:])','children := *t.levels[lvl].bank(parent)')
s=edit(s,'ids := projectionIDs(&r, len(t.levels[level]))','ids := projectionIDs(&r, t.levels[level].size)')
s=edit(s,'children := t.levels[level+1][id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth]','children := t.levels[level+1].bank(id)')
Path(sys.argv[2]).write_text(s)
