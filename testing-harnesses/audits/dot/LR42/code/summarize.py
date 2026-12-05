from collections import defaultdict
from pathlib import Path
import csv,json,statistics,sys
path=Path(sys.argv[1])
rows=[]
for line in path.read_text().splitlines():
    j=line.find('{"')
    if j<0:continue
    try: rows.append(json.loads(line[j:]))
    except json.JSONDecodeError:continue
t=sys.argv[2]
med=statistics.median
w=csv.writer(sys.stdout)
if t=='exact':
    w.writerow(['case','mode','class','index','queries','misses','median_body_B','median_distinct_B','median_calls','median_header_units','median_ms','index_B'])
    g=defaultdict(list)
    for r in rows:
        if r['type'] in {'range','range_miss'}: g[(r['case'],r['mode'],r['class'],str(r['index']))].append(r)
    for key,x in sorted(g.items()):
        ok=[r for r in x if r['type']=='range']
        m=lambda f: med(v[f] for v in ok if f in v) if any(f in v for v in ok) else ''
        w.writerow([*key,len(x),len(x)-len(ok),m('body_B'),m('distinct_B'),m('calls'),m('header_units'),m('ns')/1e6 if ok else '',m('seek_B')])
elif t=='shapes':
    cols=['case','mode','plain','compress','units','headers','skeleton','unit_B','index_B','encode_ns']
    w.writerow(cols)
    for r in rows:
        if r['type']=='case':w.writerow([r[c] for c in cols])
elif t=='native':
    g=defaultdict(list)
    shape=[]
    for r in rows:
        if r['type']=='native_range':
            lane=r['range']
            group=next((x for x in ['4096','65536','header','tail','whole'] if x in lane),None)
            g[(r['case'],r['mode'],group)].append(r)
        elif r['type']=='native_case':
            shape.append(r)
    w.writerow(['case','mode','class','ranges','body_B_med','body_B_max','calls_med','ms_med','table_B','archive_B','build_ms','tagged'])
    a={(r['case'],r['mode']):r for r in shape}
    for key,x in sorted(g.items()):
        r=a[key[:2]]
        w.writerow([*key,len(x),med(v['body_B'] for v in x),max(v['body_B'] for v in x),med(v['calls'] for v in x),med(v['ns'] for v in x)/1e6,r['table_B'],r['zip_B'],r['build_ns']/1e6,r['tagged']])
elif t=='assert':
    misses=[r for r in rows if r['type']=='range_miss']
    n=sum(r['type']=='range' for r in rows)
    print(f'{n} byte-exact ranges, {len(misses)} misses')
    assert n>0 and not misses
