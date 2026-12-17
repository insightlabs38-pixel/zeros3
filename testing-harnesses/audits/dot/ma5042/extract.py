#!/usr/bin/env python3
from pathlib import Path
import ast
import hashlib
import sys

base,out=map(Path,sys.argv[1:])
gen=Path("ma5038/generate.py").read_bytes()
assert hashlib.sha256(gen).hexdigest()=="6ae25badf59941e9d62aa4f15d71b03bbbabab93fe4e2befe2db4ff4f0abb026"
parsed=ast.parse(gen)
match=[x.value for x in parsed.body if isinstance(x,ast.Assign) and
       any(isinstance(t,ast.Name) and t.id=="comparison" for t in x.targets)]
assert len(match)==1
compare=ast.literal_eval(match[0])
if Path("ma5038/src/zeros3.go").is_file():
    exact=Path("ma5038/src/zeros3.go").read_text()
    assert compare.strip() in exact
b=base.read_text()
i=b.index("type retireEnt struct {")
j=b.index("\n}\n",i)+3
out.write_text('package ma5042\nimport ("cmp";"strings")\n'+b[i:j]+"\n"+compare)
