"""Exact GRIB physical identification/product metadata, independently checked ecCodes keys."""
import pathlib,sys,json,hashlib,collections,datetime,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();u=lambda b:int.from_bytes(b,'big')
def sm(b):
 n=u(b);s=1<<(8*len(b)-1);return -(n&(s-1)) if n&s else n
def maybe(b):return None if all(x==255 for x in b) else sm(b)
def xkey(g,k):
 try:
  if e.codes_is_missing(g,k):return None
  return e.codes_get_long(g,k)
 except e.CodesInternalError:return None
def match(g,key,v):
 x=xkey(g,key)
 assert x==v,(key,x,v)
rows=[]
for r in json.loads(pathlib.Path('studies/4375/out/result.json').read_text())['rows']:
 raw=(root/r['file']).read_bytes();assert sha(raw)==r['sha'];fields=[]
 with (root/r['file']).open('rb') as fd:
  for m in r['messages']:
   g=e.codes_grib_new_from_file(fd);assert g;f=m['fields'][0];ss={s['offset']:raw[s['offset']:s['offset']+s['length']] for s in m['sections']}
   try:
    if m['edition']==1:
     z=ss[f['product']];year=(z[24]-1)*100+z[12];date=[year,*z[13:17],0];centre=z[4];sub=z[25];table=z[3];parameter=z[8];level=z[9];unit=z[17]
     q=dict(edition=1,centre=centre,subCentre=sub,table=table,parameter=parameter,levelType=level,levelRaw=u(z[10:12]),reference=date,timeUnit=unit,P1=z[18],P2=z[19],timeRange=z[20],generatingProcess=z[5],gridDefinition=z[6])
     for key,val in [('centre',centre),('subCentre',sub),('table2Version',table),('indicatorOfParameter',parameter),('indicatorOfTypeOfLevel',level),('unitOfTimeRange',unit),('P1',z[18]),('P2',z[19]),('timeRangeIndicator',z[20])]:match(g,key,val)
    else:
     z=ss[f['product']];ident=ss[m['sections'][0]['offset']];assert len(ident)>=21
     centre=u(ident[5:7]);sub=u(ident[7:9]);table=ident[9];local=ident[10];date=[u(ident[12:14]),*ident[14:19]];discipline=raw[m['offset']+6];template=u(z[7:9]);assert template in (0,1,8) and len(z)>=34
     cat,param=z[9:11];unit=z[17];fc=sm(z[18:22]);surface=[]
     for off in (22,28):surface.append(dict(type=z[off],scale=maybe(z[off+1:off+2]),value=maybe(z[off+2:off+6])))
     q=dict(edition=2,centre=centre,subCentre=sub,table=table,localTable=local,discipline=discipline,category=cat,parameter=param,template=template,reference=date,timeUnit=unit,forecast=fc,surfaces=surface,generatingProcess=z[11],referenceSignificance=ident[11],productionStatus=ident[19],processedDataType=ident[20])
     for key,val in [('centre',centre),('subCentre',sub),('tablesVersion',table),('localTablesVersion',local),('discipline',discipline),('parameterCategory',cat),('parameterNumber',param),('productDefinitionTemplateNumber',template),('indicatorOfUnitOfTimeRange',unit),('forecastTime',fc)]:match(g,key,val)
     for label,surface1 in zip(('First','Second'),surface):
      # Type 255 is a meaningful code, unlike numeric missing sentinel.
      assert e.codes_get_long(g,'typeOf'+label+'FixedSurface')==surface1['type']
      match(g,'scaleFactorOf'+label+'FixedSurface',surface1['scale']);match(g,'scaledValueOf'+label+'FixedSurface',surface1['value'])
     if template==1:
      assert len(z)>=37;q['ensemble']=[z[34],z[35],z[36]]
      for key,val in zip(('typeOfEnsembleForecast','perturbationNumber','numberOfForecastsInEnsemble'),q['ensemble']):match(g,key,val)
     elif template==8:
      assert len(z)>=46;n=z[41];assert len(z)>=46+12*n;q['intervalEnd']=[u(z[34:36]),*z[36:41]];q['missingStatistical']=u(z[42:46]);q['ranges']=[]
      for j in range(n):
       a=z[46+12*j:58+12*j];q['ranges'].append(dict(statistic=a[0],incrementType=a[1],unit=a[2],length=u(a[3:7]),incrementUnit=a[7],increment=u(a[8:12])))
      assert xkey(g,'numberOfTimeRange')==n
      for key,val in zip(('yearOfEndOfOverallTimeInterval','monthOfEndOfOverallTimeInterval','dayOfEndOfOverallTimeInterval','hourOfEndOfOverallTimeInterval','minuteOfEndOfOverallTimeInterval','secondOfEndOfOverallTimeInterval'),q['intervalEnd']):match(g,key,val)
    assert xkey(g,'dataDate')==date[0]*10000+date[1]*100+date[2] and xkey(g,'dataTime')==date[3]*100+date[4]
    datetime.datetime(*date)
    q.update(offset=m['offset'],wireSHA=m['sha'],gridSHA=sha(ss[f['grid']]) if f['grid'] is not None else None,metadataSHA=sha(z));fields.append(q)
   finally:e.codes_release(g)
 rows.append(dict(file=r['file'],sourceSHA=r['sha'],fields=fields));print(r['file'],len(fields),file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'fields':sum(len(r['fields']) for r in rows),'templates':dict(collections.Counter(q['template'] for r in rows for q in r['fields'] if q['edition']==2))},separators=(',',':')))
