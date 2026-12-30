"""Exact-value-preserving producer search, not an assumption based on packing names."""
import pathlib,sys,json,hashlib,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
names=('alternate-scanning.grib','regular_ll_msl.grib','regular_gg_ml_g2.grib','hpa_and_pa.grib','cfrzr_and_cprat.grib','step_60m.grib','regular_gg_wrong_increment.grib','regular_ll_wrong_increment.grib')
for name in names:
 with (root/name).open('rb') as fd:
  original=e.codes_grib_new_from_file(fd);assert original
  try:
   b0=e.codes_get_message(original);v=e.codes_get_array(original,'values');originalSHA=sha(np.asarray(v,dtype='>f8').tobytes());oldWidth=e.codes_get(original,'bitsPerValue');bitmap=e.codes_get(original,'bitmapPresent');missing=e.codes_get(original,'missingValue')
  finally:e.codes_release(original)
 for typ,order in [('grid_simple',0),('grid_complex',0),('grid_complex_spatial_differencing',1),('grid_complex_spatial_differencing',2)]:
  tried=[]
  for width in sorted(set([oldWidth,max(oldWidth,24),28,32])):
   if width<=0:continue
   g=e.codes_new_from_message(b0)
   try:
    e.codes_set(g,'packingType',typ)
    if order:e.codes_set(g,'orderOfSpatialDifferencing',order)
    e.codes_set(g,'bitsPerValue',width);e.codes_set(g,'missingValue',missing);e.codes_set(g,'bitmapPresent',bitmap);e.codes_set_values(g,v)
    b=e.codes_get_message(g);h=e.codes_new_from_message(b)
    try:
     a=e.codes_get_array(h,'values');hs=sha(np.asarray(a,dtype='>f8').tobytes());same=hs==originalSHA
     tried.append(dict(width=width,bytes=len(b),exact=same,valueSHA=hs,maxDiff=float(np.max(np.abs(a-v))) if len(a)==len(v) else None))
     if same:
      file=f'{name}-{typ}-order{order}.grib';(out/file).write_bytes(b);rows.append(dict(source=name,file=file,packingType=typ,order=order,sourceValueSHA=originalSHA,wireSHA=sha(b),valueSHA=hs,bytes=len(b),points=len(v),bitmap=bitmap,bitsPerValue=e.codes_get(h,'bitsPerValue'),binary=e.codes_get(h,'binaryScaleFactor'),decimal=e.codes_get(h,'decimalScaleFactor'),tried=tried,status='exact'))
      break
    finally:e.codes_release(h)
   except e.CodesInternalError as ex:tried.append(dict(width=width,error=str(ex)))
   finally:e.codes_release(g)
  else:rows.append(dict(source=name,packingType=typ,order=order,sourceValueSHA=originalSHA,points=len(v),bitmap=bitmap,tried=tried,status='no exact producer'))
  print(name,typ,order,rows[-1]['status'],file=sys.stderr,flush=True)
print(json.dumps(rows,separators=(',',':')))
