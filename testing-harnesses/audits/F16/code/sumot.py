import json,sys
for line in open(sys.argv[1]):
  r=json.loads(line)
  m=r['after_maint']; b=m['breakdown']; n=r['objects']; rs=m['runstats']
  meta=b.get('run.meta',0)+b.get('run.index+bloom+footer+header',0)
  print(f"{r['family']:8} {r.get('label',''):14} codec={r['codec'] or 'flate'} vb={r['vblock']} inl={r['inline']} n={n} logical={r['logical']} apparent={m['apparent']} alloc={m['alloc']} files={m['files']} value={b.get('run.value',0)} blob={b.get('blob',0)} meta+idx={meta} ({meta/n:.1f}/obj) meta_share={meta/m['apparent']:.3f} inline={rs['Inline']} dup={rs['InlineDup']} vlog={rs['ValueLogical']}")
  s=r['read_after_maint']
  print(f"   open {s['open_s']*1e3:.2f} ms heapΔ {s['open_heap_delta']} ({s['open_heap_delta']/n:.1f}/obj) head p50 {s['head_p50_us']:.1f} p99 {s['head_p99_us']:.1f} neg p50 {s['neg_p50_us']:.2f} get p50 {s['get_p50_us']:.1f} p99 {s['get_p99_us']:.1f} get_cpu {s['get_cpu_s']:.2f}s get_read {s['get_read_bytes']} list {s['list_s']*1e3:.2f} ms verify {s['verify_s']*1e3:.0f} ms")
  print(f"   put wall {r['put_wall_s']:.2f}s cpu {r['put_cpu_s']:.2f}s wbytes {r['put_write_bytes']} fsyncs {r['put_fsyncs']} p50 {r['put_p50_us']:.0f}us p99 {r['put_p99_us']:.0f}us; maint wall {r['maint_wall_s']:.2f}s wbytes {r['maint_write_bytes']} fsyncs {r['maint_fsyncs']}")
