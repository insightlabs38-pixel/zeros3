"""Generate separate old parser and coded route oracles."""
import re,sys
from pathlib import Path
src,out=map(Path,sys.argv[1:])
data=src.read_text()
headers="package main\nimport (\"encoding/binary\";\"io\";\"math/bits\")\n"
parts=[headers]
for name,k in (("(f *repCLFile) parseTables","parseTables"),("repCLEncodeCoded","repCLEncodeCoded"),("repCLDecodeCoded","repCLDecodeCoded")):
    lo=re.search(r"^func "+re.escape(name)+r"\(",data,re.M).start()
    hi=lo+re.search(r"^}\n",data[lo:],re.M).end()
    item=data[lo:hi].replace(k+"(",k+"Before120(",1)
    parts.append(item)
out.write_text("\n".join(parts))
