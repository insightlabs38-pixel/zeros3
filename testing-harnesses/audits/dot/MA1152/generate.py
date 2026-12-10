import re
import subprocess
from pathlib import Path
p=Path(__file__).resolve().parent
src=(p.parent/'ma1147/priced-fifo-sparse-sized-df6768.patch').read_text()
sections=re.split(r'(?=^@@ -)',src,flags=re.M)
generated=[x for x in sections if '\n // BEGIN rgProducerSource\n' in x]
assert len(generated)==1
assert all(x.startswith(('-const rgProducerSource','+const rgProducerSource')) for x in generated[0].splitlines()[1:] if x.startswith(('+','-')))
d=''.join(x for x in sections if x not in generated)
subprocess.run(['patch','--dry-run','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=d,text=True,check=True)
subprocess.run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=d,text=True,check=True)
