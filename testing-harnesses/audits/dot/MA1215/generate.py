from pathlib import Path
q=Path(__file__).resolve().parent/'src'
p=q/'zeros3.go';s=p.read_text()
a=s.index('func buildRemoteReadIndex(')
b=s.index('\n// parseRemoteReadIndex',a)
f=s[a:b]
(q/'ma1215_stock_test.go').write_text('package main\nimport("crypto/sha256";"encoding/hex";"encoding/binary";"fmt";"io";"slices")\n'+f.replace('func buildRemoteReadIndex(', 'func ma1215StockBuildRemoteReadIndex(',1))
for x,y in [
('''tbl := make([]byte, packBlockHeader+n*packBlockEntry)
			if len(tbl) > int(e.stored) {''','''tableBytes := packBlockHeader+n*packBlockEntry
			if tableBytes > int(e.stored) {'''),
('''if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {''','''data = slices.Grow(data,tableBytes)[:start+tableBytes]
			tbl := data[start:]
			if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {'''),
('\n\t\t\tdata = append(data, tbl...)',''),
('rec := make([]byte, e.stored)','''n := int(e.stored)
			data = slices.Grow(data,n)[:start+n]
			rec := data[start:]'''),
('\n\t\t\tdata = append(data, rec...)',''),
]:
 assert f.count(x)==1,x
 f=f.replace(x,y,1)
p.write_text(s[:a]+f+s[b:])
