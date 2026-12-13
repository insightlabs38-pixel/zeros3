import json,sys
from pathlib import Path
sys.path.insert(0,str(Path(__file__).parent.parent/"ma2800"))
from summarize import summary

out=summary(sys.argv[1],"MA2798","current",("current","placebo","smaller","off"),6,("tiny","wide","natural"))
assert len(out)==16
print(json.dumps(out,indent=2))
