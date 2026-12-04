from pathlib import Path
import sys

p = Path("zeros3.go")
s = p.read_text()
def edit(old, new):
    global s
    assert s.count(old) == 1, old
    s = s.replace(old, new)

if sys.argv[1] == 'stream':
    edit('br   *bufio.Reader\n\tnext uint32 // rows consumed from the file',
         'br   *bufio.Reader\n\trow  [locRunRow]byte // reused for the lifetime of the streaming cursor\n\tnext uint32 // rows consumed from the file')
    edit('func (c *runCursor) read() bool {\n\tvar row [locRunRow]byte', 'func (c *runCursor) read() bool {')
    edit('io.ReadFull(c.br, row[:])', 'io.ReadFull(c.br, c.row[:])')
    edit('getLocRunRow(row[:], &c.pend)', 'getLocRunRow(c.row[:], &c.pend)')
elif sys.argv[1] == 'ordinal':
    edit('func (q ordinalMergeQueue) Less(i, j int) bool { return ordinalRowCmp(q[i].row, q[j].row) < 0 }',
'''func (q ordinalMergeQueue) Less(i, j int) bool { return ordinalMergeLess(q[i], q[j]) }

// Most digest pairs differ in their first word; compare the ordinal only
// for equal digests. Both keys use the original spill ordering.
func ordinalMergeLess(a, b *ordinalRunReader) bool {
	x, y := binary.BigEndian.Uint64(a.row[:8]), binary.BigEndian.Uint64(b.row[:8])
	if x != y {
		return x < y
	}
	if c := bytes.Compare(a.row[8:32], b.row[8:32]); c != 0 {
		return c < 0
	}
	return binary.LittleEndian.Uint32(a.row[32:]) < binary.LittleEndian.Uint32(b.row[32:])
}

// Only the root changes after a read. Sift it down without heap.Interface
// dispatch, preserving the left-child and equal-key behavior of heap.Fix.
func (q ordinalMergeQueue) fixRoot() {
	p := q[0]
	i := 0
	for {
		child := 2*i + 1
		if child >= len(q) {
			break
		}
		if right := child + 1; right < len(q) && ordinalMergeLess(q[right], q[child]) {
			child = right
		}
		if !ordinalMergeLess(q[child], p) {
			break
		}
		q[i] = q[child]
		i = child
	}
	q[i] = p
}''')
    edit('heap.Fix(&active, 0)', 'active.fixRoot()')
elif sys.argv[1] == 'bind':
    edit('''func (rs *locRunSet) bind(files []packInventoryFile) (*packState, []packInventoryFile, error) {''','''func (rs *locRunSet) bind(files []packInventoryFile) (*packState, []packInventoryFile, error) {
	// With no named run, the entire inventory is uncovered. Preserve
	// ownership of the returned slice because loadState writes its hints.
	if len(rs.man.Runs) == 0 {
		return &packState{}, slices.Clone(files), nil
	}''')
    edit('''		rows, want int
		ok         bool
	}
	accts := map[locPackKey]*acct{}''','''		rows, want int
		to         uint32
		seen, ok   bool
	}
	accts := make([]acct, len(files))''')
    edit('''			a := accts[key]
			if a == nil {
				a = &acct{want: locIndexedRecords(&p.info)}
				if fi, ok := byKey[key]; ok {
					v, size, err := rs.identity(key.t, key.id, files[fi].path)
					a.ok = err == nil && size == p.info.size && v.indexCRC == p.indexCRC && int(v.count) == p.info.records
				}
				accts[key] = a
			}''','''			fi, found := byKey[key]
			if !found {
				continue
			}
			a := &accts[fi]
			if !a.seen {
				a.seen, a.want, a.to = true, locIndexedRecords(&p.info), locRunDropped
				v, size, err := rs.identity(key.t, key.id, files[fi].path)
				a.ok = err == nil && size == p.info.size && v.indexCRC == p.indexCRC && int(v.count) == p.info.records
			}''')
    edit('num := map[locPackKey]uint32{}\n\tfor _, r := range runs {', 'for _, r := range runs {')
    edit('''			if a := accts[key]; !a.ok || a.rows != a.want {''','''			fi, found := byKey[key]
			if !found || !accts[fi].ok || accts[fi].rows != accts[fi].want {''')
    edit('''			to, ok := num[key]
			if !ok {''','''			to := accts[fi].to
			if to == locRunDropped {''')
    edit('''				num[key] = to
				info := p.info
				info.path = files[byKey[key]].path''','''				accts[fi].to = to
				info := p.info
				info.path = files[fi].path''')
    edit('''	for _, f := range files {
		if _, ok := num[locPackKey{f.t, strings.TrimSuffix(f.name, packFileSuffix)}]; !ok {
			uncovered = append(uncovered, f)
		}
	}''','''	for i, f := range files {
		if !accts[i].ok || accts[i].to == locRunDropped {
			uncovered = append(uncovered, f)
		}
	}''')
elif sys.argv[1] == 'cursor-status':
    edit('''			cursors[i] = newLevelCursor(ix)
		}
		restart := false''','''			cursors[i] = newLevelCursor(ix)
			if c := cursors[i]; c.err() != nil {
				// No rows have been yielded from this cursor. Restart it
				// from the fallback before selecting a first digest.
				c.run.lv.rebuild(c.err())
				cursors[i] = newLevelCursor(ix)
			}
		}
		restart := false''')
    edit('''		cursors[i] = newLevelCursor(ix) // a damaged run (repair) streams its rebuilt level
		bound += ix.size()''','''		cursors[i] = newLevelCursor(ix) // a damaged run (repair) streams its rebuilt level
		if c := cursors[i]; c.err() != nil {
			c.run.lv.rebuild(c.err())
			return nil, c.err()
		}
		bound += ix.size()''')
else:
    raise SystemExit("unknown variant")
p.write_text(s)
