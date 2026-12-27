import pathlib,json,lance
d=pathlib.Path(__file__).parent
for x in json.loads((d/'results.json').read_text()):
 a=lance.dataset(str(d/'data'/x['case']),version=x['new']);b=lance.dataset(str(d/'out/extracted'/x['case']),version=x['new']);assert b.to_table(with_row_id=True).equals(a.to_table(with_row_id=True));assert [(i['name'],i['fields'])for i in b.list_indices()]==[(i['name'],i['fields'])for i in a.list_indices()]
 if 'size'in x['keep']:assert a.to_table(filter='size >= 16').equals(b.to_table(filter='size >= 16'))
 if 'vec'in x['keep']:
  q=a.to_table(columns=['vec'])['vec'][0].as_py();assert a.to_table(columns=['id'],nearest={'column':'vec','q':q,'k':7}).equals(b.to_table(columns=['id'],nearest={'column':'vec','q':q,'k':7}))
 print(x['case'],x['rows'],len(x['receipt']))
