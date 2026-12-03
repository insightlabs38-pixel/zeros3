import json,sys
for line in open(sys.argv[1]):
  r=json.loads(line)
  for st in ['after_put','after_maint']:
    if st not in r: continue
    c=r[st]['classes']; rc=r[st]['records']
    tot=sum(v['alloc'] for v in c.values()); app=sum(v['apparent'] for v in c.values())
    j=c.get('journal',{}).get('apparent',0)
    fr=rc['RecordHeaders']+rc['IndexBytes']+rc['FooterBytes']+rc['FileHeader']
    loose=sum(v['apparent'] for k,v in c.items() if k in ('chunks','manifests'))
    n=r['objects']
    print(f"{r['family']:10} {r['lane']:4} {st:11} n={n} logical={r['logical']} alloc={tot} apparent={app} chunk={rc['ChunkStored']} man={rc['ManifestStored']} ({rc['ManifestStored']/n:.0f}/obj) frame={fr} ({fr/n:.0f}/obj) journal={j} ({j/n:.0f}/obj) loose={loose} dict={rc['DictStored']} meta_share={(rc['ManifestStored']+fr+j)/app:.3f}")
  for st in ['read_after_put','read_after_maint']:
    if st in r: s=r[st]; print(f"   {st}: open {s['open_s']*1e3:.1f} ms heapΔ {s['open_heap_delta']} head p50 {s['head_p50_us']:.1f} p99 {s['head_p99_us']:.1f} get p50 {s['get_p50_us']:.1f} p99 {s['get_p99_us']:.1f} neg p50 {s['neg_p50_us']:.2f} list {s['list_s']*1e3:.2f} ms")
  print(f"   put wall {r['put_wall_s']:.2f}s cpu {r['put_cpu_s']:.2f}s wbytes {r['put_write_bytes']} p50 {r['put_p50_us']:.0f}us p99 {r['put_p99_us']:.0f}us; maint wall {r.get('maint_wall_s',0):.2f}s cpu {r.get('maint_cpu_s',0):.2f} wbytes {r.get('maint_write_bytes',0)}")
