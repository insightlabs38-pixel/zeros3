import json, sys
for path in sys.argv[1:]:
    d=json.load(open(path))
    P=d['projections']; s0=d['stats_sources']; s1=d['stats_after']
    byn={}
    for p in P:
        k='single' if p['ncols']==1 else ('all' if p is P[-1] or p['ncols']>3 else 'three')
        b=byn.setdefault(k,[0,0,0]); b[0]+=1; b[1]+=p['size']; b[2]+=p['reused_bytes']
    print(f"{d['arm']:5s} {d['tag']:10s} mp={d['multipart_mib']} proj={len(P)} equal={sum(p['equal'] for p in P)} "
          f"uniq_src={s0['scope_unique_chunk_bytes']} uniq_after={s1['scope_unique_chunk_bytes']} added={s1['scope_unique_chunk_bytes']-s0['scope_unique_chunk_bytes']} "
          f"chunks={s0['scope_unique_chunk_count']}->{s1['scope_unique_chunk_count']} store={s0['actual_store_file_bytes']}->{s1['actual_store_file_bytes']} du={d['du_sources']}->{d['du_after']}")
    for k,v in byn.items(): print(f"      {k:6s} n={v[0]} bytes={v[1]} reused={v[2]} ({v[2]/v[1]:.4f})")
    print('      put wall', [p['wall_s'] for p in d['puts']], 'server cpu', [p['server_cpu_s'] for p in d['puts']], 'proj wall p50', sorted(p['wall_s'] for p in P)[len(P)//2])
