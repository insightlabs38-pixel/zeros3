from pathlib import Path
import re,subprocess
p=Path("ma870")
def substantive(src,dst):
    s=Path(src).read_text()
    cuts=re.split(r"(?m)(?=^@@ )",s)
    stamps=[x for x in cuts[1:] if " BEGIN rgProducerSource" in x and "const rgProducerSource" in x]
    assert len(stamps)==1 and len(cuts)>2
    Path(dst).write_text(cuts[0]+"".join(x for x in cuts[1:] if x not in stamps))
substantive("ma799/df63-sst-payload-proof.patch",p/"tmp/payload.patch")
substantive("ma866/df63-sst-range-parse-once.patch",p/"tmp/range.patch")
(p/"source/zeros3.go").write_bytes(Path("df63/zeros3.go").read_bytes())
for f in ("payload.patch","range.patch"):
    subprocess.run(["patch","--batch","--fuzz=0","-d","ma870/source","-p1"],input=(p/"tmp"/f).read_bytes(),check=True)
