import pathlib,json,pyarrow as pa
from lance.file import LanceFileReader
d=pathlib.Path(__file__).parent;r=json.loads(pathlib.Path('/tmp/zs-resume/studies/1996/results.json').read_text())['results']
for i,x in enumerate(r):
 base=pathlib.Path('/tmp/zs-resume/studies')/str(x['family'])/'data';a=LanceFileReader(str(base/(x['left']+'.lance'))).read_all().to_table();b=LanceFileReader(str(base/(x['right']+'.lance'))).read_all().to_table();z=LanceFileReader(str(d/'out/extracted'/f'{i:02d}.lance'));expected=pa.concat_tables([a,b]);assert z.read_all().to_table().equals(expected);lo=len(a)-31;assert z.read_range(lo,81).to_table().equals(expected.slice(lo,81));print(i,x['left'],x['right'],len(expected))
assert len(r)==14
