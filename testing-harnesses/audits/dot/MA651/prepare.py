from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
mode=argv[2]
assert mode in ('stock','filtered','clean')
i=s.index('func (s *Store) checkChunksProven(')
j=s.index('// remoteDeepStream:',i)
a=s[i:j]
begin=a.index('\tn := tbl.len()')
finish=a.index('\tvar mu sync.Mutex',begin)
stock=a[begin:finish]
assert 'where := make([]pos, n)' in stock and 'order := make([]uint32, n)' in stock
if mode!='stock':
    candidate='''	var order []uint32
	if proven != nil {
		pending := 0
		for _, ok := range proven {
			if !ok {
				pending++
			}
		}
		if pending == 0 {
			return nil, remote
		}
		type pendingChunk struct {
			i, pack uint32
			off uint64
		}
		left := make([]pendingChunk, 0, pending)
		st := s.packSnap()
		for i, ok := range proven {
			if !ok {
				p := pendingChunk{i: uint32(i)}
				if loc, ok := st.lookup(tbl.keys[i]); ok {
					p.pack, p.off = uint32(loc.pack)+1, loc.off
				}
				left = append(left, p)
			}
		}
		slices.SortFunc(left, func(a, b pendingChunk) int {
			return cmp.Or(cmp.Compare(a.pack, b.pack), cmp.Compare(a.off, b.off), cmp.Compare(a.i, b.i))
		})
		order = make([]uint32, pending)
		for i, p := range left {
			order[i] = p.i
		}
	} else {
'''
    candidate+=''.join('\t'+l if l.strip() else l for l in stock.replace('order := make(', 'order = make(',1).splitlines(keepends=True))
    candidate+='\t}\n'
    a=a[:begin]+candidate+a[finish:]
    a=a.replace('parallelForState(n, maintWorkers()', 'parallelForState(len(order), maintWorkers()',1)
    a=a.replace('''			if proven != nil && proven[i] {
				return
			}
''','',1)
if mode!='clean':
    a='var witnessSchedule651 func(int,int,int,time.Duration)\n\n'+a
    marker='\tvar order []uint32' if mode=='filtered' else '\tn := tbl.len()'
    assert marker in a
    a=a.replace(marker,'\tbeginSchedule := time.Now()\n'+marker,1)
    receipt='''	if witnessSchedule651 != nil {
		pending := tbl.len()
		for _, ok := range proven {
			if ok { pending-- }
		}
		witnessSchedule651(tbl.len(),len(order),pending,time.Since(beginSchedule))
	}
'''
    a=a.replace('\tvar mu sync.Mutex',receipt+'\tvar mu sync.Mutex')
    if mode=='filtered':
        a=a.replace('''		if pending == 0 {
			return nil, remote''','''		if pending == 0 {
			if witnessSchedule651 != nil {
				witnessSchedule651(tbl.len(),0,0,time.Since(beginSchedule))
			}
			return nil, remote''')
Path(argv[3]).write_text(s[:i]+a+s[j:])
