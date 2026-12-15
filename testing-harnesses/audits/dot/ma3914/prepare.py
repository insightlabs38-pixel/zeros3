from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s="""package main
import ("bytes";"context";"encoding/binary";"fmt";"testing")
var ma3858Mode int
"""
b.write_text(s+a.read_text())
