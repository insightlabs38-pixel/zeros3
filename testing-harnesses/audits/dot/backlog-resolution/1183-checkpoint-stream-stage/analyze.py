import sys,collections,statistics
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if 'stage1183 model=' in l:
  r=dict(t.split('=',1) for t in l.split('stage1183 ',1)[1].split());d[r['model'],r['tensors']].append(r)
assert len(d)==4 and all(len(v)==4 for v in d.values())
print('model tensors rotations full_bytes baseline_buffer_cap header_cap max_borrowed_input median_wall_ns')
for k,v in sorted(d.items()):
 assert len({r['sha'] for r in v})==1
 print(*k,len(v),*[max(int(r[f]) for r in v) for f in ['bytes','baseline_cap','header_cap','max_write']],statistics.median(int(r['wall_ns']) for r in v))
