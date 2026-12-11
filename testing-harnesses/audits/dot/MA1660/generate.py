from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func collectOwnedTxnUnits(');b=s.index('func txnUnitsOf(',a)
q=s[a:b]
r=q.replace('collectOwnedTxnUnits(', 'collectOwnedTxnUnitsCompact(')
x=r.index('\ttype candidate struct');y=r.index('\tvar verifier',x)
r=r[:x]+'''	var units []txnUnit
	var offsets []uint64
'''+r[y:]
r=r.replace('candidates = append(candidates, candidate{u, e.off})','units = append(units,u)\n\t\toffsets = append(offsets,e.off)')
x=r.index('\tn := 0')
r=r[:x]+'''	n, _ := slices.BinarySearch(offsets,uint64(sc.valid))
	clear(units[n:])
	if n == 0 { return nil,nil }
	return units[:n],nil
}

'''
assert r!=q and r.count('offsets = append')==1
s=s[:b]+r+s[b:]
s=s.replace('var ma1659Trial bool','var ma1659Trial bool\nvar ma1660Trial bool')
s=s.replace('us, err := collectOwnedTxnUnits(memo, path, key, tag)','''var us []txnUnit
			var err error
			if ma1660Trial {
				us, err = collectOwnedTxnUnitsCompact(memo, path, key, tag)
			} else {
				us, err = collectOwnedTxnUnits(memo, path, key, tag)
			}''')
p.write_text(s)
