from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (m *authMigrator) deltaAddedBytes(')
j=s.index('\n// source returns',i)
k=s.index('func (m *authMigrator) process(i int, o *authObj)')
n=s.index('\nfunc ',k+6)
v=s[i:j]; w=s[j:n]
d='pins []int, comp *packCompressor)'
old='''			data, _ := comp.encode(piece)
			added += int64(len(data)) + packRecordBytes'''
ctor='\tcomp := newCompressor(!pol.PriceCurrentStorage)\n'
assert v.count(d)==v.count(old)==v.count(ctor)==1
assert v.count(', comp)')==2
expr='cached.pins, newCompressor(!pol.PriceCurrentStorage))'
assert w.count(expr)==1
v=v.replace(d,'pins []int)').replace(old,'''			price := int64(len(piece))
			if !m.pol.PriceCurrentStorage {
				price = packPriceLen(piece)
			}
			added += price + packRecordBytes''').replace(ctor,'').replace(', comp)',')')
w=w.replace(expr,'cached.pins)')
b.write_text(s[:i]+v+w+s[n:])
