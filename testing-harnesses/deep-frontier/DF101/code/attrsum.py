import sys,json
for l in sys.stdin:
    if 'DF101ATTR' not in l: print(l.strip()[:160]); continue
    pre,js=l.split('DF101ATTR ',1); a=json.loads(js)
    live=a['LiveChunk']+a['LiveManifest']
    print(pre[:70].ljust(70), 'pk',a['Packs'],'sg',a['Segments'],'live',live,'unit',a['DeadUnit'],a['NDeadUnit'],'dchunk',a['DeadChunk'],'dman',a['DeadManifest'],'hdr',a['RecHdr'],'idx',a['Index'],'jrn',a['Apparent'].get('journal'),'uplive',[round(v,3) for v in a['UnitPackLive'].values()])
