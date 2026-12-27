import pathlib,json
from lance.file import LanceFileReader
d=pathlib.Path(__file__).parent;count=0
for src,ref in [(1980,1992),(1989,1994)]:
 base=pathlib.Path('/tmp/zs-resume/studies')/str(src)/'data';rows=json.loads((pathlib.Path('/tmp/zs-resume/studies')/str(ref)/'results.json').read_text())
 for i,r in enumerate(rows):
  if 'sha256' not in r:continue
  a=LanceFileReader(str(d/'out/extracted'/f'{src}-{i:02d}.lance')).read_all().to_table();b=LanceFileReader(str(base/(r['name']+'.lance'))).read_all().to_table().select(r['columns']).slice(r['lo'],r['hi']-r['lo']);assert a.equals(b);count+=1;print(src,i,r['name'],r['columns'],r['lo'],r['hi'])
assert count==42
