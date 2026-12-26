import pathlib,sys,difflib
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text()
a=s.index('func (b *repGGreader) skipString(');z=s.index('// Port source: zeros3-z3/ggufz3/gguf.go\n// Parse reads the structure',a)
old=s[a:z];new=old.replace('skipString(lim repGGLimits, keep int)', 'skipString(lim repGGLimits, keep int, materialize bool)').replace('s, err := b.need(int64(n))\n\t\treturn string(s), err','s, err := b.need(int64(n))\n\t\tif !materialize {\n\t\t\treturn "", err\n\t\t}\n\t\treturn string(s), err').replace('b.skipString(lim, 256)', 'b.skipString(lim, 256, depth == 0)')
assert new!=old and new.count('materialize')==2
out=s[:a]+new+s[z:]
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
r=s.index('type repGGreader struct');e=s.index('// Port source: zeros3-z3/ggufz3/gguf.go\n// Segment is one piece',r)
stock=s[r:e].replace('repGGreader','stockGGReader1884').replace('repGGParse(','stockGGParse1884(')
(d/'stock_oracle_test.go').write_text('package main\nimport("fmt";"io";"encoding/binary";"math";"sort")\n'+stock+'\n')
