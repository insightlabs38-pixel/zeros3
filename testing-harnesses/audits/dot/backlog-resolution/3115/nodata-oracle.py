import pathlib,sys,json
sys.path.insert(0,'studies/3064');from ifd import parse,sha
root=pathlib.Path(sys.argv[1]);out=[]
for r in json.load(open('studies/3114/out/result.json')):
 b=(root/r['file']).read_bytes();assert sha(b)==r['wire_sha'];_,_,_,ds=parse(b);assert len(ds)==1;t=ds[0]['tags'];v=t.get(42113)
 raw=None if v is None else b[v['offset']:v['offset']+v['length']]
 if raw is not None:assert v['type']==2 and raw.endswith(b'\x00') and raw[:-1].decode() in (r['nodata'],r['nodata'].lower())
 else:assert r['nodata'] is None
 blocks=[dict(index=i,offset=a,bytes=n,present=bool(a or n)) for i,(a,n) in enumerate(zip(t[324]['values'],t[325]['values']))];assert sum(x['present'] for x in blocks)==1 and all((x['offset']==0)==(x['bytes']==0) for x in blocks)
 out.append(dict(file=r['file'],wire_sha=r['wire_sha'],tag_present=v is not None,tag_raw_hex=None if raw is None else raw.hex(),sample_format=t.get(339,{'values':[1]})['values'],bits=t[258]['values'],blocks=blocks,actual_gdal_missing_bits=r['missing_bits']))
print(json.dumps(out,indent=2))
