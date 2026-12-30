import pathlib,sys,json,hashlib,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
for filename in ('cfrzr_and_cprat.grib','alternate-scanning.grib','regular_ll_msl.grib','regular_gg_ml_g2.grib','hpa_and_pa.grib'):
 for order in (1,2):
  with (root/filename).open('rb') as fd:
   g=e.codes_grib_new_from_file(fd);assert g
   try:
    v=e.codes_get_array(g,'values');e.codes_set(g,'packingType','grid_complex_spatial_differencing');e.codes_set(g,'orderOfSpatialDifferencing',order);e.codes_set_values(g,v)
    b=e.codes_get_message(g);name=f'{filename}-spatial-order{order}.grib';(out/name).write_bytes(b);h=e.codes_new_from_message(b)
    try:
     val=e.codes_get_array(h,'values');q={k:e.codes_get(h,k) for k in ('packingType','bitsPerValue','binaryScaleFactor','decimalScaleFactor','referenceValue','numberOfDataPoints','numberOfValues','bitmapPresent','dataRepresentationTemplateNumber','numberOfMissing','missingValue','orderOfSpatialDifferencing','numberOfOctetsExtraDescriptors')}
     rows.append(dict(file=name,original=filename,requestedOrder=order,status='exact' if np.array_equal(v,val) else 'producer quantized',sourceValueSHA=sha(np.asarray(v,dtype='>f8').tobytes()),valueSHA=sha(np.asarray(val,dtype='>f8').tobytes()),wireSHA=sha(b),bytes=len(b),maxDiff=float(np.max(np.abs(v-val))),**q))
    finally:e.codes_release(h)
   except e.CodesInternalError as ex:rows.append(dict(file=filename,requestedOrder=order,status='producer refused',error=str(ex)))
   finally:e.codes_release(g)
print(json.dumps(rows,separators=(',',':')))
