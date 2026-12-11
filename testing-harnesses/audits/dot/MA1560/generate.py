from pathlib import Path
r=Path(__file__).resolve().parent
for component in ("ma1545","ma1550","ma1552","ma1557","ma1558","ma1559"):
 p=r.parent/component/'generate.py'
 exec(compile(p.read_text(),str(p),"exec"),{"__file__":str(r/'generate.py')})
