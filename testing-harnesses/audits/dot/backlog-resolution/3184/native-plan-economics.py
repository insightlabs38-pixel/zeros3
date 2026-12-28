import json
rows=json.load(open('studies/3120/out/result.json'));cost={'native-clustered.parquet':(180168,10134),'native-shuffled.parquet':(325066,10138)};result=[]
for x in rows:
 if x['file'] not in cost:continue
 proof,directory=cost[x['file']];qs=x['queries'];full=x['full_geometry_wire'];selected=sum(q['geometry_wire'] for q in qs);savings=0;be=None
 for i,q in enumerate(qs,1):
  savings+=full-q['geometry_wire']
  if savings>=proof+directory and be is None:be=i
 result.append(dict(file=x['file'],queries=len(qs),full_column_wire_per_query=full,full_query_total=full*len(qs),initial_native_proof=proof,initial_native_directory=directory,selected_query_wire=selected,combined=proof+directory+selected,relative_savings=1-(proof+directory+selected)/(full*len(qs)),break_even=be))
print(json.dumps(result,indent=2))
