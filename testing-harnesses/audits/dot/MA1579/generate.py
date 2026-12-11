from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func buildRemoteReadIndex(')
b=s.index('// parseRemoteReadIndex validates',a)
f=s[a:b]
x='''			tbl := make([]byte, packBlockHeader+n*packBlockEntry)
			if len(tbl) > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {'''
y='''			tblBytes := packBlockHeader + n*packBlockEntry
			if tblBytes > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			// Fill the output region directly. This table is retained only
			// after the same shape validation as the staged record.
			data = slices.Grow(data, tblBytes)[:len(data)+tblBytes]
			tbl := data[start:]
			if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {'''
assert f.count(x)==1
f=f.replace(x,y).replace('\n\t\t\tdata = append(data, tbl...)\n','\n')
x='''			rec := make([]byte, e.stored)
			if _, err := f.ReadAt(rec, int64(e.off)); err != nil {
				return nil, err
			}
			data = append(data, rec...)'''
y='''			data = slices.Grow(data, int(e.stored))[:len(data)+int(e.stored)]
			if _, err := f.ReadAt(data[start:], int64(e.off)); err != nil {
				return nil, err
			}'''
assert f.count(x)==1
f=f.replace(x,y)
p.write_text(s[:a]+f+s[b:])
