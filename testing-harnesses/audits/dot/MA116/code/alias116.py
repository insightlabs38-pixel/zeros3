"""Share an already-built CLR row index for exact ordered table signatures."""
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
old='rowIdx   map[[2]int]*repIXClassIndex'
assert s.count(old)==1
s=s.replace(old,old+'\n\trowByTables map[uint64]*repIXClassIndex')
i=s.index("func (c *repCLCtx) rowIndexEx(")
j=s.index("\n}\n",i)+3
s=s[:i]+'''func (c *repCLCtx) rowIndexEx(set uint8, excl int) (*repIXClassIndex, error) {
	key := [2]int{int(set), excl}
	if ix, ok := c.rowIdx[key]; ok {
		return ix, nil
	}
	tables := repCLSetTables(set)
	candidates, seen := 1, 0
	var sig uint64
	for _, t := range tables {
		if t == excl {
			continue
		}
		// Preserve the original readiness contract, even for empty tables
		// or sets that share the resulting ordered candidates.
		if !c.ready[t] {
			return nil, repCLunsup("candidate set %d needs table %s", set, repCLTableName(t))
		}
		n := int(c.F.Tables[t].Rows)
		candidates += n
		if n != 0 {
			seen++
			sig = sig<<6 | uint64(t+1)
		}
	}
	// Ten six-bit positive table ordinals fit losslessly. More complicated
	// lists use the normal cache, never a lossy key or reordered candidates.
	if seen <= 10 {
		if ix := c.rowByTables[sig]; ix != nil {
			c.rowIdx[key] = ix
			return ix, nil
		}
	}
	handles := make([]int, 1, candidates)
	ids := make([]repIXIdentity, 1, candidates)
	ids[0] = repCLnullID
	for _, t := range tables {
		if t == excl {
			continue
		}
		for r := uint32(1); r <= c.F.Tables[t].Rows; r++ {
			handles = append(handles, t<<24|int(r))
			ids = append(ids, c.IDs[t][r-1])
		}
	}
	ix := c.classIndex(handles, ids)
	c.rowIdx[key] = ix
	if seen <= 10 {
		if c.rowByTables == nil {
			c.rowByTables = make(map[uint64]*repIXClassIndex)
		}
		c.rowByTables[sig] = ix
	}
	return ix, nil
}
''' + s[j:]
Path(b).write_text(s)
