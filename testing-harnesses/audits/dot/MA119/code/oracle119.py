"""Extract independent old String census and slot-boundary functions."""
from pathlib import Path
import re,sys
i,o=map(Path,sys.argv[1:])
s=i.read_text()
parts=["package main\n\nimport \"sort\"\n"]
for k in ("repCLstrExtra","repCLcheckSlots"):
    a=re.search(r"^func "+k+r"\(",s,re.M).start()
    b=re.search(r"^}\n",s[a:],re.M).end()
    parts.append(s[a:a+b].replace("func "+k+"(","func "+k+"Before119(",1))
o.write_text("\n".join(parts))
