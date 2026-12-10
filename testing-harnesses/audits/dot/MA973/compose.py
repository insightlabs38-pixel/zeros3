from pathlib import Path
import re, shutil, subprocess
p=Path(__file__).resolve().parent
root=p.parent
order={
'ma960':'df64-zip-typed-cache-charge.patch',
'ma969':'df64-zip-stored-cap-and-direct.patch',
'ma962':'df64-zip-stored-worker-gate.patch',
'ma965':'df64-zip-stored-prefill-start.patch',
}
shutil.copyfile(root/'ma879/pristine/zeros3.go',p/'source/zeros3.go')
for name,patch in order.items():
    wire=(root/name/patch).read_text()
    pieces=re.split(r'(?m)(?=^@@ )',wire)
    stripped=[h for h in pieces[1:] if re.match(r'^@@ -102757,7 ',h)]
    assert len(stripped)==1 and 'rgProducer' in stripped[0], name
    keep=pieces[:1]+[h for h in pieces[1:] if h not in stripped]
    wire=''.join(keep)
    f=p/'raw'/f'{name}-without-stamp.patch';f.write_text(wire)
    subprocess.run(['patch','--batch','--fuzz=0','-s','-d',str(p/'source'),'-p1'],input=wire,text=True,check=True)
