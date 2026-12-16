import hashlib,json,sys
from pathlib import Path
base,tail,trace=map(Path,sys.argv[1:])
proof=list(map(json.loads,trace.read_text().splitlines()))[-1]
def f(p):
 b=p.read_bytes();return dict(Path=str(p.resolve()),Sha=hashlib.sha256(b).hexdigest(),Size=len(b))
old,whole,new=f(base/'base.vortex'),f(base/'append-tail.vortex'),f(tail)
assert (old['Size'],whole['Size'],new['Size'],new['Sha'])==(proof['base'],proof['whole'],proof['tail'],proof['tail_sha'])
print(json.dumps([
 dict(Shape='append',Layout='monolith',Old=[old],Current=[whole]),
 dict(Shape='append',Layout='sealed-plus-tail',Old=[old],Current=[old,new])
]))
