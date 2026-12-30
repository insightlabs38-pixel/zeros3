import pathlib,sys,json,hashlib,collections,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
sources=[('cfrzr_and_cprat.grib',0),('alternate-scanning.grib',0),('regular_ll_msl.grib',0),('regular_gg_ml_g2.grib',0),('hpa_and_pa.grib',0),('single_gridpoint.grib',0)]
rows=[]
for filename,ordinal in sources:
 path=root/filename
 for typ in ('grid_complex','grid_complex_spatial_differencing','grid_simple'):
  for decimal in (0,1,2):
   with path.open('rb') as fd:
    g=e.codes_grib_new_from_file(fd);assert g
    try:
     if e.codes_get(g,'edition')!=2:e.codes_set(g,'edition',2)
     v0=e.codes_get_array(g,'values');oldSHA=sha(np.asarray(v0,dtype='>f8').tobytes())
     e.codes_set(g,'packingType',typ);e.codes_set(g,'setDecimalPrecision',decimal)
     b=e.codes_get_message(g);actual=e.codes_get(g,'packingType')
     name=f'{filename}-{typ}-{decimal}.grib';(out/name).write_bytes(b)
     h=e.codes_new_from_message(b)
     try:
      v=e.codes_get_array(h,'values');same=np.array_equal(v0,v);diff=np.abs(v-v0);maxdiff=float(np.max(diff)) if len(v) else 0.0
      q={k:e.codes_get(h,k) for k in ('packingType','bitsPerValue','binaryScaleFactor','decimalScaleFactor','referenceValue','numberOfDataPoints','numberOfValues','bitmapPresent','dataRepresentationTemplateNumber','numberOfMissing','missingValue')}
      rows.append(dict(file=name,original=filename,requested=typ,requestedDecimal=decimal,status='exact' if same else 'producer quantized',sourceValueSHA=oldSHA,wireSHA=sha(b),bytes=len(b),valueSHA=sha(np.asarray(v,dtype='>f8').tobytes()),maxDiff=maxdiff,**q))
     finally:e.codes_release(h)
    except e.CodesInternalError as ex:rows.append(dict(file=filename,requested=typ,requestedDecimal=decimal,status='producer refused',error=str(ex)))
    finally:e.codes_release(g)
print(json.dumps(rows,separators=(',',':')))
