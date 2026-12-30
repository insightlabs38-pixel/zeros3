import pathlib,json
def tree(t):
 i=t['info'];a=dict(id=t['id']);
 if i:
  a['infoKind']=i['kind']
  for k in ('precision','scale','size'):
   if k in i:a[k]=i[k]
  if 'child' in i:a['child']=tree(i['child'])
  if 'children' in i:a['children']=[dict(name=x['name'],type=tree(x['type'])) for x in i['children']]
 return a
p=pathlib.Path('studies/4737/reference.py').read_text();g={};exec(p[:p.index('\nout=[]')],g);rows=[]
for n in (4737,4738):
 for r in json.load(open(f'studies/{n}/out/reference.json'))['rows']:
  entries=[]
  for x in r['entries']:
   entries.append(dict(kind=x['kind'],name=x['name'],catalog=x['catalog'],schema=x['schema'],qualified=x['qualified'],columns=[dict(name=c['name'],type=g['type_str'](c['type']),typeTree=tree(c['type']),category=c['category'],compression=c['compression']) for c in x['columns']], tablePointer=x.get('tablePointer',dict(pointer=0,offset=0)),totalRows=x.get('totalRows',0),nextRowID=x.get('nextRowID',0)))
  unknown=r['firstUnsupported'];rows.append(dict(profile=r['profile'],sourceSHA=r['sourceSHA'],count=r['catalogCount'],entries=entries,complete=unknown is None,unsupportedKind=unknown['kind'] if unknown else 0,unsupportedOffset=unknown['offset'] if unknown else 0,consumedBytes=r['consumedBytes']))
print(json.dumps(rows,separators=(',',':')))
