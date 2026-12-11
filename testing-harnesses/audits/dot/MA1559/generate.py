from pathlib import Path
r=Path(__file__).resolve().parent
g=r.parent/'ma1556'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go'
s=p.read_text()
s=s.replace('var ma1556UsePool bool\n','').replace('ma1556WritePool','remoteDiskWriteScratch')
s=s.replace('if ma1556UsePool && len(data) <= 16<<10 {','''// WriteAt consumes this owned temporary buffer synchronously.
	if len(data) <= 16<<10 {''')
assert 'ma1556' not in s
p.write_text(s)
