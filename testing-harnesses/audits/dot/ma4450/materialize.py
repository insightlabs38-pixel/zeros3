"""Regenerate just the pinned LR1066 fixture inputs for native integration."""
import importlib.util
from pathlib import Path
import sys
here=Path(__file__).resolve().parent
prior=here.parent/"lr1066/replay.py"
src=prior.read_text()
spot="            prior={x[2] for x in old}"
assert src.count(spot)==1
src=src.replace(spot,'''            fixtures.append(dict(shape=shape,layout=label,old=[dict(path=str(x[0]),sha=x[2],size=x[1]) for x in old],
                                 current=[dict(path=str(x[0]),sha=x[2],size=x[1]) for x in new]))
'''+spot)
space={"__file__":str(prior),"__name__":"materialized_lr1066","fixtures":[]}
exec(compile(src,str(prior),"exec"),space)
target=Path(sys.argv[1]);target.mkdir(exist_ok=True)
space["main"](target)
assert len(space["fixtures"])==6
(target/"manifest.json").write_text(space["json"].dumps(space["fixtures"],indent=2)+"\n")
