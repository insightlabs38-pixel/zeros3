from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func zipReadRange(');b=s.index('// 16e4. Grouped authority',a);r=s[a:b]
old='''			za.ReadAt(one[:], segs[lo].plain) // load the batch's span before its workers start'''
assert r.count(old)==1
r=r.replace(old,'''			start := segs[lo].plain
			if lo == i && segs[lo].kind == zipSegStored && segs[lo].plainLen >= 256<<10 && off > segs[lo].out {
				// STORED bytes are directly addressable; the prefetched batch
				// need not touch the portion preceding the first range byte.
				start += off - segs[lo].out
			}
			if start < za.size {
				za.ReadAt(one[:], start)
			}''')
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
