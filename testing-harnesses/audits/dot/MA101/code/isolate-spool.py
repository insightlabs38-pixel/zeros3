from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("const repIXsortRunRecords")
z=s.index("// Port source: zeros3-z3/idxref/window.go",a)
t=s[a:z]
sort='"cmp";"slices"' if 'slices.SortFunc(s.index,' in t else '"sort"'
header='package main\nimport("bufio";"container/heap";"encoding/binary";"fmt";"io";"os";"path/filepath";'+sort+')\n'
x=s.index('func repIXbad('); y=s.index('\n}',x)+2
Path(sys.argv[2]).write_text(header+'var repIXErrFormat = fmt.Errorf("idxref: format")\n'+s[x:y]+'\n'+t)
