from pathlib import Path
import re,subprocess
p=Path("ma887")
def substantive(src,dst):
    s=Path(src).read_text()
    cuts=re.split(r"(?m)(?=^@@ )",s)
    stamps=[x for x in cuts[1:] if " BEGIN rgProducerSource" in x and "const rgProducerSource" in x]
    assert len(stamps)==1 and len(cuts)>2
    Path(dst).write_text(cuts[0]+"".join(x for x in cuts[1:] if x not in stamps))
substantive("ma865/df63-short-and-parquet-verified.patch",p/"tmp/short-parquet.patch")
substantive("ma879/df64-sst-range-verified.patch",p/"tmp/sst.patch")
(p/"source/zeros3.go").write_bytes(Path("ma879/pristine/zeros3.go").read_bytes())
for f in ("short-parquet.patch","sst.patch"):
    subprocess.run(["patch","--batch","--fuzz=0","-d","ma887/source","-p1"],input=(p/"tmp"/f).read_bytes(),check=True)
