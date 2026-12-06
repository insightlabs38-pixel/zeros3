import sys,re,statistics,pathlib,collections
def read(pattern):
 v=collections.defaultdict(list)
 for p in pathlib.Path('.').glob(pattern):
    for line in p.read_text().splitlines():
        m=re.match(r'^(Benchmark\S+)\s+\d+\s+(\d+(?:\.\d+)?) ns/op(?:\s+\S+ MB/s)?\s+(\d+) B/op\s+(\d+) allocs/op',line)
        if m: v[m.group(1)].append((float(m.group(2)),int(m.group(3)),int(m.group(4))))
 return v
inputs=[read(x) for x in sys.argv[1:]]
print('case\t'+'\t'.join(sys.argv[1:]))
for k,a in inputs[0].items():
 if not all(k in x for x in inputs):continue
 b=statistics.median(x[0] for x in a)
 fields=[]
 for lanes in inputs:
  a=lanes[k]
  fields.append('%.3f:%d:%d:%d:%d'%(statistics.median(x[0] for x in a)/b,statistics.median(x[0] for x in a),statistics.median(x[1] for x in a),statistics.median(x[2] for x in a),len(a)))
 print(k+'\t'+'\t'.join(fields))
