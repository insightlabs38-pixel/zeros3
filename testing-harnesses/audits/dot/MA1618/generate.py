from pathlib import Path
r=Path(__file__).resolve().parent;g=r.parent/'ma1616'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
s=s.replace('var ma1614Mode int\n','')
x='''	if ma1614Mode&1!=0 {
		index=slices.Grow(index,(len(refs)+journalPartPageRows-1)/journalPartPageRows*sha256.Size)
	}'''
assert s.count(x)==1
s=s.replace(x,'''	index=slices.Grow(index,(len(refs)+journalPartPageRows-1)/journalPartPageRows*sha256.Size)''')
s=s.replace('if ma1614Mode&1!=0 {leaf=slices.Grow(leaf,len(page)*journalPartPageRow)}','leaf=slices.Grow(leaf,len(page)*journalPartPageRow)')
x='''		var prior []byte
		if ma1614Mode&4!=0 {
			prior,err=ma1616ReadPage(path,len(body),&existing)
		} else {prior,err=readBoundedFile(path,journalPartPageLimit)}'''
assert s.count(x)==1
s=s.replace(x,'''		prior,err:=readMultipartPageExact(path,len(body),&existing)''')
x='''if ma1614Mode&4!=0&&expected>0 {body,err=ma1616ReadPage(path,expected,&leaf)'''
assert s.count(x)==1
s=s.replace(x,'''if expected>0 {body,err=readMultipartPageExact(path,expected,&leaf)''')
a=s.index('\t\tif ma1614Mode&2!=0 {')
b=s.index('\n\t\t} else {',a)
c=s.index('\n\t}\n\tif len(refs) != count',b)
inner=s[a+len('\t\tif ma1614Mode&2!=0 {\n'):b]
s=s[:a]+inner+s[c:]
s=s.replace('ma1616ReadPage','readMultipartPageExact')
assert 'ma1614' not in s and 'ma1616' not in s
p.write_text(s)
