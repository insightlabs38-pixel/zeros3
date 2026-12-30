from pathlib import Path
import sys,difflib
p=Path(sys.argv[1]);old=p.read_text();a=old.index('func (p *repGTPack) Resolve()');b=old.index('// Port source:',a);f=old[a:b]
needle='\t\t\t\tstack = stack[:len(stack)-1]';assert f.count(needle)==1
s=old[:a]+f.replace(needle,'\t\t\t\tstack[len(stack)-1] = frame{}\n'+needle)+old[b:]
Path(__file__).with_name('stock_oracle_test.go').write_text('package main\n'+f.replace('func (p *repGTPack) Resolve()','func (p *repGTPack) stockResolve4091()'))
Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
