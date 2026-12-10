from pathlib import Path
import re,difflib
p=Path(__file__).resolve().parent
base=(p.parent/'ma879/pristine/zeros3.go').read_text()
candidate=(p.parent/'ma948/source/zeros3.go').read_text()
mark=re.compile(r'^// BEGIN rgProducerSource$.*?^// END rgProducerSource$',re.M|re.S)
sig=mark.findall(base)
assert len(sig)==1 and len(mark.findall(candidate))==1
candidate=mark.sub(lambda x:sig[0],candidate)
patch=''.join(difflib.unified_diff(base.splitlines(True),candidate.splitlines(True),'a/zeros3.go','b/zeros3.go',n=3))
assert patch and 'rgProducerSource' not in patch
(p/'raw/ma948-without-stamp.patch').write_text(patch)
