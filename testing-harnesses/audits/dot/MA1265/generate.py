from pathlib import Path
import re
import subprocess
p=Path(__file__).resolve().parent
files=[]
for i,f in enumerate([p.parent/'ma1258/src/zeros3.go',
                      p.parent/'recovery-df6970/src/zeros3.go',
                      p.parent/'ma1257/src/zeros3.go']):
 q=p/f'tmp/source-{i}.go'
 q.write_text(re.sub(r'^const rgProducerSource = "[0-9a-f]{64}"$', 'const rgProducerSource = ""', f.read_text(), flags=re.M))
 files.append(str(q))
(p/'src/zeros3.go').write_text(subprocess.check_output(['git','merge-file','-p',*files],text=True))
