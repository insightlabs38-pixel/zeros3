"""Materialize just two physical files from the already pinned LR1074 generator."""
from pathlib import Path
import sys
here=Path(__file__).resolve().parent
prior=here.parent/"lr1074/replay_generated.py"
s=prior.read_text()
s=s[:s.index("\n    # Make sure")]
s=s.replace('layouts=("arrival-nobloom","arrival-bloom","cluster-nobloom","cluster-bloom")','layouts=("arrival-bloom","cluster-bloom")')
s=s.replace("for d in range(2):","for d in range(1):").replace("for j in range(4):","for j in range(1):")
s=s.replace("for m in (dm,fm):","for m in (dm,):")
space={"__file__":str(prior),"__name__":"bloom_files_only"}
exec(compile(s,str(prior),"exec"),space)
out=Path(sys.argv[1]);out.mkdir(exist_ok=True)
space["main"](out)
assert len(list(out.glob("*.parquet")))==2
