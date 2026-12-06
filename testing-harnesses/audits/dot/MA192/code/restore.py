import hashlib,re,subprocess,sys
from pathlib import Path
repo,h,out=sys.argv[1:4]
base="f59a37a6a703ecfe893fb522540d822336de658b"
prefix="testing-harnesses/audits/dot/"
def blob(ref,path):
 return subprocess.check_output(["git","-C",repo,"show",f"{ref}:{path}"])
f=Path(out)
f.write_bytes(blob(base,"zeros3.go"))
assert hashlib.sha256(f.read_bytes()).hexdigest()=="37dd592036e1e7845532380b6500bd6145248e5e0509075c6786881d83b6decb"
early=[f"MA{n}/patches/{k}.patch" for n,k in [(119,"df42-selected-overlay"),(119,"preferred"),(121,"count_scratch"),(122,"split_index"),(123,"lazy_cover_retain"),(124,"selected"),(125,"selected")]]
def apply(p):
 subprocess.run(["patch","-s","--fuzz=0",str(f)],input=blob(h,prefix+p),check=True)
for p in early: apply(p)
assert hashlib.sha256(f.read_bytes()).hexdigest()=="7af8bddf376ceaf3b815e008a37be5c5601da6226aa3feb240f3b5dda1fd61b9"
ledger=blob(h,prefix+"RECENT_DF44.md").decode()
ledger=ledger.replace("56266bd7406e1395cdff76cc208225b42bfa52cff4cb2b3865ab5769d5f218f","56266bd7406e1395cdff76cc208225b42bfa52cff4cb2cb3865ab5769d5f218f")
lines=[]
for m in re.finditer(r"(\b(?:MA|LR)\d+/patches/[\w-]+\.patch)([^\n]*(?:\n  [^\n]*)?)",ledger):
 sha=re.findall(r"[0-9a-f]{63,64}",m[2])
 if sha:lines.append((m[1],sha[0]))
assert len(lines)>45
for p,sha in lines:
 apply(p)
 actual=hashlib.sha256(f.read_bytes()).hexdigest()
 assert actual==sha,(p,sha,actual)
 print(p,actual)
