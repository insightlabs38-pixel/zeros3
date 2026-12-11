from pathlib import Path
r=Path(__file__).resolve().parent
g=r.parent/'ma1555'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go'
s=p.read_text()
s=s.replace('var ma1555Inline bool\n\n','')
s=s.replace('if ma1555Inline && lo == 0 && hi == len(owned) {','''// The owning reader waits for this one run anyway; waiters
		// on particular pages are still notified as bytes arrive.
		if lo == 0 && hi == len(owned) {''')
s=s.replace('ma1555FillRun','fillRemoteRun')
assert 'ma1555' not in s
p.write_text(s)
