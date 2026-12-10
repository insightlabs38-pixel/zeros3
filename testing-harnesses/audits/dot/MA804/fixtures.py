from pathlib import Path
import hashlib,random,subprocess
repo=Path(__file__).resolve().parent.parent
up=repo/'ma801/source/testing-harnesses/testdata/b2-seek'
out=Path(__file__).parent/'source/testing-harnesses/testdata/b2-seek'
for j,name in enumerate(('reach.l3.zst','text.l3.zst')):
 data=subprocess.check_output(['zstd','-dc',up/name])
 prng=random.Random(3233+j)
 for mix in ('raw-prefixed','wide-32MiB'):
  if mix=='raw-prefixed':
   plain=prng.randbytes((128<<10)*(j+1))+data
  else:
   plain=b''.join(prng.randbytes(16<<10)+data[i:i+(1<<20)] for i in range(0,len(data),1<<20))
   plain=(plain*(((32<<20)//len(plain))+1))[:32<<20]
  x=subprocess.check_output(['zstd','-q','-3','--long=22','-c'],input=plain)
  dest=out/(mix+'-'+name)
  dest.write_bytes(x)
  print(dest.name,len(plain),len(x),hashlib.sha256(x).hexdigest())
