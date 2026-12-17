import json,sys
for l in open(sys.argv[1]):
    r=json.loads(l); d=r['during']
    print(r['lane'], 'alloc %.1f->%.1f MB'%(r['alloc_before']/1e6, r['alloc_after']/1e6),'packs-dir %.1f'%(r['alloc_parts']['packs']/1e6),'passes', r['passes'],'cont',r.get('continued'),'wall %.1f cpu %.1f'%(r['maint_wall_s'],r['maint_cpu_s']),'objs',r['remote_objects'],'put %.1f MB'%(r['remote_put_bytes']/1e6),'w %.1f MB'%(r['maint_bytes_written']/1e6),'fail',d['failed'],'p99 %.2f max %.1f stall %s'%(d['get_p99_ms'],d['get_max_ms'],d['longest_stall_ms']))
    print('   hot:', r['hot_desc'])
    if '-v' in sys.argv:
        for p in r.get('per_pass',[]): print('    ',p)
