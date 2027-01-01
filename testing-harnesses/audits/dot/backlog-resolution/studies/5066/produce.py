import gzip,json,itertools
from pathlib import Path
src=Path('fixtures/pypi4979/events.jsonl.gz')
out=Path('/tmp/zs-json5066/wide.jsonl.gz')
out.parent.mkdir(exist_ok=True)
with gzip.open(src,'rt') as f,out.open('wb') as raw,gzip.GzipFile(fileobj=raw,mode='wb',mtime=0,filename='') as z:
 for i,line in enumerate(itertools.islice(f,2048)):
  x=json.loads(line);v=list(x.values())
  obj={f'k{j:02d}':v[(j+i)%len(v)] for j in range(64)}
  z.write((json.dumps(obj,ensure_ascii=False,separators=(',',':'))+'\n').encode())
