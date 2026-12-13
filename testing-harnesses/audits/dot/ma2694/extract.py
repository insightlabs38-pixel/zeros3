from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type bundleChunkDesc struct')
b=s.index('// bundleManifestRef',a)
lines=s[a:b]
Path(sys.argv[2]).write_text('package main\nimport ("bytes";"slices";"fmt")\nfunc bundleErr(f string,a ...any)error{return fmt.Errorf(f,a...)}\n'+lines)
