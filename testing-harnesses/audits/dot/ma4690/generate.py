"""Copy exact DF121 wire DTOs into a small, isolated Go geometry harness."""
import re
import sys
from pathlib import Path

s=Path(sys.argv[1]).read_text()
result=[]
for name in ("nsBatchOutcome","nsBatchReply","syncErrorBody"):
    p=re.search(r"^type "+name+r" struct \{\n.*?^\}",s,re.M|re.S)
    if p is None:
        raise SystemExit(name)
    result.append(p[0])
Path(sys.argv[2]).write_text("package main\nimport \"encoding/json\"\n\n"+"\n\n".join(result)+"\n")
