import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('var (\n\trepGGErrFormat');z=s.index('// ---- Q9 DRAFT ONLY: model recipe adapter',a)
(d/'stock.go').write_text('package main\nimport("errors";"fmt";"io";"encoding/binary";"math";"math/bits";"sort")\n'+s[a:z])
a=s.index('func repMDunplane(');z=s.index('// Port source: zeros3-z3/repz3/kinds/model.go\n// ModelOp is',a)
(d/'planes.go').write_text('package main\n'+s[a:z])
