from pathlib import Path
import shutil,subprocess,hashlib,json
for i in [5211,5212]:
 subprocess.run(['python','studies/5211/restore_fixture.py',f'fixtures/iceberg{i}',f'studies/{i}/out'],check=True)
subprocess.run(['python','studies/5214/restore_fixture.py','fixtures/iceberg5214'],check=True)
source=Path('fixtures/iceberg5212/typed_v3');trans=Path('fixtures/iceberg5214/typed')
for codec in ('null','snappy','zstandard'):
 dest=Path('fixtures/iceberg5223')/codec/'typed_v3'
 for p in (source/'data').iterdir():
  out=dest/'data'/p.name;out.parent.mkdir(parents=True,exist_ok=True)
  if out.exists():assert out.read_bytes()==p.read_bytes()
  else:shutil.copyfile(p,out)
 current=(source/'metadata/current.txt').read_text().strip()
 for p in [source/'metadata/current.txt',source/'metadata'/current,*sorted((trans/codec).iterdir())]:
  out=dest/'metadata'/p.name;out.parent.mkdir(parents=True,exist_ok=True)
  if out.exists():assert out.read_bytes()==p.read_bytes()
  else:shutil.copyfile(p,out)
 print(codec,'exact',len(list((dest/'data').iterdir())),len(list((dest/'metadata').iterdir())))
