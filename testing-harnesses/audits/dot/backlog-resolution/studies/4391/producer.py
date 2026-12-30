# Reuse exact known grammar controls, alter only metadata and independent expected values.
import pathlib,json
template=pathlib.Path('studies/4386/producer.py').read_text();combined=[]
for decimal in (-2,2):
 q=template.replace("struct.pack('>IHfhhBBBBIIIBBIBIB',count,template,0.0,0,0,","struct.pack('>IHfhhBBBBIIIBBIBIB',count,template,0.25,-32767,"+("-32766" if decimal<0 else "2")+",")
 q=q.replace('expected=codes.astype(np.float64);expected[mask!=0]=mv',f'expected=(np.ldexp(codes.astype(np.float64),-1)+0.25)*10.0**({-decimal});expected[mask!=0]=mv')
 q=q.replace("name=f'grib-missing-mode{mode}-order{order}.grib'",f"name=f'grib-decimal{decimal}-mode{{mode}}-order{{order}}.grib'")
 q=q.replace("print(json.dumps(rows,separators=(',',':')))","")
 ns={};exec(compile(q,'<secondary grammar signed decimal control>','exec'),ns);combined.extend(ns['rows'])
print(json.dumps(combined,separators=(',',':')))
