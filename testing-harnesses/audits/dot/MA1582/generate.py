from pathlib import Path
r=Path(__file__).resolve().parent
for component in ("ma1540","ma1560","ma1579"):
 p=r.parent/component/'generate.py'
 exec(compile(p.read_text(),str(p),"exec"),{"__file__":str(r/'generate.py')})
