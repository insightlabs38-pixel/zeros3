import json,sys,collections,statistics as st
R=[json.loads(l) for l in open(sys.argv[1])]; g=collections.defaultdict(list)
for r in R: g[(r['link'],r['stream'],r['kind'],r['mode'])].append(r)
print('exact', sum(r['exact'] for r in R), 'of', len(R))
print('link | stream | kind | mode | n | answer KB | fetched KB (data+index) | % of stream | requests | ms p50 / max | client CPU ms')
for k,v in sorted(g.items()):
    m=lambda f: st.median(f(r) for r in v); f=lambda r:(r['data_bytes']+r.get('index_bytes',0)+r.get('catalog_bytes',0))
    print(' | '.join([k[0] or 'loopback',k[1],k[2],k[3],str(len(v)),f"{m(lambda r:r['answer'])/1e3:.1f}",f"{m(f)/1e3:.0f}",f"{100*m(lambda r:f(r)/r['size']):.2f}",f"{m(lambda r:r['requests']):.0f}",f"{1e3*m(lambda r:r['wall']):.0f} / {1e3*max(r['wall'] for r in v):.0f}",f"{1e3*m(lambda r:r['cpu']):.0f}"]))
