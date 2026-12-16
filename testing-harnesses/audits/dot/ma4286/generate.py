#!/usr/bin/env python3
from pathlib import Path
from sys import argv
p,d,test=map(Path,argv[1:])
s=p.read_text()
i=s.index('func ncNumcore_rebuild(')
j=s.index('// =============================================================================',i)
old=s[i:j]
test.write_text('package main\nimport "context"\n'+old.replace('func ncNumcore_rebuild(', 'func ma4286StockRebuild(',1))
m='''			pred, e := ncNumcore_predWindow(t.P, cd, b, k*t.Win, n, t.Cols)
			if e != nil {
				return e
			}'''
assert old.count(m)==1
new=old.replace(m,'''			var pred []byte
			if ma4286Mode&2 != 0 && wd.Mode == ncNumcoreMPred && wd.Coder == ncNumcoreCNRC && wd.Narrow == 0 && t.P == nil && b.DT == cd && len(b.Data) == n*w {
				pred = b.Data
			} else {
				pred, e = ncNumcore_predWindow(t.P, cd, b, k*t.Win, n, t.Cols)
				if e != nil {
					return e
				}
			}''')
m='''				if err == nil {
					words = ncNumcoreApplyResidual(ncNumcoreRKey, w, resid, pred)
				}'''
assert new.count(m)==1
new=new.replace(m,'''				if err == nil {
					if ma4286Mode&1 != 0 && wd.Coder == ncNumcoreCNRC && wd.Narrow == 0 && len(resid) == len(dst) && len(pred) == len(dst) && w == u {
						ncNumcoreApplyResidualInto(ncNumcoreRKey, w, resid, pred, dst)
						return nil
					}
					words = ncNumcoreApplyResidual(ncNumcoreRKey, w, resid, pred)
				}''')
s=s[:i]+new+s[j:]
i=s.index('func ncNumcoreApplyResidual(')
j=s.index('\n}',i)+2
old=s[i:j]
m='\tout := make([]byte, len(resid))\n'
assert old.count(m)==1 and old.endswith('}\n\treturn out\n}')
new=old.replace(m,m+'''	ncNumcoreApplyResidualInto(res, w, resid, pred, out)
	return out
}

func ncNumcoreApplyResidualInto(res ncNumcoreResidual, w int, resid, pred, out []byte) {
''',1)
new=new.removesuffix('\n\treturn out\n}')+'\n}'
s=s[:i]+new+s[j:]
d.write_text(s)
