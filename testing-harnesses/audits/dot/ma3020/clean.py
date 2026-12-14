from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func diffObjects(")
b=s.index("// printObjectDiff",a)
n=s.index("func ma3018CancelableDiff(",a)
q=s[n:b].replace("ma3018CancelableDiff","diffObjects",1)
q=q.replace("\tif errA != nil {","\t// B cannot affect the selected error here; its private request\n\t// context is canceled before returning.\n\tif errA != nil {",1)
q=q.replace("\\t","\t").replace("\\n","\n")
assert "ma3018" not in q
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
