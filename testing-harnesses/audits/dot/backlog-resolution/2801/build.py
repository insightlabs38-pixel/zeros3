from pathlib import Path
import difflib
s=Path('/tmp/zs-base235/zeros3.go').read_text()
# Share identical helper implementation with #612, but this is *not* its
# threshold recount patch: independent owner baseline and separate policy.
p=Path('studies/2798/build.py').read_text()
a=p.index("helper='''")+len("helper='''")
b=p.index("'''\nx=s[:at]",a)
helper=p[a:b]
at=s.index('// foldNow decides whether a commit')
x=s[:at]+helper+s[at:]
old='\tclean bool   // the next commit folds whatever it costs'
assert x.count(old)==1
x=x.replace(old,old+'\n\tretainOne bool // explicit ordinary batch keep-one retention; price fold debt for this writer',1)
a=x.index('func (t *FileTree) foldNow()')
needle='\tlimit := ftFoldFactor * n'
at=x.index(needle,a)
x=x[:at]+x[at:].replace(needle,'''	limit := ftFoldFactor * n
	if t.retainOne && t.dead/4 > limit {
		// A batch that explicitly retires older generations can benefit
		// from a smaller head closure. Count actual shadowed extent rows,
		// not cumulative edit debt; keep the normal cost gate on error.
		if debt, err := v.ftShadowDebt(ftDeadBytes + 1); err == nil {
			limit = max(limit, debt/4)
		}
	}''',1)
a=x.index('func (s *Store) FileTreeApply(')
needle='\tif opt.plan != nil {'
at=x.index(needle,a)
x=x[:at]+x[at:].replace(needle,'''	// Respect table or other explicit fold plans instead of overriding them.
	t.retainOne = opt.Keep == 1 && opt.plan == nil
	if opt.plan != nil {''',1)
Path('studies/2801/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),x.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
