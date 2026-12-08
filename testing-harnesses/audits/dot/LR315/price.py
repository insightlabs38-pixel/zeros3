from collections import defaultdict
from pathlib import Path
import sys,tempfile
sys.path.insert(0,str(Path(__file__).resolve().parent.parent/"lr314"))
from probe import run

shapes=defaultdict(lambda:defaultdict(dict))
for line in Path(sys.argv[1]).read_text().splitlines():
 if "LR315ROW " not in line: continue
 family,shape,k,i,n=line.split("LR315ROW ",1)[1].split()
 old=shapes[(family,shape)][k].setdefault(int(i),int(n))
 assert old==int(n)
print("family\tshape\tobjects\tstripe\tphysical\tdataBlockLower\tlogical\tpread\tpwrite\texactPages")
with tempfile.TemporaryDirectory(dir=Path(__file__).parent) as tmp:
 for (family,shape),byfile in sorted(shapes.items()):
  objs=[sorted(byfile[id].items()) for id in sorted(byfile)]
  for stripe in (0,16,64,256):
   print(family,shape,len(objs),stripe,*run(Path(tmp),objs,stripe),sep="\t")
