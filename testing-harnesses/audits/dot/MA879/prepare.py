from pathlib import Path
import re,subprocess,shutil
d=Path("ma879")
mk=Path("ma877/qualify.exit")
upgrade=mk.is_file() and mk.read_text().strip()=="0"
patch=Path("ma877/df63-sst-head-pristine.patch" if upgrade else "ma866/df63-sst-range-parse-once.patch")
s=patch.read_text()
cuts=re.split(r"(?m)(?=^@@ )",s)
stamps=[x for x in cuts[1:] if " BEGIN rgProducerSource" in x and "const rgProducerSource" in x]
assert len(stamps)==1 and len(cuts)>2
q=(cuts[0]+"".join(x for x in cuts[1:] if x not in stamps)).encode()
(d/"tmp/substantive.patch").write_bytes(q)
shutil.copyfile(d/"pristine/zeros3.go",d/"source/zeros3.go")
print("candidate","MA877" if upgrade else "MA866",patch,flush=True)
subprocess.run(["patch","--batch","--fuzz=0","-d","ma879/source","-p1"],input=q,check=True)
if upgrade:
 for f in ("ma877_test.go","ma877_signed_test.go"):
  shutil.copyfile(Path("ma877/source")/f,d/"source"/f)
else:
 shutil.copyfile("ma866/source/ma866_test.go",d/"source/ma866_test.go")
 src=Path("ma870/source/ma870_test.go").read_text().replace("MA870","MA879")
 (d/"source/ma879_signed_test.go").write_text(src)
