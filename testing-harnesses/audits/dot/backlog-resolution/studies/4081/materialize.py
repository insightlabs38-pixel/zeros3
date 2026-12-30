from pathlib import Path
import sys,difflib
p=Path(sys.argv[1]);old=p.read_text()
a=old.index('// ReadORCIntegerRowGroup conservatively verifies')
b=old.index('// ---- protocol buffers',a)
s=old[:a]+Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n\n'+old[b:]
Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
# exact original API oracle compiled as test-only independent function.
oldfunc=old[a:b].replace('func ReadORCIntegerRowGroup(','func stockReadORCIntegerRowGroup4081(')
Path(__file__).with_name('stock_oracle_test.go').write_text('package main\nimport("context";"fmt";"io";"math";"slices";"encoding/binary")\n'+oldfunc)
