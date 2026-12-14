from concurrent.futures import ThreadPoolExecutor
import hashlib,json,re
from pathlib import Path
from urllib.request import urlopen

root=Path(__file__).resolve().parent
(root/"tmp").mkdir(exist_ok=True)
rows=json.loads((root/"inputs.json").read_bytes())
assert len(rows)==3
def analyse(ref):
    local=root/"tmp"/f'{ref["arch"]}.img'
    if local.is_file():
        data=local.read_bytes()
    else:
        with urlopen(ref["url"],timeout=25) as f: data=f.read(ref["len"]+1)
    assert len(data)==ref["len"] and hashlib.sha256(data).hexdigest()==ref["sha256"]
    if not local.exists(): local.write_bytes(data)
    counts={n:0 for n in [32,80,1024,16384,65536,262144]}
    largest=0
    for m in re.finditer(rb'(.)\1{31,}',data,re.S):
        size=m.end()-m.start()
        largest=max(largest,size)
        for n in counts:
            if size>=n:counts[n]+=size
    return {**ref,"byte_mass":counts,"largest_run":largest}

with ThreadPoolExecutor(3) as p:
    for row in p.map(analyse,rows):print(json.dumps(row,sort_keys=True))
