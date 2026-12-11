from pathlib import Path
import re, subprocess
p=Path(__file__).resolve().parent
src=[p.parent/'ma1208/src/zeros3.go',p.parent/'recovery-df6970/src/zeros3.go',p.parent/'ma1216/src/zeros3.go']
f=[]
for j,q in enumerate(src):
 t=p/f'tmp/build{j}.go'
 t.write_text(re.sub(r'^const rgProducerSource = "[0-9a-f]{64}"$','const rgProducerSource = ""',q.read_text(),flags=re.M))
 f.append(str(t))
(p/'src/zeros3.go').write_text(subprocess.check_output(['git','merge-file','-p',*f],text=True))
