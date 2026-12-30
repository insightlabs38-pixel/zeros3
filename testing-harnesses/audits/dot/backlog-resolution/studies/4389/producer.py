# Nonzero decimal controls: real source data, own producer output identities.
import pathlib,sys,json,hashlib,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
for name in ('cfrzr_and_cprat.grib','alternate-scanning.grib','regular_ll_msl.grib','regular_gg_ml_g2.grib','hpa_and_pa.grib','single_gridpoint.grib'):
 for d in (-2,-1,3,4):
  with (root/name).open('rb') as fd:
   g=e.codes_grib_new_from_file(fd)
   try:
    v=e.codes_get_array(g,'values');e.codes_set(g,'edition',2);e.codes_set(g,'packingType','grid_simple');e.codes_set(g,'setDecimalPrecision',d)
    b=e.codes_get_message(g);filename=f'{name}-decimal{d}.grib';(out/filename).write_bytes(b);h=e.codes_new_from_message(b)
    try:
     a=e.codes_get_array(h,'values');q={k:e.codes_get(h,k) for k in ('packingType','bitsPerValue','binaryScaleFactor','decimalScaleFactor','referenceValue','numberOfDataPoints','numberOfValues','bitmapPresent','numberOfMissing','missingValue')}
     rows.append(dict(file=filename,source=name,requested=d,status='exact' if np.array_equal(v,a) else 'producer quantized',sourceValueSHA=sha(np.asarray(v,dtype='>f8').tobytes()),valueSHA=sha(np.asarray(a,dtype='>f8').tobytes()),wireSHA=sha(b),bytes=len(b),**q))
    finally:e.codes_release(h)
   except e.CodesInternalError as ex:rows.append(dict(file=name,requested=d,status='producer refused',error=str(ex)))
   finally:e.codes_release(g)
print(json.dumps(rows,separators=(',',':')))
