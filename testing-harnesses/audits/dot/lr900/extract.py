"""Extract exact frozen engine reference and streaming cut function."""
from pathlib import Path
import re,sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
names=["cdcMinChunkSize","cdcTargetChunkSize","cdcMaxChunkSize","cdcMaskS","cdcMaskL","cdcGearSeed","cdcMaskLookback"]
const=[]
for k in names:
    rows=re.findall(r"^\s*(?:const +)?"+k+r"\s*=\s*([^\n/]+(?:/CDCv1/GearTable\"|))",s,re.M)
    if k=="cdcGearSeed":
        rows=re.findall(r'^\s*cdcGearSeed\s*=\s*("[^"]+")',s,re.M)
    assert len(rows)==1,(k,rows)
    const.append(f"{k} = {rows[0].strip()}")
lo=s.index("var gearTable = buildGearTable()");hi=s.index("// cdcMaskLookback",lo)
base=s[lo:hi]
i=base.index("func cdcCut(");j=base.index("// cdcScan rolls",i)
clone=base[i:j].replace("func cdcCut(","func cdcCutUsing(scan func([]byte,uint64,uint64)(int,uint64), ").replace("cdcScan(","scan(")
assert clone.count("scan(")==2
b.write_text('package cdc\nimport("crypto/sha256";"encoding/binary";"fmt")\nconst (\n'+"\n".join(const)+"\n)\n"+base+clone)
