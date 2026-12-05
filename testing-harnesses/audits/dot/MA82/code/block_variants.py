#!/usr/bin/env python3
from pathlib import Path
import sys
def select(path,name,repl):
 s=Path(path).read_text()
 a=s.index("func "+name+"(")
 b=s.index("\n}\n",a)+3
 return s[a:b].replace("func "+name+"(","func "+repl+"(",1)
out='package main\nimport ("bytes";"slices")\n'+select(sys.argv[1],"hcLz4z3DecodeH","ma82DecodeTrial")+select(sys.argv[2],"hcLz4z3BuildH","ma82BuildTrial")
Path(sys.argv[3]).write_text(out)
