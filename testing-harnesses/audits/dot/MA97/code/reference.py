from pathlib import Path
import sys,re
f=Path(sys.argv[1]).read_text()
a=f.index("func repSNParse(");n=f.index("// Port source: zeros3-z3/thriftcompactz3/compact.go",a)
s=f[a:n]
for old in ("repSNParse","repSNuvLen","repSNMarshal","repSNUnmarshal","repSNcheckCopyForm","repSNReplay"):
 s=re.sub(r'\b'+old+r'\b','ma97Original'+old[5:],s)
Path(sys.argv[2]).write_text('package main\nimport ("encoding/binary";"fmt";"io")\n'+s)
