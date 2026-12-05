from pathlib import Path
import json
import sys
mode=sys.argv[1]
def read(phase):
    return json.loads(Path(f"raw/cli-{mode}-{phase}.json").read_text())
a,b=read("cold"),read("warm")
different=False
for field in ("cdc_only","current","local","planned","changes"):
    x,y=a.get(field),b.get(field)
    if isinstance(x,dict) and x.keys()==y.keys():
        for key in x:
            if x[key]!=y[key]:
                different=True
                print(f"{field}.{key}: cold={x[key]!r} warm={y[key]!r}")
    elif x!=y:
        different=True
        print(field,"different")
hits=b["reuse"]["read_hits"]
print(f"equal_changes={a['changes']==b['changes']} warm_read_hits={hits}")
assert hits>0 and different==(mode=="stock")
