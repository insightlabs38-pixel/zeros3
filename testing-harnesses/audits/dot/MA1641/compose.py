"""Compose exact independently stamped artifacts, then regenerate one seal."""
from pathlib import Path
import re,sys
for name in sys.argv[1:]:
 p=Path(name)
 sections=re.split(r'(?=^@@ )',p.read_text(),flags=re.M)
 seals=[x for x in sections[1:] if '// BEGIN rgProducerSource' in x]
 assert len(seals)==1,p
 out=sections[0]+''.join(x for x in sections[1:] if x not in seals)
 assert re.search(r'^@@ ',out,re.M),p
 (Path('ma1641/tmp')/p.name).write_text(out)
