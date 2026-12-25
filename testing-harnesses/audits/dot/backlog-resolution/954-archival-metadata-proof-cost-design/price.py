"""Non-mutating storage-overhead arithmetic, no new format or recovery code."""
from pathlib import Path
import re
source=Path(__file__).resolve().parent/'native-source-price-receipt.txt'
print('family records native_source_bytes add2_bytes add24_bytes duplicate_index52_bytes add24_percent')
for l in source.read_text().splitlines():
 if 'sources947 family=' not in l:continue
 attrs=dict(re.findall(r'(\w+)=([^ ]+)',l))
 codec=l.split('codecs=map[',1)[1].split(']',1)[0]
 n=sum(int(v) for _,v in re.findall(r'(\d+):(\d+)',codec))
 stored=int(attrs['first'])+int(attrs['second'])
 print(attrs['family'],n,stored,n*2,n*24,n*52,round(n*24/stored*100,5))
print('\nIllustrative per-record metadata overhead relative to logical length (not a measured physical price):')
for n in (128,1024,4096,16384,65536,262144):
 print(n, 'extra 2B',100*2/n,'extra 24B',100*24/n,'duplicate index 52B',100*52/n)
