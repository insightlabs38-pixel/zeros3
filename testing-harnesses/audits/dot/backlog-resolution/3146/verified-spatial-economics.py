import pathlib,sys,json,struct
root=pathlib.Path(sys.argv[1]);rows=[]
for x in json.load(open('studies/3120/out/result.json')):
 if not x.get('native') or x.get('spherical'):continue
 p=root/x['file'];f=p.read_bytes();footer=struct.unpack('<I',f[-8:-4])[0]+12;full=x['full_geometry_wire'];selected=[q['geometry_wire'] for q in x['queries']];base=0;verified=full+footer;oracle=footer;first=None
 for i,n in enumerate(selected,1):
  base+=full;verified+=n;oracle+=n
  if verified<base and first is None:first=i
 rows.append(dict(file=x['file'],queries=len(selected),full_geometry_wire=full,metadata_initial_wire=footer,selected_total=sum(selected),full_scan_total=base,validated_then_prune_total=verified,producer_trusted_total=oracle,first_break_even_query=first,validated_savings=1-verified/base))
print(json.dumps(rows,indent=2))
