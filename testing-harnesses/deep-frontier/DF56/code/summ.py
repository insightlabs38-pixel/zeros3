import json,sys
for line in open(sys.argv[1]):
    r=json.loads(line); ph={p['phase']:p for p in r['phases']}
    p=ph.get('put') or ph.get('put-v0'); d=ph.get('drain-syncfs',{})
    n=p['ops']; disk=p['disk']; dd=d.get('disk',{})
    sw=(disk['SectorsW']+dd.get('SectorsW',0))*512/n
    fl=(disk['Flushes']+dd.get('Flushes',0))/n
    pr=p['proc']
    print(f"{r['label']:16s} wall {p['wall_s']:.3f}s p50 {p['lat_ms']['p50']:.3f} p99 {p['lat_ms']['p99']:.3f} devW/op {sw:8.0f} writes/op {(disk['Writes']+dd.get('Writes',0))/n:5.2f} flush/op {fl:4.2f} wbytes/op {pr['WriteBytes']/n:7.0f} syscw/op {pr['SysCW']/n:4.2f} cpu {pr['UserS']+pr['SysS']:.2f}")
