import pathlib,json,sys
p=pathlib.Path(sys.argv[1]);out={}
for f in sorted(p.glob('*.json')):
 if f.name=='summary.json':continue
 q=json.loads(f.read_text());a=q['arms'];sources=q['sources'];packed=a['packed'];comp=a['component']
 pr=sum(v['body_recipe_model_bytes'] for v in sources);cr=sum(v['component_recipe_model_bytes'] for v in sources)
 # Common exact metadata/frame storage omitted from differential, no native disk claim.
 out[f.stem]=dict(rows=sum(v['rows'] for v in sources),selected=sum(v['selected'] for v in sources),packed_unique=packed['unique'],component_unique=comp['unique'],packed_payload=packed['payload'],component_payload=comp['payload'],packed_plus_recipe=packed['payload']+pr,component_plus_recipe=comp['payload']+cr,packed_model_alloc4096=packed['model_alloc4096'],component_model_alloc4096=comp['model_alloc4096'])
print(json.dumps(out,indent=2))
