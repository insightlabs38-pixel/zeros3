from pathlib import Path
import re,shutil,subprocess
p=Path(__file__).resolve().parent
root=p.parent
shutil.copyfile(root/'df6566/pristine/zeros3.go',p/'source/zeros3.go')
for arm,fn in [('ma980','df64-sqlite-borrow-member-roster.patch'),('ma974','df64-sqlite-short-response-stage.patch')]:
    src=(root/arm/fn).read_text()
    hunks=re.split(r'(?m)(?=^@@ )',src)
    omit=[h for h in hunks[1:] if re.match(r'^@@ -102757,7 ',h)]
    assert len(omit)==1 and 'rgProducer' in omit[0]
    cleaned=''.join(hunks[:1]+[h for h in hunks[1:] if h not in omit])
    (p/'raw'/f'{arm}-no-old-stamp.patch').write_text(cleaned)
    subprocess.run(['patch','--batch','--fuzz=0','-s','-d',str(p/'source'),'-p1'],input=cleaned,text=True,check=True)
