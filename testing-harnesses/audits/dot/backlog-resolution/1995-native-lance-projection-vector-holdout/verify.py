import pathlib,json
from lance.file import LanceFileReader
d=pathlib.Path(__file__).parent;rows=json.loads(pathlib.Path('/tmp/zs-resume/studies/1993/results.json').read_text());src=pathlib.Path('/tmp/zs-resume/studies/1989/data')
for i,r in enumerate(rows):
 a=LanceFileReader(str(d/'out/extracted'/f'{i:02d}.lance'));b=LanceFileReader(str(src/(r['name']+'.lance')),columns=r['columns'])
 # Direct source projection reader can reorder columns by schema rather than request order;
 # source full table selection is authoritative ordered columns.
 full=LanceFileReader(str(src/(r['name']+'.lance'))).read_all().to_table().select(r['columns'])
 assert a.read_all().to_table().equals(full)
 assert a.read_range(101,73).to_table().equals(full.slice(101,73))
 print(i,r['name'],r['columns'],r['rows'])
assert len(rows)==18
print('all18 exact native projected files independently read with exact ordered full/range values')
