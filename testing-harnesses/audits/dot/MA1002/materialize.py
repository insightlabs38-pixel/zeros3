from pathlib import Path
import hashlib,re,shutil,subprocess
p=Path(__file__).resolve().parent
base=p.parent
d=p/'source'
parts=[
 base/'ma992'/'df6566-executable-split-canonical-writes.patch',
 base/'ma994'/'df6566-executable-single-unit-map.patch',
 base/'ma998'/'df6566-executable-stream-restarts.patch',
]
shutil.copyfile(base/'df6566/pristine/zeros3.go',d/'zeros3.go')
shutil.copyfile(base/'ma879/pristine/zeros3_b9_test.go',d/'zeros3_b9_test.go')
for patch in parts:
 body=patch.read_text()
 out=[]
 no_stamp=0
 for a in re.split(r'(?=^--- a/)',body,flags=re.M):
  if not a:continue
  h=re.split(r'(?=^@@ )',a,flags=re.M)
  out.append(h[0])
  for one in h[1:]:
   if '\n-const rgProducerSource = ' in one and '\n+const rgProducerSource = ' in one:
    # The other hunks don't touch the stamp.
    assert sum(l.startswith(('+','-')) for l in one.splitlines())==2
    no_stamp+=1
   else:out.append(one)
 assert no_stamp==1,(patch,no_stamp)
 subprocess.run(['patch','--batch','--fuzz=0','-s','-p1'],input=''.join(out),text=True,cwd=d,check=True)
 print(patch.name,hashlib.sha256(body.encode()).hexdigest())
