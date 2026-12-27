import json,statistics as st,collections,sys
rows=[json.loads(l) for l in open(sys.argv[1])]
g=collections.defaultdict(list)
for r in rows:
    if 'Arm' in r: g[(r['Workload'],r['Tier'],round(r['Lag'],2),r['Arm'])].append(r)
print("workload tier lag arm | n requests data_MB index_KB catalog_KB proof_KB out_MB remote_MB remote_req first_ms total_ms missing repeated exact")
for k,v in sorted(g.items()):
    m=lambda f: st.median([x.get(f,0) for x in v])
    print(*k, '|', len(v), m('Requests'), round(m('DataBytes')/1e6,3), round(m('IndexBytes')/1e3,1), round(m('CatalogBytes')/1e3,1), round(m('ProofBytes')/1e3,1), round(m('OutBytes')/1e6,3), round(m('Remote')/1e6,3), m('RemoteRequests'), round(m('FirstMs'),1), round(m('TotalMs'),1), m('Missing'), m('Repeated'), all(x['Exact'] for x in v))
