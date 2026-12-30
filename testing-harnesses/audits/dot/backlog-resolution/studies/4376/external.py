import pathlib,sys,json,hashlib,collections,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
def get(g,key):
 try:return e.codes_get(g,key)
 except (e.KeyValueNotFoundError,e.CodesInternalError):return None
rows=[]
for r in json.loads(pathlib.Path('studies/4375/out/result.json').read_text())['rows']:
 p=root/r['file'];b=p.read_bytes();assert sha(b)==r['sha'];a=[]
 with p.open('rb') as fd:
  for m in r['messages']:
   g=e.codes_grib_new_from_file(fd);assert g is not None
   try:
    assert e.codes_get_message_offset(g)==m['offset'] and e.codes_get_message_size(g)==m['length'] and e.codes_get_message(g)==b[m['offset']:m['offset']+m['length']] and get(g,'edition')==m['edition'],(r['file'],m['offset'])
    q={k:get(g,k) for k in ('packingType','numberOfDataPoints','numberOfValues','bitsPerValue','binaryScaleFactor','decimalScaleFactor','referenceValue','bitmapPresent','gridType','dataRepresentationTemplateNumber')}
    for key in ('codedValues','values'):
     try:
      v=np.asarray(e.codes_get_array(g,key),dtype='>f8');q[key+'SHA']=sha(v.tobytes());q[key+'Count']=int(v.size)
     except e.CodesInternalError as ex:q[key+'Error']=str(ex)
    vv=np.asarray(e.codes_get_array(g,'values'),dtype='>f8')
    if q['bitmapPresent']:
     bm=np.asarray(e.codes_get_array(g,'bitmap'),dtype=np.uint8);assert len(bm)==len(vv) and np.all((bm==0)|(bm==1));q['bitmapSHA']=sha(bm.tobytes());q['presentCount']=int(bm.sum());q['presentSHA']=sha(vv[bm.astype(bool)].tobytes());q['missingValue']=get(g,'missingValue')
    else:q['presentCount']=len(vv);q['presentSHA']=sha(vv.tobytes())
    a.append(dict(offset=m['offset'],edition=m['edition'],wireSHA=m['sha'],**q))
   finally:e.codes_release(g)
  assert e.codes_grib_new_from_file(fd) is None
 rows.append(dict(file=r['file'],sha=r['sha'],messages=a))
 print(r['file'],len(a),file=sys.stderr,flush=True)
print(json.dumps({'version':e.codes_get_api_version(),'rows':rows,'packing':dict(collections.Counter(q['packingType'] for r in rows for q in r['messages'])),'codedValues':sum(q.get('codedValuesCount',0) for r in rows for q in r['messages'])},separators=(',',':')))
