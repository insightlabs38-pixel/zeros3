from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func ma4090Footprint(')
b=s.index('func ma4090Fixture(',a)
m=s.index('func ma4090Depth(',b)
n=s.index('func TestMA4090ReferenceRetirement(',m)
Path(sys.argv[2]).write_text('package main\nimport ("io/fs";"os";"path/filepath";"syscall";"testing")\n'+(s[a:b]+s[m:n]).replace('4090','4118'))
